package filediff

import (
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWholeRowsAreTheBuiltRows(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	for range 300 {
		oldLines := randomLines(random, random.IntN(30))
		newLines := randomLines(random, random.IntN(30))
		blocks := LineMatcher{}.Match(oldLines, newLines)
		for _, sideBySide := range []bool{false, true} {
			want := BuildRows(blocks, len(oldLines), len(newLines), RowOptions{SideBySide: sideBySide, Context: WholeFile})
			rows := NewWholeRows(blocks, len(oldLines), sideBySide)
			assert.Equal(t, len(want), rows.Count())
			for r, row := range want {
				assert.Equal(t, row, rows.Row(r))
				if row.Old >= 0 {
					assert.Equal(t, r, rows.RowOf(SideOld, row.Old))
				}
				if row.New >= 0 {
					assert.Equal(t, r, rows.RowOf(SideNew, row.New))
				}
			}
		}
	}
}
