package context

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/stretchr/testify/assert"
)

func TestPlanLanding(t *testing.T) {
	view := gocui.NewView("main", 0, 0, 30, 5, gocui.OutputNormal)
	view.SetContent("1\n2\n3\n4\n5\n6\n7\n8\n9")
	pane := NewMainContext(view, "main", NORMAL_MAIN_CONTEXT_KEY, nil)

	pane.PlanLanding("a", true, false)
	assert.True(t, pane.Landing("a"))
	assert.False(t, pane.Landing("b"))

	pane.PlanLanding("a", true, true)
	assert.True(t, pane.Landing("a"), "a render that replaces the first one takes the plan over")

	pane.EndLanding()
	pane.PlanLanding("a", true, true)
	assert.False(t, pane.Landing("a"), "a refresh doesn't go back to the occurrence")

	pane.PlanLanding("b", true, false)
	view.SetOriginY(2)
	assert.False(t, pane.Landing("b"), "a scrolled view stays where it is")
	pane.PlanLanding("b", true, true)
	view.SetOriginY(0)
	assert.False(t, pane.Landing("b"), "also once it is back at the top")

	pane.PlanLanding("c", true, false)
	view.Highlight = true
	assert.False(t, pane.Landing("c"), "a focused view stays where it is")
	view.Highlight = false

	pane.PlanLanding("d", false, false)
	assert.False(t, pane.Landing("d"))
}
