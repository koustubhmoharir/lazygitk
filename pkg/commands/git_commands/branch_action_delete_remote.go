package git_commands

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// BranchActionRemoteDeleteSelection names an explicitly chosen server branch.
// Target is the selected local/cached ref used in the review, not a claim about
// the server's current tip. RemoteRef must be a full refs/heads/ name.
type BranchActionRemoteDeleteSelection struct {
	Target    BranchActionTarget
	Remote    string
	RemoteRef string
}

// branchActionRemoteLease is the server branch as it was reviewed: the commit
// of its tracking ref. The push is refused if the server branch is elsewhere.
type branchActionRemoteLease struct {
	remoteRef, trackingRef, oid string
}

type branchActionRemoteDeleteStep struct {
	remote, signature string
	leases            []branchActionRemoteLease
}

// BranchActionRemoteDeletePlan is an opaque, read-only review snapshot of the
// server branches. Its unreachable count is the number of commits that the
// leased commits reach and no remaining branch reaches. After WithLocalDeletion
// the starts also include the local branches, and the deleted refs include
// them, so the count covers the whole deletion.
type BranchActionRemoteDeletePlan struct {
	owner            *GitCommon
	selections       []BranchActionRemoteDeleteSelection
	steps            []branchActionRemoteDeleteStep
	trackingRefs     []string
	unreachable      int
	local            []BranchActionLocalDeleteSource
	combined         bool
	configSignature  string
	headRef, headOID string
	approved         bool
	prepared         bool
}

// BranchDeleteUnmappedError means the fetch settings of the remote do not say
// which remote-tracking ref stands for the server branch.
type BranchDeleteUnmappedError struct {
	Remote, Name string
}

func (err BranchDeleteUnmappedError) Error() string {
	return fmt.Sprintf("the fetch settings of %s don't say which branch on the remote it stands for", err.Remote)
}

// BranchDeleteTrackingMissingError means no tracking ref of the server branch
// exists here: it was never fetched, or it was deleted on the server.
type BranchDeleteTrackingMissingError struct {
	Name string
}

func (err BranchDeleteTrackingMissingError) Error() string {
	return fmt.Sprintf("%s doesn't exist here. It was deleted on the remote or never fetched.", err.Name)
}

// BranchActionRemoteDeleteLease is a server branch that the plan deletes, with
// the commit it was reviewed at.
type BranchActionRemoteDeleteLease struct {
	Remote, RemoteRef, OID string
}

// BranchActionRemoteDeleteStaleError is returned when Git still refuses after
// one retry. Output is the text of that retry, which Git wrote.
type BranchActionRemoteDeleteStaleError struct {
	Refusals []BranchActionRemoteDeleteLease
	Output   string
}

func (err BranchActionRemoteDeleteStaleError) Error() string {
	return "the remote branches are no longer at the reviewed commits: " + err.Output
}

func (plan BranchActionRemoteDeletePlan) Selections() []BranchActionRemoteDeleteSelection {
	return slices.Clone(plan.selections)
}

// Leases are the server branches that the plan deletes, grouped by remote.
func (plan BranchActionRemoteDeletePlan) Leases() []BranchActionRemoteDeleteLease {
	var leases []BranchActionRemoteDeleteLease
	for _, step := range plan.steps {
		for _, lease := range step.leases {
			leases = append(leases, BranchActionRemoteDeleteLease{Remote: step.remote, RemoteRef: lease.remoteRef, OID: lease.oid})
		}
	}
	return leases
}

// TrackingRefs are potential native cache deletions. Compound local deletion
// must not count them as proof that history will remain reachable afterwards.
func (plan BranchActionRemoteDeletePlan) TrackingRefs() []string {
	return slices.Clone(plan.trackingRefs)
}

// Unreachable is the number of commits that the deletion leaves reachable from
// no branch. It is the count of the server branches alone, or, after
// WithLocalDeletion, the combined count of the local and server branches.
func (plan BranchActionRemoteDeletePlan) Unreachable() int {
	return plan.unreachable
}

func (plan BranchActionRemoteDeletePlan) WithDeletionApproved() BranchActionRemoteDeletePlan {
	plan.approved = true
	return plan
}

// WithLocalDeletion returns the plan for deleting the local branches in the same
// review. The count then covers the commits of the local branches and of the
// leased server branches together. local must come from this repository.
func (plan BranchActionRemoteDeletePlan) WithLocalDeletion(local BranchActionLocalDeletePlan) (BranchActionRemoteDeletePlan, error) {
	if !plan.prepared || !local.prepared || local.owner != plan.owner {
		return BranchActionRemoteDeletePlan{}, utils.BugError("local and remote deletion plans must come from the same repository")
	}
	return plan.withLocalSources(local.Sources())
}

func (plan BranchActionRemoteDeletePlan) withLocalSources(sources []BranchActionLocalDeleteSource) (BranchActionRemoteDeletePlan, error) {
	plan.combined = true
	plan.local = sources
	count, err := plan.countUnreachable()
	if err != nil {
		return BranchActionRemoteDeletePlan{}, err
	}
	plan.unreachable = count
	return plan, nil
}

// countUnreachable counts with the leased commits, the local commits when they
// are deleted too, and the tracking refs of the server branches excluded.
func (plan BranchActionRemoteDeletePlan) countUnreachable() (int, error) {
	var starts []string
	for _, step := range plan.steps {
		for _, lease := range step.leases {
			starts = append(starts, lease.oid)
		}
	}
	deleted := slices.Clone(plan.trackingRefs)
	for _, source := range plan.local {
		starts = append(starts, source.Info.OID)
		deleted = append(deleted, source.Info.FullRef)
	}
	return NewBranchCommands(plan.owner).countUnreachableCommits(starts, deleted)
}

func (self *SyncCommands) PrepareBranchActionRemoteDelete(selections []BranchActionRemoteDeleteSelection) (BranchActionRemoteDeletePlan, error) {
	if len(selections) == 0 {
		return BranchActionRemoteDeletePlan{}, utils.BugError("remote deletion was given no branch")
	}
	branches := NewBranchCommands(self.GitCommon)
	plan := BranchActionRemoteDeletePlan{
		owner: self.GitCommon, selections: slices.Clone(selections),
		headRef: selections[0].Target.HeadRef(), headOID: selections[0].Target.HeadOID(),
	}
	stepByRemote := make(map[string]int)
	trackingSeen := make(map[string]bool)
	for _, selection := range selections {
		if err := branches.CheckBranchActionTarget(selection.Target); err != nil {
			return BranchActionRemoteDeletePlan{}, err
		}
		if selection.Target.HeadRef() != plan.headRef || selection.Target.HeadOID() != plan.headOID {
			return BranchActionRemoteDeletePlan{}, ErrBranchActionChanged
		}
		if !strings.HasPrefix(selection.RemoteRef, "refs/heads/") {
			return BranchActionRemoteDeletePlan{}, utils.BugError("remote deletion requires a full remote branch ref under refs/heads/")
		}
		if err := self.checkBranchSyncRef(selection.RemoteRef, false); err != nil {
			return BranchActionRemoteDeletePlan{}, err
		}
		remote, err := self.InspectBranchSyncRemote(selection.Remote)
		if err != nil {
			return BranchActionRemoteDeletePlan{}, err
		}
		refs, lease, err := self.branchActionLease(remote, selection.RemoteRef)
		if err != nil {
			return BranchActionRemoteDeletePlan{}, err
		}
		for _, ref := range refs {
			// Native push updates its configured local caches as well as the
			// server. Never let that implicitly delete a local branch, tag or
			// symbolic alias, including one reserved by another worktree.
			if err := self.checkBranchSyncTrackingWrite(ref); err != nil {
				return BranchActionRemoteDeletePlan{}, err
			}
			if !trackingSeen[ref] {
				trackingSeen[ref] = true
				plan.trackingRefs = append(plan.trackingRefs, ref)
			}
		}
		index, exists := stepByRemote[remote.Name]
		if !exists {
			index = len(plan.steps)
			stepByRemote[remote.Name] = index
			plan.steps = append(plan.steps, branchActionRemoteDeleteStep{remote: remote.Name, signature: remote.Signature})
		} else if plan.steps[index].signature != remote.Signature {
			return BranchActionRemoteDeletePlan{}, ErrBranchActionChanged
		}
		if !slices.Contains(plan.steps[index].leases, lease) {
			plan.steps[index].leases = append(plan.steps[index].leases, lease)
		}
	}
	slices.Sort(plan.trackingRefs)
	var err error
	plan.configSignature, err = branches.deleteConfigSignature()
	if err != nil {
		return BranchActionRemoteDeletePlan{}, err
	}
	plan.unreachable, err = plan.countUnreachable()
	if err != nil {
		return BranchActionRemoteDeletePlan{}, err
	}
	for _, selection := range selections {
		if err := branches.CheckBranchActionTarget(selection.Target); err != nil {
			return BranchActionRemoteDeletePlan{}, err
		}
	}
	plan.prepared = true
	return plan, nil
}

// branchActionLease finds the tracking refs that the fetch settings map to
// remoteRef, and the first of them that exists here. Git's remote-tracking
// refs may disagree if several are configured; the first existing one is taken.
func (self *SyncCommands) branchActionLease(remote BranchSyncRemoteInfo, remoteRef string) ([]string, branchActionRemoteLease, error) {
	mapping, err := self.branchSyncTrackingRefs(remote.FetchRefspecs, remoteRef)
	if err != nil {
		return nil, branchActionRemoteLease{}, err
	}
	if len(mapping.refs) == 0 {
		return nil, branchActionRemoteLease{}, BranchDeleteUnmappedError{Remote: remote.Name, Name: remote.Name + "/" + strings.TrimPrefix(remoteRef, "refs/heads/")}
	}
	branches := NewBranchCommands(self.GitCommon)
	for _, ref := range mapping.refs {
		state, err := branches.readPlacementRef(ref)
		if err != nil {
			return nil, branchActionRemoteLease{}, err
		}
		if !state.exists {
			continue
		}
		if state.symbolic != "" {
			return nil, branchActionRemoteLease{}, fmt.Errorf("%s is a symbolic ref, so it cannot show the server branch's commit", ref)
		}
		return mapping.refs, branchActionRemoteLease{remoteRef: remoteRef, trackingRef: ref, oid: state.oid}, nil
	}
	return nil, branchActionRemoteLease{}, BranchDeleteTrackingMissingError{Name: strings.TrimPrefix(mapping.refs[0], "refs/remotes/")}
}

// RunBranchActionRemoteDelete runs one native push per named remote, retaining
// configured push URLs and their native partial-success behavior. The caller
// supplies its captured UI repository/generation guard. Stop on every error;
// earlier successful server/cache deletions are neither retried nor rolled back.
//
// Source snapshots are checked before the batch starts. Native pushes may then
// intentionally delete selected cached source refs. Between steps, check HEAD,
// effective configuration and cache write safety without demanding those
// already-deleted sources reappear. Every server destination stays explicit.
func (self *SyncCommands) RunBranchActionRemoteDelete(plan BranchActionRemoteDeletePlan, task gocui.Task, checkRepository func() error) error {
	if !plan.prepared || plan.owner != self.GitCommon {
		return utils.BugError("remote delete plan was not prepared by this repository instance")
	}
	if !plan.approved {
		return utils.BugError("remote branch deletion was not approved")
	}
	guard := func() error {
		if checkRepository != nil {
			return checkRepository()
		}
		return nil
	}
	if err := guard(); err != nil {
		return err
	}
	fresh, err := self.PrepareBranchActionRemoteDelete(plan.selections)
	if err != nil {
		return err
	}
	if plan.combined {
		if fresh, err = fresh.withLocalSources(plan.local); err != nil {
			return err
		}
	}
	// A count above the reviewed one means commits lost their other branches
	// after review, so the approval does not cover them.
	if fresh.configSignature != plan.configSignature || !slices.Equal(fresh.trackingRefs, plan.trackingRefs) ||
		fresh.unreachable > plan.unreachable ||
		!slices.EqualFunc(fresh.steps, plan.steps, func(a, b branchActionRemoteDeleteStep) bool {
			return a.remote == b.remote && a.signature == b.signature && slices.Equal(a.leases, b.leases)
		}) {
		return ErrBranchActionChanged
	}
	branches := NewBranchCommands(self.GitCommon)
	for _, step := range plan.steps {
		if err := guard(); err != nil {
			return err
		}
		ref, oid, err := branches.namedCheckoutHead()
		if err != nil {
			return err
		}
		if ref != plan.headRef || oid != plan.headOID {
			return ErrBranchActionChanged
		}
		signature, err := branches.deleteConfigSignature()
		if err != nil {
			return err
		}
		if signature != plan.configSignature {
			return ErrBranchActionChanged
		}
		for _, ref := range plan.trackingRefs {
			if err := self.checkBranchSyncTrackingWrite(ref); err != nil {
				return err
			}
		}
		if err := self.runBranchActionRemoteDeleteStep(step, task, guard); err != nil {
			return err
		}
	}
	return nil
}

// runBranchActionRemoteDeleteStep pushes the deletions for one remote. A ref
// that Git refuses as "stale info" is retried once with an empty lease, which
// means "must not exist on the server": the deletion succeeds if the branch is
// already gone, and is refused again if the server still has it. Retries are
// only made when every refusal is of that kind.
func (self *SyncCommands) runBranchActionRemoteDeleteStep(step branchActionRemoteDeleteStep, task gocui.Task, guard func() error) error {
	err := self.pushBranchActionDelete(step.remote, step.leases, task, guard)
	if err == nil {
		return nil
	}
	stale, other := branchActionPushRefusals(err.Error())
	if len(stale) == 0 || other > 0 {
		return err
	}
	var retry []branchActionRemoteLease
	for _, lease := range step.leases {
		if slices.Contains(stale, branchActionShortName(lease.remoteRef)) {
			retry = append(retry, branchActionRemoteLease{remoteRef: lease.remoteRef})
		}
	}
	retryErr := self.pushBranchActionDelete(step.remote, retry, task, guard)
	if retryErr == nil {
		return nil
	}
	stillStale, otherAfterRetry := branchActionPushRefusals(retryErr.Error())
	if len(stillStale) == 0 || otherAfterRetry > 0 {
		return retryErr
	}
	var refusals []BranchActionRemoteDeleteLease
	for _, lease := range step.leases {
		if slices.Contains(stillStale, branchActionShortName(lease.remoteRef)) {
			refusals = append(refusals, BranchActionRemoteDeleteLease{Remote: step.remote, RemoteRef: lease.remoteRef, OID: lease.oid})
		}
	}
	return BranchActionRemoteDeleteStaleError{Refusals: refusals, Output: retryErr.Error()}
}

// pushBranchActionDelete runs one push that deletes the leased refs. Git's own
// output is kept, not --porcelain: a pty run returns only stderr on failure,
// and porcelain status and remote messages are written to stdout.
func (self *SyncCommands) pushBranchActionDelete(remote string, leases []branchActionRemoteLease, task gocui.Task, guard func() error) error {
	args := NewGitCmd("push").configWithLiteralKey("remote."+remote+".mirror", "false", literalMirrorEnv).Config("push.autoSetupRemote=false").
		Arg("--no-follow-tags", "--recurse-submodules=no", "--delete")
	refs := make([]string, 0, len(leases))
	for _, lease := range leases {
		args.Arg("--force-with-lease=" + lease.remoteRef + ":" + lease.oid)
		refs = append(refs, lease.remoteRef)
	}
	args.Arg("--", remote).Arg(refs...)
	cmd := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).AddEnvVars(literalMirrorEnv + "=false").
		PromptOnCredentialRequest(task).DisableLockRetries()
	if err := guard(); err != nil {
		return err
	}
	result := cmd.Run()
	if err := guard(); err != nil {
		return errors.Join(result, err)
	}
	return result
}

// branchActionPushRefusals reads the refusals from a push's error text. Git
// writes one line per refused ref, such as
// " ! [rejected]        (delete) -> x (stale info)". It returns the short names
// of the refs refused as stale, and the number of refusals for any other reason.
func branchActionPushRefusals(output string) (stale []string, other int) {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "! [") {
			continue
		}
		_, dst, found := strings.Cut(line, " -> ")
		if name, isStale := strings.CutSuffix(dst, " (stale info)"); found && isStale {
			stale = append(stale, name)
		} else {
			other++
		}
	}
	return stale, other
}

func branchActionShortName(ref string) string {
	return strings.TrimPrefix(ref, "refs/heads/")
}
