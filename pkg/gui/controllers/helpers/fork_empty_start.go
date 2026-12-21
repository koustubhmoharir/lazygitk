package helpers

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type emptyStart struct {
	cwd                                  string
	allowInit                            bool
	open                                 func(string) error
	browsing, prefix, initialize, opened bool
	message                              string
	suggestions                          []*types.Suggestion
	selected                             int
}

// ChooseInitialRepo presents a repository-independent startup screen.
func ChooseInitialRepo(cwd string, allowInit bool, open func(string) error) (bool, error) {
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue})
	if err != nil {
		return false, err
	}
	defer g.Close()
	s := &emptyStart{cwd: cwd, allowInit: allowInit, open: open, selected: -1}
	g.SetManagerFunc(s.layout)
	s.bind(g)
	err = g.MainLoop()
	if errors.Is(err, gocui.ErrQuit) && (s.initialize || s.opened) {
		return s.initialize, nil
	}
	return false, err
}

func (s *emptyStart) refresh(input string) {
	s.message = ""
	if input == "" {
		input = s.defaultPath()
	}
	s.suggestions = repoPathSuggestions(input, s.cwd, userHomeDir())
	s.selected = -1
}

func (s *emptyStart) defaultPath() string {
	return strings.TrimSuffix(filepath.Clean(s.cwd), string(filepath.Separator)) + string(filepath.Separator)
}

func (s *emptyStart) confirm(g *gocui.Gui, v *gocui.View) error {
	if g.IsPasting {
		return nil
	}
	input := v.TextArea.GetContent()
	if s.selected >= 0 {
		input = s.suggestions[s.selected].Value
	}
	if err := s.open(resolveRepoPath(input, s.cwd, userHomeDir())); err != nil {
		s.message = err.Error()
		return nil
	}
	s.opened = true
	return gocui.ErrQuit
}

func (s *emptyStart) bind(g *gocui.Gui) {
	g.SetKeybinding("", gocui.NewKeyStrMod("c", gocui.ModCtrl), func(*gocui.Gui, *gocui.View) error { return gocui.ErrQuit })
	g.SetKeybinding("landing", gocui.NewKeyRune('q'), func(*gocui.Gui, *gocui.View) error { return gocui.ErrQuit })
	g.SetKeybinding("landing", gocui.NewKeyRune('i'), func(*gocui.Gui, *gocui.View) error {
		if s.allowInit {
			s.initialize = true
			return gocui.ErrQuit
		}
		return nil
	})
	g.SetKeybinding("landing", gocui.NewKeyName(gocui.KeyEsc), func(*gocui.Gui, *gocui.View) error { s.prefix = false; return nil })
	g.SetKeybinding("landing", gocui.NewKeyRune('s'), func(*gocui.Gui, *gocui.View) error { s.prefix = true; return nil })
	g.SetKeybinding("landing", gocui.NewKeyRune('n'), func(g *gocui.Gui, _ *gocui.View) error {
		if !s.prefix {
			return nil
		}
		s.prefix = false
		s.browsing = true
		s.refresh(s.defaultPath())
		return nil
	})
	g.SetKeybinding("input", gocui.NewKeyName(gocui.KeyEsc), func(*gocui.Gui, *gocui.View) error { s.browsing = false; s.message = ""; return nil })
	g.SetKeybinding("input", gocui.NewKeyName(gocui.KeyEnter), s.confirm)
	g.SetKeybinding("input", gocui.NewKeyName(gocui.KeyTab), func(_ *gocui.Gui, v *gocui.View) error {
		var text string
		var ok bool
		if s.selected >= 0 {
			text, ok = s.suggestions[s.selected].Value, true
		} else {
			text, ok = completeRepoPathText(v.TextArea.GetContent(), s.cwd, userHomeDir())
		}
		if ok {
			v.TextArea.Clear()
			v.TextArea.TypeString(text)
			v.RenderTextArea()
			s.refresh(text)
		}
		return nil
	})
	for _, entry := range []struct {
		key   gocui.Key
		delta int
	}{{gocui.NewKeyName(gocui.KeyArrowDown), 1}, {gocui.NewKeyName(gocui.KeyArrowUp), -1}} {
		g.SetKeybinding("input", entry.key, func(_ *gocui.Gui, _ *gocui.View) error {
			if len(s.suggestions) > 0 {
				if s.selected == -1 && entry.delta < 0 {
					s.selected = 0
				}
				s.message = ""
				s.selected = (s.selected + entry.delta + len(s.suggestions)) % len(s.suggestions)
			}
			return nil
		})
	}
}

func (s *emptyStart) layout(g *gocui.Gui) error {
	w, h := g.Size()
	if w < 4 || h < 4 {
		return nil
	}
	x0 := max(0, (w-70)/2)
	x1 := min(w-1, x0+69)
	height := 10
	if s.browsing {
		height = min(h, repoPathSuggestionLimit+7)
	}
	y0 := max(0, (h-height)/2)
	y1 := min(h-1, y0+height-1)
	v, _ := g.SetView("landing", x0, y0, x1, y1, 0)
	v.Title = "lazygitk"
	v.FrameColor = gocui.ColorGreen
	keyStyle := style.FgCyan.SetBold()
	v.Clear()
	g.Cursor = s.browsing
	if !s.browsing {
		fmt.Fprint(v, "\n  "+style.AttrBold.Sprint("No repository open")+"\n\n")
		fmt.Fprintln(v, "  "+keyStyle.Sprint("s n")+"  Open repository")
		if s.allowInit {
			fmt.Fprintln(v, "  "+keyStyle.Sprint("i")+"    Initialize here…")
		}
		fmt.Fprintln(v, "  "+keyStyle.Sprint("q")+"    Quit")
		if s.prefix {
			fmt.Fprintln(v, "  Press n to open or Esc to cancel")
		}
		_, _ = g.SetCurrentView("landing")
		_ = g.DeleteView("input")
		return nil
	}
	v.Title = "Open repository"
	fmt.Fprintln(v, "\n\n\n  "+keyStyle.Sprint("Enter")+" Open   "+keyStyle.Sprint("Tab")+" Complete   "+keyStyle.Sprint("↑/↓")+" Select   "+keyStyle.Sprint("Esc")+" Back")
	if s.message != "" {
		fmt.Fprintln(v, "  "+style.FgRed.Sprint(s.message))
	}
	start := 0
	visible := max(1, y1-y0-7)
	if s.selected >= visible {
		start = s.selected - visible + 1
	}
	for i, item := range s.suggestions {
		if i < start || i >= start+visible {
			continue
		}
		marker := "  "
		if i == s.selected {
			marker = keyStyle.Sprint("> ")
		}
		fmt.Fprintln(v, marker+strings.Map(func(r rune) rune {
			if r < 32 || r == 127 {
				return '?'
			}
			return r
		}, item.Label))
	}
	if y0+3 >= y1 || x0+3 >= x1 {
		return nil
	}
	input, err := g.SetView("input", x0+1, y0+1, x1-1, y0+3, 0)
	if err != nil && !errors.Is(err, gocui.ErrUnknownView) {
		return err
	}
	if errors.Is(err, gocui.ErrUnknownView) {
		input.Editable = true
		input.Title = "Repository path"
		input.FrameColor = gocui.ColorCyan
		input.TextArea.TypeString(s.defaultPath())
		input.RenderTextArea()
		input.Editor = gocui.EditorFunc(func(v *gocui.View, key gocui.Key) bool {
			previous := v.TextArea.GetContent()
			changed := gocui.DefaultEditor.Edit(v, key)
			if changed && previous != v.TextArea.GetContent() {
				s.refresh(v.TextArea.GetContent())
			}
			return changed
		})
	}
	_, _ = g.SetCurrentView("input")
	return nil
}
