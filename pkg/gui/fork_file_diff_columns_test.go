package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNumbersFitOnlyWhenOneColumnOfTextRemains(t *testing.T) {
	assert.True(t, numbersFit(3, 1), "a digit, its space, and one column of text")
	assert.False(t, numbersFit(2, 1))
	assert.True(t, numbersFit(5, 3))
	assert.False(t, numbersFit(4, 3))
}
