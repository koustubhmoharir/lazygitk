package git_commands

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// BranchActionMergeReview captures native merge inputs without running merge
// drivers or writing the index. It is not permission to merge: the chosen mode
// still needs reservation and ignored-file approval checks.
type BranchActionMergeReview struct {
	target                         BranchActionTarget
	applicationArguments           string
	arguments                      []string
	records                        []branchActionMergeArgument
	configSignature, indexEntries  string
	defaultFF                      string
	defaultStrategies, stagedPaths []string
	canFastForward, alreadyMerged  bool
	// sourceOnly counts the commits of the source that the current branch lacks,
	// and headOnly the reverse.
	sourceOnly, headOnly int
}

func (review BranchActionMergeReview) Target() BranchActionTarget { return review.target }
func (review BranchActionMergeReview) Arguments() []string        { return slices.Clone(review.arguments) }

func (review BranchActionMergeReview) StagedFiles() []string { return slices.Clone(review.stagedPaths) }
func (review BranchActionMergeReview) CanFastForward() bool  { return review.canFastForward }
func (review BranchActionMergeReview) AlreadyMerged() bool   { return review.alreadyMerged }

// headName is the short name of the current branch, which the merge changes.
func (review BranchActionMergeReview) headName() string {
	return strings.TrimPrefix(review.target.HeadRef(), "refs/heads/")
}

func (review BranchActionMergeReview) SourceOnlyCount() int { return review.sourceOnly }
func (review BranchActionMergeReview) HeadOnlyCount() int   { return review.headOnly }

// PrepareBranchActionMergeReview retains Git's last branch.mergeOptions value,
// followed by application arguments. The eventual command must clear implicit
// branch options and pass these captured arguments once, in the same order.
func (self *BranchCommands) PrepareBranchActionMergeReview(target BranchActionTarget, applicationArguments string) (BranchActionMergeReview, error) {
	if err := self.CheckBranchActionTarget(target); err != nil {
		return BranchActionMergeReview{}, err
	}
	bare, err := self.namedCheckoutContextIsBare()
	if err != nil {
		return BranchActionMergeReview{}, err
	}
	if bare || target.HeadRef() == "" {
		return BranchActionMergeReview{}, errors.New("Can't merge: no branch is checked out.")
	}
	state, err := self.readPlacementRef(target.HeadRef())
	if err != nil {
		return BranchActionMergeReview{}, err
	}
	if state.symbolic != "" {
		name, to := strings.TrimPrefix(target.HeadRef(), "refs/heads/"), strings.TrimPrefix(state.symbolic, "refs/heads/")
		return BranchActionMergeReview{}, fmt.Errorf("Can't merge: %s is a symbolic ref to %s. Use %s instead.", name, to, to)
	}
	if err := self.rejectWorktreeOperation("start a merge"); err != nil {
		return BranchActionMergeReview{}, err
	}
	review := BranchActionMergeReview{target: target, applicationArguments: applicationArguments}
	if err := self.readBranchActionMergeConfiguration(&review); err != nil {
		return BranchActionMergeReview{}, err
	}
	indexEntries, err := self.branchActionMergeIndexEntries()
	if err != nil {
		return BranchActionMergeReview{}, err
	}
	review.indexEntries = indexEntries
	output, _, err := self.cmd.New(NewGitCmd("diff").Arg("--cached", "--name-only", "--no-renames", "--no-ext-diff", "--no-textconv", "-z", "--").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return BranchActionMergeReview{}, err
	}
	if output != "" && !strings.HasSuffix(output, "\x00") {
		return BranchActionMergeReview{}, utils.BugError("Git returned unterminated staged paths")
	}
	review.stagedPaths = nulPaths([]byte(output))
	if target.HeadOID() == "" {
		review.canFastForward = true
	} else {
		sync := &SyncCommands{GitCommon: self.GitCommon}
		review.canFastForward, err = sync.branchSyncIsCommitAncestor(target.HeadOID(), target.SourceOID())
		if err != nil {
			return BranchActionMergeReview{}, err
		}
		review.alreadyMerged, err = sync.branchSyncIsCommitAncestor(target.SourceOID(), target.HeadOID())
		if err != nil {
			return BranchActionMergeReview{}, err
		}
	}
	review.sourceOnly, review.headOnly, err = self.mergeCommitCounts(target)
	if err != nil {
		return BranchActionMergeReview{}, err
	}
	if err := self.CheckBranchActionTarget(target); err != nil {
		return BranchActionMergeReview{}, err
	}
	return review, nil
}

// branchActionMergeIndexEntries reads the index entries that a merge review binds.
// It is one Git query, so a handoff can compare the index without a full review.
func (self *BranchCommands) branchActionMergeIndexEntries() (string, error) {
	output, _, err := self.cmd.New(NewGitCmd("ls-files").Arg("--stage", "-z").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return "", err
	}
	if err := validateBranchActionMergeIndex(output); err != nil {
		return "", err
	}
	return output, nil
}

// CheckBranchActionMergeReview deliberately does not invoke merge-tree again.
// Final validation must not repeat configured low-level merge drivers.
func (self *BranchCommands) CheckBranchActionMergeReview(review BranchActionMergeReview) error {
	fresh, err := self.PrepareBranchActionMergeReview(review.target, review.applicationArguments)
	if err != nil {
		return err
	}
	if fresh.configSignature != review.configSignature || fresh.indexEntries != review.indexEntries ||
		!slices.Equal(fresh.stagedPaths, review.stagedPaths) || !slices.Equal(fresh.arguments, review.arguments) ||
		fresh.defaultFF != review.defaultFF || !slices.Equal(fresh.defaultStrategies, review.defaultStrategies) ||
		fresh.canFastForward != review.canFastForward || fresh.alreadyMerged != review.alreadyMerged ||
		fresh.sourceOnly != review.sourceOnly || fresh.headOnly != review.headOnly {
		return ErrBranchActionChanged
	}
	return nil
}

func (self *BranchCommands) readBranchActionMergeConfiguration(review *BranchActionMergeReview) error {
	sync := &SyncCommands{GitCommon: self.GitCommon}
	entries, err := sync.branchSyncConfigEntries()
	if err != nil {
		return err
	}
	digest := sha256.New()
	var branchOptions string
	for _, entry := range entries {
		// Keep this digest private: configuration may contain credentials. It
		// also binds hook, signing and externally included configuration values.
		writeBranchSyncConfigEntry(digest, entry)
		switch entry.key {
		case "branch." + strings.TrimPrefix(review.target.HeadRef(), "refs/heads/") + ".mergeoptions":
			if !entry.hasValue {
				return fmt.Errorf("Can't merge: %s has no value. Set it or unset it.", entry.key)
			}
			branchOptions = entry.value
		case "pull.twohead":
			if !entry.hasValue {
				return errors.New("Can't merge: pull.twohead has no value. Set a strategy or unset it.")
			}
			// Native merge splits on literal spaces, retaining empty entries.
			// Tabs, quotes and repeated spaces must not acquire new semantics.
			review.defaultStrategies = strings.Split(entry.value, " ")
		}
	}
	review.configSignature = hex.EncodeToString(digest.Sum(nil))
	review.defaultFF = "true"
	ff, found, err := sync.pullReviewConfig("merge.ff")
	if err != nil {
		return err
	}
	if found && (ff == "true" || ff == "false" || ff == "only") {
		review.defaultFF = ff // Git ignores unrecognized future values.
	}
	for _, source := range []struct{ name, value string }{
		{"branch." + strings.TrimPrefix(review.target.HeadRef(), "refs/heads/") + ".mergeoptions", branchOptions},
		{"git.merging.args", review.applicationArguments},
	} {
		args, records, err := parseBranchActionMergeOptionRecords(source.value)
		if err != nil {
			return fmt.Errorf("Can't merge: %s can't be used: %w", source.name, err)
		}
		review.arguments = append(review.arguments, args...)
		review.records = append(review.records, records...)
	}
	return nil
}

// mergeCommitCounts counts the commits that only the source, and only HEAD,
// reaches. An unborn HEAD has none, so every source commit counts as the source's.
func (self *BranchCommands) mergeCommitCounts(target BranchActionTarget) (int, int, error) {
	sync := &SyncCommands{GitCommon: self.GitCommon}
	if target.HeadOID() == "" {
		count, err := sync.countCommitsNotIn(target.SourceOID(), "")
		return count, 0, err
	}
	sourceOnly, err := sync.countCommitsNotIn(target.SourceOID(), target.HeadOID())
	if err != nil {
		return 0, 0, err
	}
	headOnly, err := sync.countCommitsNotIn(target.HeadOID(), target.SourceOID())
	return sourceOnly, headOnly, err
}

func validateBranchActionMergeIndex(output string) error {
	for output != "" {
		entry, rest, terminated := strings.Cut(output, "\x00")
		metadata, path, hasPath := strings.Cut(entry, "\t")
		fields := strings.Fields(metadata)
		if !terminated || !hasPath || path == "" || len(fields) != 3 || !IsFullObjectID(fields[1]) {
			return utils.BugError("Git returned invalid merge index entries")
		}
		if fields[2] != "0" {
			return errors.New("Can't merge: some files have conflicts. Resolve them first.")
		}
		output = rest
	}
	return nil
}
