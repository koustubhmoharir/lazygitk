package controllers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShortLockReason(t *testing.T) {
	assert.Equal(t, "", shortLockReason(""))
	assert.Equal(t, "on a USB disk", shortLockReason("on a USB disk"))
	assert.Equal(t, "first second", shortLockReason("first\nsecond\n"))
	assert.Equal(t, "sur un disque USB é ü", shortLockReason("sur un disque USB é ü"))

	long := strings.Repeat("é", 60)
	short := shortLockReason(long)
	assert.Equal(t, strings.Repeat("é", lockReasonLimit-1)+"…", short)
	assert.Equal(t, lockReasonLimit, len([]rune(short)))
}
