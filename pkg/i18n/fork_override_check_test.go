package i18n

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestForkOverridesKeepUpstreamVerbs fails when a fork string overrides an upstream
// one with different %-verbs, which would break the other languages.
func TestForkOverridesKeepUpstreamVerbs(t *testing.T) {
	EnglishTranslationSet()
	assert.Empty(t, forkOverrideVerbMismatches, "fork overrides with other %%-verbs than upstream")
}

func TestOverrideVerbMismatchesFindsChangedVerbs(t *testing.T) {
	type nested struct{ Inner string }
	type set struct {
		Same, Changed, Added string
		Nested               nested
		Escaped, Percent     string
	}
	before := set{Same: "%s is set", Changed: "%s is set", Nested: nested{Inner: "%d items"}, Escaped: "100%% done", Percent: "a %s"}
	after := set{
		Same:    "%s is set",
		Changed: "%s is set, by %s",
		Added:   "%s",
		Nested:  nested{Inner: "%d items, %d shown"},
		Escaped: "100%% done, %s",
		Percent: "a %5.2f",
	}
	assert.Equal(t, []string{".Changed", ".Nested.Inner", ".Escaped", ".Percent"}, overrideVerbMismatches(&before, &after),
		"a changed string with other verbs is named, and so is one that gains a verb after an escaped %%; the same, added and new fields are not")
}
