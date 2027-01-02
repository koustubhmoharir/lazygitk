package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithoutURLPassword(t *testing.T) {
	scenarios := map[string]string{
		"https://user:secret@github.com/owner/repo.git": "https://user@github.com/owner/repo.git",
		"https://user:secret@github.com":                "https://user@github.com",
		"https://user@github.com/repo":                  "https://user@github.com/repo",
		"https://github.com/repo":                       "https://github.com/repo",
		"/home/me/.ssh/id_ed25519":                      "/home/me/.ssh/id_ed25519",
		"git push origin main":                          "git push origin main",
		"https://user:pa:ss@example.com":                "https://user@example.com",
	}

	for raw, expected := range scenarios {
		assert.Equal(t, expected, WithoutURLPassword(raw), raw)
	}
}
