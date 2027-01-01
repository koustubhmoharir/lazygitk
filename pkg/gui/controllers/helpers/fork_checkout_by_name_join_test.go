package helpers

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/common"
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
		assert.Equal(t, tc.want, JoinAlternatives(tc.items), "items %q", tc.items)
	}
}

// The message of an ambiguous name, as # and checkout by name give it, lists two or three refs.
func TestCheckoutByNameAmbiguousMessage(t *testing.T) {
	tr := common.NewDummyCommon().Tr
	assert.Equal(t, "abc can mean refs/heads/abc or refs/tags/abc. Enter the one you want.",
		fmt.Sprintf(tr.CheckoutByNameAmbiguous, "abc", JoinAlternatives([]string{"refs/heads/abc", "refs/tags/abc"})))
	assert.Equal(t, "abc can mean a, b or c. Enter the one you want.",
		fmt.Sprintf(tr.CheckoutByNameAmbiguous, "abc", JoinAlternatives([]string{"a", "b", "c"})))
}
