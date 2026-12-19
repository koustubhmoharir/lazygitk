package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFixedColumnsDraw(t *testing.T) {
	WithSimulationScreen(t, 14, 5)
	v := NewView("fixed", 0, 0, 9, 4, OutputNormal)
	v.FixedColumns = 2
	v.writeString("ABcd界efgh")
	v.SetOriginX(3)
	v.draw(true)
	for x, want := range []string{"A", "B", " ", "e", "f", "g", "h", " "} {
		got, _, _ := Screen.Get(x+1, 1)
		assert.Equal(t, want, got, "column %d", x)
	}
	assert.Equal(t, 1, v.contentX(1))
	assert.Equal(t, 5, v.contentX(2))
}

func TestFixedColumnsClipsWidePinnedBoundary(t *testing.T) {
	WithSimulationScreen(t, 14, 5)
	v := NewView("fixed", 0, 0, 9, 4, OutputNormal)
	v.FixedColumns = 2
	v.writeString("A界bcdef")
	v.SetOriginX(1)
	v.draw(true)
	for x, want := range []string{"A", " ", "b", "c", "d", "e", "f", " "} {
		got, _, _ := Screen.Get(x+1, 1)
		assert.Equal(t, want, got, "column %d", x)
	}
}
