package gui

import (
	"fmt"
	"strings"

	appTypes "github.com/jesseduffield/lazygit/pkg/app/types"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
)

// StartEmpty defers repository setup until the first successful s n, n c or n r.
// A bare launch directory is where n r creates its repository in the parent.
func (gui *Gui) StartEmpty(bare bool) {
	gui.emptyStart = true
	gui.emptyStartInBare = bare
}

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
	// first-layout hooks (app startup and repository load).
	gui.ViewsSetup = true
	gui.State.ViewsSetup = true
	gui.c.Context().Push(status, types.OnFocusOpts{})
	gui.drawEmptyWorkspace()
	// From the main loop, by which time Run has recorded the test.
	gui.g.Update(func(*gocui.Gui) error {
		gui.handleTestMode()
		return nil
	})
	return nil
}

func (gui *Gui) emptyActions() []*types.Binding {
	status := gui.Views.Status.Name()
	actions := []*types.Binding{
		{ViewName: status, CommandID: "repo.open-path", Verb: "switch-repository", Description: gui.Tr.OpenRepository, DisplayOnScreen: true, Handler: gui.helpers.Repos.OpenRepoPathPrompt},
		{ViewName: status, CommandID: "repo.clone", Verb: "clone", Description: gui.Tr.CloneRepository, DisplayOnScreen: true, Handler: func() error { return gui.helpers.Repos.OpenCloneRepoPrompt(gui.InitialDir) }},
		{ViewName: status, CommandID: "repo.create", Verb: "create-repository", Description: gui.Tr.CreateRepository, DisplayOnScreen: true, Handler: func() error { return gui.helpers.Repos.OpenCreateRepoPrompt(gui.InitialDir, gui.emptyStartInBare) }},
		{ViewName: status, CommandID: "diff.compare-directories", Verb: "compare-directories", Description: gui.Tr.CompareDirectories, DisplayOnScreen: true, Handler: gui.promptForDirComparison},
		{ViewName: status, CommandID: "diff.compare-files", Verb: "compare-files", Description: gui.Tr.CompareFiles, DisplayOnScreen: true, Handler: gui.promptForFileComparison},
		{ViewName: status, CommandID: "diff.scratch", Verb: "compare-text", Description: gui.Tr.CompareScratch, DisplayOnScreen: true, Handler: gui.openScratchComparison},
		{ViewName: status, CommandID: "app.quit", Verb: "quit", Description: gui.Tr.Quit, DisplayOnScreen: true, Handler: func() error {
			return gui.c.ConfirmIf(gui.UserConfig().ConfirmOnQuit, types.ConfirmOpts{Prompt: gui.Tr.ConfirmQuit, HandleConfirm: func() error { return gocui.ErrQuit }})
		}},
	}
	projected, err := gui.projectForkBindings(actions)
	if err != nil {
		panic(err)
	}
	return projected
}

// attachWithoutRepository attaches what a comparison of files uses before a repository is open:
// the focused diff, the diff editor and the commands that act on neither a repository nor a panel.
func (gui *Gui) attachWithoutRepository(common *controllers.ControllerCommon) {
	ctx := gui.State.Contexts
	scroll := controllers.NewVerticalScrollControllerFactory(common)
	search := controllers.NewSearchControllerFactory(common)
	controllers.AttachControllers(ctx.Normal,
		controllers.NewMainViewController(common, ctx.Normal, ctx.NormalSecondary),
		scroll.Create(ctx.Normal),
		search.Create(ctx.Normal),
	)
	controllers.AttachControllers(ctx.DirDiff,
		controllers.NewFilterControllerFactory(common).Create(ctx.DirDiff),
		controllers.NewListControllerFactory(common).Create(ctx.DirDiff),
	)
	controllers.AttachControllers(ctx.DiffEditor, controllers.NewDiffEditorController(common, ctx.DiffEditor))
	gui.connectDiffEditor()
	controllers.AttachControllers(ctx.CommandLog, controllers.NewCommandLogController(common))
	controllers.AttachControllers(ctx.Search, controllers.NewSearchPromptController(common))
	controllers.AttachControllers(ctx.Global,
		controllers.NewGlobalController(common),
		controllers.NewContextLinesController(common),
	)
	// The Status panel has no dashboard without a repository.
	ctx.Status.AddOnRenderToMainFn(func() {
		if gui.comparingFiles() {
			controllers.DrawFileComparison(common)
			return
		}
		gui.c.RenderToMainViews(types.RefreshMainOpts{
			Pair: gui.normalMainContextPair(),
			Main: &types.ViewUpdateOpts{Title: gui.Tr.EmptyWorkspaceTitle, Task: types.NewRenderStringTask(gui.emptyWorkspaceText())},
		})
	})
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
	gui.Views.Status.SetContent(style.AttrBold.Sprint(gui.Tr.EmptyWorkspaceStatus))
	gui.Views.Main.Title = gui.Tr.EmptyWorkspaceTitle
	gui.Views.Main.SetContent(gui.emptyWorkspaceText())
}

func (gui *Gui) emptyWorkspaceText() string {
	var text strings.Builder
	fmt.Fprintf(&text, "\n  %s\n\n", style.AttrBold.Sprint(gui.InitialDir))
	for _, action := range gui.emptyActions() {
		if keys := action.KeyLabels(); len(keys) > 0 {
			fmt.Fprintf(&text, "  %s  %s\n", theme.OptionsFgColor.Sprint(fmt.Sprintf("%-4s", keys[0])), action.Description)
		}
	}
	return text.String()
}
