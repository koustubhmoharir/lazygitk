package context

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestHashBlockColumns(t *testing.T) {
	// The rows have the columns that matter of the commit lists': icon, hash, bisect status
	// and name in Commits and Sub-commits, hash and name in Reflog.
	for _, tc := range []struct {
		name       string
		row        []string
		hashColumn int
		want       gocui.ColumnRange
	}{
		{"commits", []string{"", "abcdef12", "", "subject"}, 1, gocui.ColumnRange{Start: 0, End: 8}},
		{"commits with icons", []string{"I", "abcdef12", "", "subject"}, 1, gocui.ColumnRange{Start: 2, End: 10}},
		{"reflog", []string{"abcdef12", "subject"}, 0, gocui.ColumnRange{Start: 0, End: 8}},
		{"hash length 0", []string{"", "*", "", "subject"}, 1, gocui.ColumnRange{Start: 0, End: 1}},
		{"hash length 0 with icons", []string{"I", "", "", "subject"}, 1, gocui.ColumnRange{Start: 0, End: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, positions := utils.RenderDisplayStrings([][]string{tc.row}, nil)
			assert.Equal(t, tc.want, hashBlockColumns(positions, tc.hashColumn))
		})
	}

	t.Run("nothing rendered", func(t *testing.T) {
		assert.Equal(t, gocui.ColumnRange{}, hashBlockColumns(nil, 0))
		assert.Equal(t, gocui.ColumnRange{}, hashBlockColumns(nil, 1))
	})
}
