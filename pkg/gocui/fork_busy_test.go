package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestBusyIgnoresTheCallbacksOfOneRound: callbacks that are handled in the same round as another
// event don't count themselves or that event as busy, but still count an operation that runs.
func TestBusyIgnoresTheCallbacksOfOneRound(t *testing.T) {
	g := newTestGui(t)
	var operation Task
	var busy []bool
	record := func(*Gui) error {
		busy = append(busy, g.Busy())
		return nil
	}
	// Each queues the next one only when it has recorded, since a queued callback counts as busy.
	g.Update(func(*Gui) error {
		_ = record(g)
		g.Update(func(*Gui) error {
			_ = record(g)
			operation = g.NewTask()
			g.Update(record)
			return nil
		})
		return nil
	})

	assert.NoError(t, g.processEvent())
	assert.Equal(t, []bool{false, false, true}, busy)

	operation.Done()
	assert.False(t, g.Busy())
}
