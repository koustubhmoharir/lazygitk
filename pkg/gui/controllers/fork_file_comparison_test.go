package controllers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShortPathNames(t *testing.T) {
	check := func(a, b, wantA, wantB string) {
		gotA, gotB := shortPathNames(a, b)
		assert.Equal(t, []string{wantA, wantB}, []string{gotA, gotB})
	}
	check("/x/a.txt", "/x/b.txt", "a.txt", "b.txt")
	check("/x/old/a.txt", "/x/new/a.txt", "old/a.txt", "new/a.txt")
	check("/a.txt", "/x/a.txt", "/a.txt", "x/a.txt")
}
