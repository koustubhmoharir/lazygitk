package git_commands

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// ErrTagNameEmpty means the tag name is empty.
var ErrTagNameEmpty = errors.New("a tag needs a name")

// ErrTagChanged means the tag, or the configuration that says how it is made,
// changed after the plan was made.
var ErrTagChanged = errors.New("the tag or its configuration changed")

// InvalidTagNameError refuses a name that Git does not accept as a tag name.
type InvalidTagNameError struct {
	Name string
}

func (err *InvalidTagNameError) Error() string {
	return fmt.Sprintf("%q is not a valid tag name.", err.Name)
}

// TagSymbolicRefError refuses to move a tag whose ref is a symbolic ref.
type TagSymbolicRefError struct {
	Name string
}

func (err *TagSymbolicRefError) Error() string {
	return fmt.Sprintf("tag %q is a symbolic ref", err.Name)
}

// BranchActionTagCreatePlan is an opaque snapshot for creating one native tag.
type BranchActionTagCreatePlan struct {
	owner                                                  *GitCommon
	target                                                 BranchActionTarget
	name, description, configSignature                     string
	oldOID                                                 string
	exists, annotated, signed, overwriteApproved, prepared bool
}

func (p BranchActionTagCreatePlan) Target() BranchActionTarget { return p.target }
func (p BranchActionTagCreatePlan) Name() string               { return p.name }
func (p BranchActionTagCreatePlan) Description() string        { return p.description }
func (p BranchActionTagCreatePlan) OldOID() string             { return p.oldOID }
func (p BranchActionTagCreatePlan) Annotated() bool            { return p.annotated }
func (p BranchActionTagCreatePlan) Signed() bool               { return p.signed }
func (p BranchActionTagCreatePlan) DestinationExists() bool    { return p.exists }
func (p BranchActionTagCreatePlan) WithOverwriteApproved() BranchActionTagCreatePlan {
	p.overwriteApproved = true
	return p
}

// PrepareBranchActionTagCreate captures all inputs needed to create a tag.
func (self *TagCommands) PrepareBranchActionTagCreate(target BranchActionTarget, name, description string) (BranchActionTagCreatePlan, error) {
	b := NewBranchCommands(self.GitCommon)
	if err := b.CheckBranchActionTarget(target); err != nil {
		return BranchActionTagCreatePlan{}, err
	}
	if name == "" {
		return BranchActionTagCreatePlan{}, ErrTagNameEmpty
	}
	if strings.ContainsRune(name, '\x00') {
		return BranchActionTagCreatePlan{}, utils.BugError("the tag name contains NUL")
	}
	if strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\r\n") {
		return BranchActionTagCreatePlan{}, &InvalidTagNameError{Name: name}
	}
	if strings.ContainsRune(description, '\x00') {
		return BranchActionTagCreatePlan{}, utils.BugError("the tag description contains NUL")
	}
	ref := "refs/tags/" + name
	err := self.cmd.New(NewGitCmd("check-ref-format").Arg(ref).ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().Run()
	if commandExitedWithOne(err) {
		return BranchActionTagCreatePlan{}, &InvalidTagNameError{Name: name}
	}
	if err != nil {
		return BranchActionTagCreatePlan{}, fmt.Errorf("check tag name %q: %w", name, err)
	}
	state, err := b.readPlacementRef(ref)
	if err != nil {
		return BranchActionTagCreatePlan{}, err
	}
	config, err := b.deleteConfigSignature()
	if err != nil {
		return BranchActionTagCreatePlan{}, err
	}
	sign, err := self.tagBoolConfig("tag.gpgSign")
	if err != nil {
		return BranchActionTagCreatePlan{}, err
	}
	// Fork: with tag.forceSignAnnotated, Git signs an annotated tag, which is one with a
	// message, even when tag.gpgSign is off. The plan must say so, so that the tag is
	// created in the terminal, where a signing prompt can be answered. Lightweight tags
	// are not signed.
	forceSignAnnotated, err := self.tagBoolConfig("tag.forceSignAnnotated")
	if err != nil {
		return BranchActionTagCreatePlan{}, err
	}
	signed := sign || (forceSignAnnotated && description != "")
	if state.symbolic != "" {
		return BranchActionTagCreatePlan{}, &TagSymbolicRefError{Name: name}
	}
	return BranchActionTagCreatePlan{owner: self.GitCommon, target: target, name: name, description: description, configSignature: config, oldOID: state.oid, exists: state.exists, annotated: description != "" || sign, signed: signed, prepared: true}, nil
}

// tagBoolConfig reads a boolean Git config key, which is false when the key is unset.
func (self *TagCommands) tagBoolConfig(key string) (bool, error) {
	value, err := self.cmd.New(NewGitCmd("config").Arg("--type=bool", "--get", key).ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunForStdout()
	if commandExitedWithOne(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(value) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("Git returned an invalid %s boolean", key)
	}
}

// BranchActionTagCreateCommand revalidates the reviewed snapshot before making one native Git command.
func (self *TagCommands) BranchActionTagCreateCommand(plan BranchActionTagCreatePlan) (*oscommands.CmdObj, error) {
	if !plan.prepared || plan.owner != self.GitCommon {
		return nil, fmt.Errorf("tag creation plan was not prepared by this repository instance")
	}
	fresh, err := self.PrepareBranchActionTagCreate(plan.target, plan.name, plan.description)
	if err != nil {
		return nil, err
	}
	if fresh.oldOID != plan.oldOID || fresh.exists != plan.exists || fresh.annotated != plan.annotated || fresh.signed != plan.signed || fresh.configSignature != plan.configSignature {
		return nil, ErrTagChanged
	}
	if plan.exists && !plan.overwriteApproved {
		return nil, fmt.Errorf("overwriting a tag requires explicit approval")
	}
	args := NewGitCmd("tag").ArgIf(plan.annotated, "-m", plan.description).ArgIf(plan.exists && plan.overwriteApproved, "--force").Arg("--", plan.name, plan.target.sourceOID+"^{commit}").ToArgv()
	return self.cmd.New(args).SetWd(self.repoPaths.WorktreePath()).DisableLockRetries(), nil
}

// BranchActionTagCreateOldCommit returns the commit that the tag the plan would
// replace points to, peeled through annotated tags. It is "" when the tag does
// not point to a commit. It performs no writes.
func (self *TagCommands) BranchActionTagCreateOldCommit(plan BranchActionTagCreatePlan) (string, error) {
	if !plan.prepared || plan.owner != self.GitCommon || !plan.exists {
		return "", utils.BugError("the old tag of a tag plan was asked for without an existing tag")
	}
	output, err := self.cmd.New(NewGitCmd("rev-parse").
		Arg("--verify", "--quiet", plan.oldOID+"^{commit}").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunForStdout()
	if commandExitedWithOne(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("peel tag %q: %w", plan.name, err)
	}
	return strings.TrimSpace(output), nil
}
