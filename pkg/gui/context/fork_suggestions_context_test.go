package context

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

type suggestionsGuiFake struct {
	types.IGuiCommon
	view *gocui.View
}

func (f *suggestionsGuiFake) Views() types.Views { return types.Views{Suggestions: f.view} }

func (f *suggestionsGuiFake) OnWorker(func(gocui.Task) error) {}

func TestSuggestionsRenderOnlyVisibleLines(t *testing.T) {
	view := gocui.NewView("suggestions", 0, 0, 80, 11, gocui.OutputTrue)
	suggestions := NewSuggestionsContext(&ContextCommon{IGuiCommon: &suggestionsGuiFake{view: view}})
	styled := 0
	style := func(label string) string {
		styled++
		return "<" + label + ">"
	}
	const count = 50_000
	for i := range count {
		path := fmt.Sprintf("dir/file%d.go", i)
		suggestions.State.Suggestions = append(suggestions.State.Suggestions,
			&types.Suggestion{Value: path, Label: path, StyleLabel: style})
	}

	suggestions.HandleRender()
	assert.Equal(t, view.InnerHeight(), styled)
	assert.Equal(t, count, view.LinesHeight())
	assert.Equal(t, "<dir/file0.go>", view.BufferLines()[0])

	// The end of the list, as after scrolling there.
	view.SetOriginY(count - view.InnerHeight())
	suggestions.HandleRender()
	assert.Equal(t, 2*view.InnerHeight(), styled)
	assert.Equal(t, "<dir/file49999.go>", view.BufferLines()[count-1])

	// Nothing matches.
	suggestions.State.Suggestions = nil
	view.SetOriginY(0)
	suggestions.HandleRender()
	assert.Equal(t, 0, suggestions.TotalContentHeight())
}
