package presentation

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestCommitLabel(t *testing.T) {
	const hash = "0123456789abcdef0123456789abcdef01234567"
	hashLabel := promptmark.Hash("01234567")

	tests := []struct {
		name    string
		subject string
		want    string
	}{
		{"plain subject", "Fix the parser", hashLabel + ` "Fix the parser"`},
		{"empty subject", "", hashLabel},
		{"control characters are replaced", "Fix\x1b[31m the\nparser", hashLabel + ` "Fix�[31m the�parser"`},
		{
			"long subject is shortened",
			strings.Repeat("x", 80),
			hashLabel + ` "` + strings.Repeat("x", 49) + `…"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, CommitLabel(hash, tt.subject))
		})
	}
}
