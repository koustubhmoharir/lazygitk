package mergeview

import (
	"reflect"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

func TestAlign(t *testing.T) {
	tests := []struct {
		name string
		text [4]string
		want [][4]int
	}{
		{"insertions", [4]string{"a\nb\n", "x\ny\na\nb\n", "z\na\nb\n", "a\nb\nt\n"}, [][4]int{{-1, 0, 0, -1}, {-1, 1, -1, -1}, {0, 2, 1, 0}, {1, 3, 2, 1}, {-1, -1, -1, 2}}},
		{"replacement and deletion", [4]string{"a\nb\nc\n", "a\nx\ny\nc\n", "a\nc\n", "a\nb\nc\n"}, [][4]int{{0, 0, 0, 0}, {1, 1, -1, 1}, {-1, 2, -1, -1}, {2, 3, 1, 2}}},
		{"empty base", [4]string{"", "a\n", "", "b\nc\n"}, [][4]int{{-1, 0, -1, 0}, {-1, -1, -1, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var docs [4]filediff.Document
			for i, s := range tt.text {
				docs[i] = filediff.NewDocument(s)
			}
			rows := align(docs)
			got := make([][4]int, 0, len(rows))
			for _, row := range rows {
				got = append(got, row.Line)
				if row.Conflict != -1 {
					t.Fatal("unexpected conflict")
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
