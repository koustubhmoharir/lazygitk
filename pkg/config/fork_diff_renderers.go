package config

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/samber/lo"
)

// Fork: when git.diffRenderers is empty, which includes unset and an explicit
// [], the fork uses the built-in view first, then delta, then git's own diff, so
// that t d n and t d p cycle through all of them (roadmap item 15). Upstream's
// empty list meant git's own diff, with no GIT_PAGER. If delta is not on PATH,
// the delta entry is dropped, and folders and whole commits are shown by git's
// own diff, with a notice at startup (see pkg/gui/fork_diff_renderer_notice.go).
// A non-empty list the user configured is never changed, not even when it names
// delta.

// forkDeltaStyle is a delta setting that the default delta renderer passes,
// with its value for the render values, or "" to leave it to delta.
type forkDeltaStyle struct {
	key   string
	value func(DiffRendererValues) string
}

// forkDeltaStyles are the delta settings that the default delta renderer
// passes, so that its colours follow the palette.
var forkDeltaStyles = []forkDeltaStyle{
	// delta rounds colours to its 256-colour palette unless it sees COLORTERM,
	// which the screen may show true colour without.
	{"true-color", func(values DiffRendererValues) string {
		return lo.Ternary(values.TrueColor, "always", "")
	}},

	// delta's default for these is the terminal's basic blue, which many
	// terminal palettes make too dark to read on a black background.
	{"file-style", forkDeltaBlue("")},
	{"file-decoration-style", forkDeltaBlue(" ul")},
	{"hunk-header-file-style", forkDeltaBlue("")},
	{"hunk-header-line-number-style", forkDeltaBlue("")},
	{"hunk-header-decoration-style", forkDeltaBlue(" box")},
	{"line-numbers-left-style", forkDeltaBlue("")},
	{"line-numbers-right-style", forkDeltaBlue("")},

	// On a dark background, delta's default backgrounds for the changed part
	// of a line, and for whole lines once rounded to 256 colours, are bright
	// enough to drown the dimmer syntax colours of added lines, such as
	// comments. These are dark greens and reds, a little brighter for the
	// changed part of a line and the marker of an empty line. The 256-colour
	// palette has no dark greens or reds, so without true colour delta keeps
	// its own.
	{"plus-style", forkDeltaDarkTint("syntax " + forkDarkDiffTints.AddedLine)},
	{"plus-emph-style", forkDeltaDarkTint("syntax " + forkDarkDiffTints.AddedWord)},
	{"plus-empty-line-marker-style", forkDeltaDarkTint("normal " + forkDarkDiffTints.AddedWord)},
	{"minus-style", forkDeltaDarkTint("normal " + forkDarkDiffTints.RemovedLine)},
	{"minus-emph-style", forkDeltaDarkTint("normal " + forkDarkDiffTints.RemovedWord)},
	{"minus-empty-line-marker-style", forkDeltaDarkTint("normal " + forkDarkDiffTints.RemovedWord)},
}

func forkDeltaBlue(attributes string) func(DiffRendererValues) string {
	return func(values DiffRendererValues) string {
		return ForkPaletteBlue(values.LightBackground) + attributes
	}
}

func forkDeltaDarkTint(style string) func(DiffRendererValues) string {
	return func(values DiffRendererValues) string {
		return lo.Ternary(values.TrueColor && !values.LightBackground, style, "")
	}
}

// forkDeltaCommand returns the default delta renderer command for values. It
// passes the settings in forkDeltaStyles, except those that the git config sets.
// gitDeltaConfig is the git config's delta settings as `git config
// --get-regexp` prints them. A setting in a delta feature counts as set, whether
// or not the feature is in use.
func forkDeltaCommand(gitDeltaConfig string, values DiffRendererValues) string {
	configured := set.New[string]()
	for _, line := range strings.Split(gitDeltaConfig, "\n") {
		name, _, _ := strings.Cut(line, " ")
		configured.Add(strings.ToLower(name[strings.LastIndex(name, ".")+1:]))
	}

	command := "delta --" + lo.Ternary(values.LightBackground, "light", "dark") + " --paging=never --tabs=4"
	for _, style := range forkDeltaStyles {
		if value := style.value(values); value != "" && !configured.Includes(style.key) {
			command += fmt.Sprintf(` --%s="%s"`, style.key, value)
		}
	}
	return command
}

// forkLookPath finds delta on PATH. It is a variable so that tests can decide
// whether delta is present without depending on the machine they run on.
var forkLookPath = exec.LookPath

// forkDefaultDiffRenderers is the list used when the user's list is empty and
// delta is on PATH. The built-in view comes first, so it is the renderer a file's
// diff starts with; delta and git's own diff follow for folders, whole commits and
// the other renderers that t d n reaches.
func forkDefaultDiffRenderers(gitDeltaConfig string) []DiffRendererConfig {
	return []DiffRendererConfig{
		{Type: "builtin"},
		{Name: "delta", ColorArg: "always", forkResolveCommand: func(values DiffRendererValues) string {
			return forkDeltaCommand(gitDeltaConfig, values)
		}},
		{Type: "rawGit", Name: "default"},
	}
}

// forkFallbackDiffRenderers is the list used when the user's list is empty and
// delta is not on PATH: the built-in view, then git's own diff.
func forkFallbackDiffRenderers() []DiffRendererConfig {
	return []DiffRendererConfig{
		{Type: "builtin"},
		{Type: "rawGit", Name: "default"},
	}
}

// activeDiffRendererConfig returns the entry that the command accessors answer for. The
// built-in view has no command of its own, and it shows one file only, so while it is
// current, a folder, a whole commit or a submodule is shown by the first entry that is
// not the built-in view, or by git's own diff when there is none.
func (self *DiffRendererConfigManager) activeDiffRendererConfig() *DiffRendererConfig {
	current := self.currentDiffRendererConfig()
	if current == nil || current.getType() != DiffRendererType_Builtin {
		return current
	}
	diffRenderers, _ := self.forkEffectiveDiffRenderers()
	for i := range diffRenderers {
		if diffRenderers[i].getType() != DiffRendererType_Builtin {
			return &diffRenderers[i]
		}
	}
	return &DiffRendererConfig{Type: "rawGit"}
}

// IsBuiltinSelected reports whether the current diff renderer is the built-in view.
func (self *DiffRendererConfigManager) IsBuiltinSelected() bool {
	current := self.currentDiffRendererConfig()
	return current != nil && current.getType() == DiffRendererType_Builtin
}

// ShowsWholeFile reports whether the built-in view shows the whole file rather than the
// context around each change. It is kept for the session, whichever renderer is current.
func (self *DiffRendererConfigManager) ShowsWholeFile() bool {
	return self.wholeFile
}

// ToggleWholeFile switches the built-in view between the whole file and the context size.
func (self *DiffRendererConfigManager) ToggleWholeFile() {
	self.wholeFile = !self.wholeFile
}

// DiffLayout says how the built-in view lays out the two versions of a file: automatically,
// chosen by the width of the pane, side by side, or inline.
type DiffLayout int

const (
	// DiffLayoutAutomatic is side by side when the pane is wide enough, and inline otherwise.
	DiffLayoutAutomatic DiffLayout = iota
	// DiffLayoutSideBySide shows the old version on the left and the new one on the right.
	DiffLayoutSideBySide
	// DiffLayoutInline shows the removed and added lines one after the other.
	DiffLayoutInline
)

// Layout returns how the built-in view lays out its rows. It is kept for the session, whichever
// renderer is current.
func (self *DiffRendererConfigManager) Layout() DiffLayout {
	return self.layout
}

// CycleLayout moves the built-in view's layout on to the next one: automatic, side by side, inline,
// and back to automatic.
func (self *DiffRendererConfigManager) CycleLayout() {
	self.layout++
	if self.layout > DiffLayoutInline {
		self.layout = DiffLayoutAutomatic
	}
}

// forkDeltaAvailability caches the PATH lookup for delta, which does not change
// while lazygitk runs, so that renders don't repeat it.
type forkDeltaAvailability struct {
	checked bool
	found   bool
}

func (self *forkDeltaAvailability) available() bool {
	if !self.checked {
		_, err := forkLookPath("delta")
		self.found = err == nil
		self.checked = true
	}
	return self.found
}

// forkEffectiveDiffRenderers returns the renderer list the manager uses. A
// non-empty user list is returned unchanged. An empty one gets the fork default,
// without delta when delta is not on PATH; fellBack reports that case. The
// result is never empty.
func (self *DiffRendererConfigManager) forkEffectiveDiffRenderers() (diffRenderers []DiffRendererConfig, fellBack bool) {
	userDiffRenderers := self.getUserConfig().Git.DiffRenderers
	if len(userDiffRenderers) > 0 {
		return userDiffRenderers, false
	}
	if self.forkDelta.available() {
		return forkDefaultDiffRenderers(self.forkGitDeltaConfig()), false
	}
	return forkFallbackDiffRenderers(), true
}

// DefaultDiffRendererFellBack reports whether the fork default applies without
// delta, because delta is not on PATH. The GUI shows a notice for it once at
// startup.
func (self *DiffRendererConfigManager) DefaultDiffRendererFellBack() bool {
	_, fellBack := self.forkEffectiveDiffRenderers()
	return fellBack
}

// SetForkGitDeltaConfig sets where the default delta command finds the git
// config's delta settings: a function that returns them as `git config
// --get-regexp` prints them.
func (self *DiffRendererConfigManager) SetForkGitDeltaConfig(getGitDeltaConfig func() string) {
	self.getForkGitDeltaConfig = getGitDeltaConfig
}

func (self *DiffRendererConfigManager) forkGitDeltaConfig() string {
	if self.getForkGitDeltaConfig == nil {
		return ""
	}
	return self.getForkGitDeltaConfig()
}
