package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJoinAlternatives(t *testing.T) {
	for _, tc := range []struct {
		items []string
		want  string
	}{
		{nil, ""},
		{[]string{"main"}, "main"},
		{[]string{"main", "dev"}, "main or dev"},
		{[]string{"main", "dev", "topic"}, "main, dev or topic"},
		{[]string{"a", "b", "c", "d"}, "a, b, c or d"},
	} {
		assert.Equal(t, tc.want, joinAlternatives(tc.items), "items %q", tc.items)
	}
}
