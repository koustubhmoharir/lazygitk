package gui

import (
	"fmt"
	"strings"

	appTypes "github.com/jesseduffield/lazygit/pkg/app/types"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// StartEmpty defers repository setup until the first successful s n or init.
func (gui *Gui) StartEmpty() { gui.emptyStart = true }

func (gui *Gui) startRepoRoutines() {
	gui.waitForIntro.Add(1)
	gui.BackgroundRoutineMgr.startBackgroundRoutines()
	gui.Helpers().SuspendResume.InstallResumeSignalHandler()
}

func (gui *Gui) setupEmptyWorkspace() error {
	if err := gui.onUserConfigLoaded(); err != nil {
		return err
	}
	status := gui.resetState(appTypes.StartArgs{})
	gui.State.ScreenMode = types.SCREEN_NORMAL
	gui.resetHelpersAndControllers()
	if err := gui.onRepoViewReset(); err != nil {
		return err
	}
	// Keep normal layout and popup focus changes, but defer the two
	// first-layout hooks (startup notices and repository load).
	gui.ViewsSetup = true
	gui.State.ViewsSetup = true
	gui.c.Context().Push(status, types.OnFocusOpts{})
	gui.drawEmptyWorkspace()
	return nil
}

func (gui *Gui) emptyActions() []*types.Binding {
	status := gui.Views.Status.Name()
	actions := []*types.Binding{
		{ViewName: status, CommandID: "repo.open-path", Verb: "switch-repository", Description: "Open repository", DisplayOnScreen: true, Handler: gui.helpers.Repos.OpenRepoPathPrompt},
		{ViewName: status, CommandID: "app.quit", Verb: "quit", Description: gui.Tr.Quit, DisplayOnScreen: true, Handler: func() error {
			return gui.c.ConfirmIf(gui.UserConfig().ConfirmOnQuit, types.ConfirmOpts{Prompt: gui.Tr.ConfirmQuit, HandleConfirm: func() error { return gocui.ErrQuit }})
		}},
	}
	projected, err := gui.projectForkBindings(actions)
	if err != nil {
		panic(err)
	}
	if gui.UserConfig().NotARepository == "prompt" {
		projected = append(projected, &types.Binding{
			ViewName: status, CommandID: "repo.initialize", Verb: "initialize", Description: "Initialize here",
			Keys: []gocui.Key{gocui.NewKeyRune('i')}, DisplayOnScreen: true, Handler: gui.confirmEmptyInit,
		})
	}
	return projected
}

// Only attach actions with a valid target. No global Git commands, custom
// commands, side-panel navigation or tab click bindings before the first open.
func (gui *Gui) emptyBindings() ([]*types.Binding, []*types.Binding, []*gocui.ViewMouseBinding) {
	opts := gui.c.KeybindingsOpts()
	bindings := gui.emptyActions()
	ctx := gui.State.Contexts
	popups := []types.Context{ctx.Menu, ctx.Confirmation, ctx.Prompt, ctx.Suggestions}
	mouse := make([]*gocui.ViewMouseBinding, 0, len(popups))
	for _, c := range popups {
		for _, binding := range c.GetKeybindings(opts) {
			binding.ViewName = c.GetViewName()
			bindings = append(bindings, binding)
		}
		mouse = append(mouse, c.GetMouseKeybindings(opts)...)
	}
	return bindings, nil, mouse
}

func (gui *Gui) drawEmptyWorkspace() {
	gui.Views.Status.SetContent(style.AttrBold.Sprint("No repository open"))
	gui.Views.Main.Title = "Repositories"
	var text strings.Builder
	fmt.Fprintf(&text, "\n  %s\n\n", style.AttrBold.Sprint(gui.InitialDir))
	for _, action := range gui.emptyActions() {
		if keys := action.KeyLabels(); len(keys) > 0 {
			fmt.Fprintf(&text, "  %s  %s\n", theme.OptionsFgColor.Sprint(fmt.Sprintf("%-4s", keys[0])), action.Description)
		}
	}
	gui.Views.Main.SetContent(text.String())
}

func (gui *Gui) confirmEmptyInit() error {
	gui.c.Confirm(types.ConfirmOpts{
		Title:  "Initialize repository",
		Prompt: "Create a Git repository in " + promptmark.Path(gui.InitialDir) + "?",
		HandleConfirm: func() error {
			gui.c.Prompt(types.PromptOpts{
				Title:           "Initial branch (blank for Git default)",
				AllowEmptyInput: true,
				HandleConfirm: func(branch string) error {
					args := []string{"git", "init"}
					if branch = strings.TrimSpace(branch); branch != "" {
						args = append(args, "--initial-branch="+branch)
					}
					if err := gui.os.Cmd.New(args).Run(); err != nil {
						return err
					}
					return gui.helpers.Repos.DispatchSwitchTo(gui.InitialDir, gui.Tr.ErrRepositoryMovedOrDeleted, context.NO_CONTEXT)
				},
			})
			return nil
		},
	})
	return nil
}
