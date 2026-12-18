package filediff

import (
	"fmt"
	"strings"
	"testing"
)

// BenchmarkTypeAndDeleteInLargeFile types a character and deletes it again, in the middle of a file of
// 30,000 lines that is about 1 MiB. Each iteration is two keystrokes, so one keystroke takes half the
// time per operation.
func BenchmarkTypeAndDeleteInLargeFile(b *testing.B) {
	var content strings.Builder
	for i := range 30000 {
		fmt.Fprintf(&content, "%05d %s\n", i, strings.Repeat("x", 28))
	}
	e := NewTextEditor(NewBuffer(NewDocument(content.String())), 4)
	e.MoveTo(Position{Line: 15000, Offset: 10}, false)

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		e.Type("x")
		e.Backspace()
	}
}
