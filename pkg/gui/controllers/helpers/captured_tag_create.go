package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type capturedTagCreateFlow struct {
	repository  *capturedActionRepository
	commits     *CommitsHelper
	overrideGpg bool
	onCreate    func()
	// sourceName names the source in the messages: HEAD, a short hash or a short ref name.
	sourceName  string
	submitted   bool
	executing   bool
	cancelled   bool
	callbackRun bool
	target      git_commands.BranchActionTarget
	plan        git_commands.BranchActionTagCreatePlan
	// existing describes the tag that the plan would move or replace.
	existing tagMoveQuestion
}

// tagMoveQuestion is what the question about an existing tag shows: the commit
// the tag points to now and the commit the new tag would point to.
type tagMoveQuestion struct {
	sameCommit               bool
	oldLocation, newLocation string
}

// tagSourceName names a source of a tag in its messages.
func tagSourceName(ref string) string {
	switch {
	case ref == "":
		return "HEAD"
	case git_commands.IsFullObjectID(ref):
		return utils.ShortHash(ref)
	}
	return strings.TrimPrefix(ShortBranchName(ref), "refs/tags/")
}

// tagLocation names a commit by its short hash and its subject.
func tagLocation(hash string, subject string) string {
	location := promptmark.Hash(utils.ShortHash(hash))
	if subject != "" {
		location += " " + presentation.CommitSubject(subject)
	}
	return location
}

// isTagNameRefusal reports whether err refuses the typed name, so that the
// message panel opens again with the typed name and message.
func isTagNameRefusal(err error) bool {
	var invalid *git_commands.InvalidTagNameError
	return errors.Is(err, git_commands.ErrTagNameEmpty) || errors.As(err, &invalid)
}

// openCapturedCreateTagPrompt captures the selected reference and repository
// before any asynchronous inspection or UI callback can run.
func (self *TagsHelper) openCapturedCreateTagPrompt(ref string, onCreate func()) error {
	flow := &capturedTagCreateFlow{
		repository:  captureActionRepository(self.c),
		commits:     self.commitsHelper,
		overrideGpg: self.c.UserConfig().Git.OverrideGpg,
		onCreate:    onCreate,
		sourceName:  tagSourceName(ref),
	}
	return self.c.WithWaitingStatus(fmt.Sprintf(self.c.Tr.TagCheckingSource, flow.sourceName), func(gocui.Task) error {
		if err := flow.repository.checkRepository(); err != nil {
			return err
		}
		var err error
		if ref == "" {
			flow.target, err = flow.repository.git.Branch.PrepareBranchActionHeadTarget()
		} else {
			var oid string
			oid, err = flow.repository.git.Branch.ResolveBranchActionCommit(ref)
			if err == nil {
				flow.target, err = flow.repository.git.Branch.PrepareBranchActionTarget(ref, oid)
			}
		}
		if err != nil {
			return err
		}
		flow.repository.c.OnUIThread(func() error { return flow.openMessagePanel("", "") })
		return nil
	})
}

// tagError maps the errors of the flow to their messages. A source that changed
// since the panel opened is named, and any other error passes through.
func (flow *capturedTagCreateFlow) tagError(err error) error {
	tr := flow.repository.c.Tr
	var invalid *git_commands.InvalidTagNameError
	var symbolic *git_commands.TagSymbolicRefError
	switch {
	case errors.Is(err, git_commands.ErrTagNameEmpty):
		return errors.New(tr.TagNameEmpty)
	case errors.As(err, &invalid):
		return errors.New(utils.ResolvePlaceholderString(tr.TagNameInvalid, map[string]string{"name": invalid.Name}))
	case errors.As(err, &symbolic):
		return errors.New(utils.ResolvePlaceholderString(tr.TagSymbolicRef, map[string]string{"name": symbolic.Name}))
	case errors.Is(err, git_commands.ErrBranchActionChanged):
		// Either the source or HEAD is not what it was when the panel opened.
		if flow.sourceName == "HEAD" {
			return errors.New(tr.TagHeadChanged)
		}
		return fmt.Errorf(tr.TagSourceChanged, flow.sourceName)
	case errors.Is(err, git_commands.ErrTagChanged):
		return fmt.Errorf(tr.TagChanged, flow.plan.Name())
	}
	return err
}

func (flow *capturedTagCreateFlow) checkUI() error {
	if err := flow.repository.checkRepository(); err != nil {
		return err
	}
	if flow.executing || flow.cancelled {
		return git_commands.ErrBranchActionChanged
	}
	return nil
}

// openMessagePanel opens the panel with name and description, which are what the
// user typed when a refused name reopens it.
func (flow *capturedTagCreateFlow) openMessagePanel(name, description string) error {
	if err := flow.checkUI(); err != nil {
		return err
	}
	c := flow.repository.c
	initialMessage := name
	if description != "" {
		initialMessage += "\n\n" + description
	}
	flow.commits.OpenCommitMessagePanel(&OpenCommitMessagePanelOpts{
		CommitIndex: context.NoCommitIndex, InitialMessage: initialMessage,
		SummaryTitle: c.Tr.TagNameTitle, DescriptionTitle: c.Tr.TagMessageTitle,
		PreserveMessage: false,
		OnConfirm:       flow.submitName,
	})
	return nil
}

func (flow *capturedTagCreateFlow) submitName(name, description string) error {
	if err := flow.checkUI(); err != nil {
		return err
	}
	if flow.submitted {
		return git_commands.ErrBranchActionChanged
	}
	flow.submitted = true
	c := flow.repository.c
	return c.WithWaitingStatus(fmt.Sprintf(c.Tr.TagCheckingName, name), func(gocui.Task) error {
		if err := flow.repository.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.prepare(name, description)
		if err != nil {
			if isTagNameRefusal(err) {
				// Nothing has been written. The panel opens again with the typed text.
				refusal := flow.tagError(err).Error()
				c.OnUIThread(func() error {
					flow.submitted = false
					c.ErrorToast(refusal)
					return flow.openMessagePanel(name, description)
				})
				return nil
			}
			return flow.tagError(err)
		}
		flow.plan = plan
		c.OnUIThread(func() error { return flow.review() })
		return nil
	})
}

// prepare checks the source and the name, and reads the commits that the
// question about an existing tag shows. It runs on a worker.
func (flow *capturedTagCreateFlow) prepare(name, description string) (git_commands.BranchActionTagCreatePlan, error) {
	repository := flow.repository
	// The errors are returned as they are: submitName tells a refused name apart
	// by its type, and maps the other errors with tagError.
	if err := repository.git.Branch.CheckBranchActionTarget(flow.target); err != nil {
		return git_commands.BranchActionTagCreatePlan{}, err
	}
	plan, err := repository.git.Tag.PrepareBranchActionTagCreate(flow.target, name, description)
	if err != nil {
		return git_commands.BranchActionTagCreatePlan{}, err
	}
	if plan.DestinationExists() {
		flow.existing, err = flow.describeExisting(plan)
		if err != nil {
			return git_commands.BranchActionTagCreatePlan{}, err
		}
	}
	return plan, nil
}

// describeExisting reads the old and the new commit of a tag that exists. An
// old tag that does not point to a commit is shown by its object's short hash.
func (flow *capturedTagCreateFlow) describeExisting(plan git_commands.BranchActionTagCreatePlan) (tagMoveQuestion, error) {
	repository := flow.repository
	oldCommit, err := repository.git.Tag.BranchActionTagCreateOldCommit(plan)
	if err != nil {
		return tagMoveQuestion{}, err
	}
	oldHash, oldSubject := plan.OldOID(), ""
	if oldCommit != "" {
		oldHash = oldCommit
		if oldSubject, err = repository.git.Commit.GetCommitSubject(oldCommit); err != nil {
			return tagMoveQuestion{}, err
		}
	}
	newCommit := plan.Target().SourceOID()
	newSubject, err := repository.git.Commit.GetCommitSubject(newCommit)
	if err != nil {
		return tagMoveQuestion{}, err
	}
	return tagMoveQuestion{
		sameCommit:  oldCommit == newCommit,
		oldLocation: tagLocation(oldHash, oldSubject),
		newLocation: tagLocation(newCommit, newSubject),
	}, nil
}

func (flow *capturedTagCreateFlow) review() error {
	if err := flow.checkUI(); err != nil {
		return err
	}
	c := flow.repository.c
	if !flow.plan.DestinationExists() {
		return flow.execute(flow.plan)
	}
	title, template := c.Tr.TagMoveTitle, c.Tr.TagMovePrompt
	if flow.existing.sameCommit {
		title, template = c.Tr.TagReplaceTitle, c.Tr.TagReplacePrompt
	}
	prompt := utils.ResolvePlaceholderString(template, map[string]string{
		"tagName":     flow.plan.Name(),
		"oldLocation": flow.existing.oldLocation,
		"newLocation": flow.existing.newLocation,
	})
	c.Confirm(types.ConfirmOpts{
		Title: title, Prompt: prompt, HandleClose: flow.cancel,
		HandleConfirm: func() error { return flow.execute(flow.plan.WithOverwriteApproved()) },
	})
	return nil
}

func (flow *capturedTagCreateFlow) execute(plan git_commands.BranchActionTagCreatePlan) error {
	if err := flow.repository.checkRepository(); err != nil {
		return err
	}
	if !flow.submitted || flow.executing || flow.cancelled {
		return git_commands.ErrBranchActionChanged
	}
	flow.executing = true
	repository := flow.repository
	c := repository.c
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: c.Tr.CreatingTag}, func(gocui.Task) error {
		if err := repository.checkRepository(); err != nil {
			return err
		}
		cmd, err := repository.git.Tag.BranchActionTagCreateCommand(plan)
		if err != nil {
			return flow.finish(flow.tagError(err))
		}
		if plan.Annotated() {
			c.LogAction(c.Tr.Actions.CreateAnnotatedTag)
		} else {
			c.LogAction(c.Tr.Actions.CreateLightweightTag)
		}
		if plan.Signed() && !flow.overrideGpg {
			c.OnUIThread(func() error { return flow.runTerminal(plan) })
			return nil
		}
		return flow.finish(cmd.Run())
	})
}

func (flow *capturedTagCreateFlow) cancel() error {
	if err := flow.repository.checkRepository(); err != nil {
		return err
	}
	if flow.executing || flow.cancelled {
		return git_commands.ErrBranchActionChanged
	}
	flow.cancelled = true
	return nil
}

func (flow *capturedTagCreateFlow) runTerminal(plan git_commands.BranchActionTagCreatePlan) error {
	repository := flow.repository
	if err := repository.checkRepository(); err != nil {
		return err
	}
	cmd, err := repository.git.Tag.BranchActionTagCreateCommand(plan)
	if err != nil {
		return flow.finish(flow.tagError(err))
	}
	_, result := repository.c.RunSubprocess(cmd.ReturnWithoutPrompt(nil))
	if err := repository.checkRepository(); err != nil {
		return errors.Join(result, err)
	}
	return flow.finish(result)
}

func (flow *capturedTagCreateFlow) finish(result error) error {
	repository := flow.repository
	if err := repository.checkRepository(); err != nil {
		return errors.Join(result, err)
	}
	repository.c.OnUIThread(func() error {
		if err := repository.checkRepository(); err != nil {
			return err
		}
		repository.c.Refresh(types.RefreshOptions{
			Scope: []types.RefreshableView{types.COMMITS, types.TAGS}, BatchUIUpdates: true,
			Then: func() error {
				if err := repository.checkRepository(); err != nil {
					return err
				}
				if result == nil && flow.onCreate != nil && !flow.callbackRun {
					flow.callbackRun = true
					flow.onCreate()
				}
				return nil
			},
		})
		return nil
	})
	return result
}
