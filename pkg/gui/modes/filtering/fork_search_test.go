package filtering

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilterKindsCombine(t *testing.T) {
	f := New("", "")
	assert.False(t, f.Active())

	f.SetMessage("retry")
	f.SetText("foo()")
	f.SetPath("src/a.go")
	f.SetAuthor("Ann")
	assert.True(t, f.Active())
	assert.Equal(t, "retry", f.GetMessage())
	assert.Equal(t, "foo()", f.GetText())
	assert.Equal(t, "src/a.go", f.GetPath())
	assert.Equal(t, "Ann", f.GetAuthor())
	assert.True(t, f.HasMessageOrTextFilter())
	assert.True(t, f.HasPathOrAuthorFilter())
}

func TestSettingOneKindReplacesOnlyThatKind(t *testing.T) {
	f := New("", "")
	f.SetMessage("retry")
	f.SetText("foo()")
	f.SetPath("src/a.go")
	f.SetAuthor("Ann")

	f.SetMessage("other")
	assert.Equal(t, "other", f.GetMessage())
	assert.Equal(t, "foo()", f.GetText())
	assert.Equal(t, "src/a.go", f.GetPath())
	assert.Equal(t, "Ann", f.GetAuthor())

	f.SetText("")
	assert.Equal(t, "", f.GetText())
	assert.Equal(t, "other", f.GetMessage())
	assert.True(t, f.Active())
}

func TestEmptyValueRemovesOnlyThatFilter(t *testing.T) {
	f := New("", "")
	f.SetAuthor("Ann")
	f.SetMessage("retry")
	f.SetAuthor("")
	assert.Equal(t, "", f.GetAuthor())
	assert.Equal(t, "retry", f.GetMessage())
	assert.True(t, f.Active())

	f.SetMessage("")
	assert.False(t, f.Active())
}

func TestCommitScopeIsReplacedByAnyOfTheFourAndReplacesThem(t *testing.T) {
	for _, set := range []func(*Filtering){
		func(f *Filtering) { f.SetPath("a") },
		func(f *Filtering) { f.SetAuthor("a") },
		func(f *Filtering) { f.SetMessage("a") },
		func(f *Filtering) { f.SetText("a") },
	} {
		f := New("", "")
		f.SetCommitScope(CommitScope{Hashes: []string{"abc"}})
		assert.True(t, f.HasCommitScope())
		set(&f)
		assert.False(t, f.HasCommitScope(), "setting a filter removes the scope")
		assert.True(t, f.Active())
	}

	f := New("", "")
	f.SetMessage("retry")
	f.SetText("foo")
	f.SetCommitScope(CommitScope{Ref: "refs/heads/main"})
	assert.Equal(t, "", f.GetMessage())
	assert.Equal(t, "", f.GetText())
	assert.True(t, f.HasCommitScope())
}

func TestResetClearsAllFilters(t *testing.T) {
	f := New("", "")
	f.SetMessage("retry")
	f.SetText("foo")
	f.SetPath("a")
	f.SetAuthor("Ann")
	f.Reset()
	assert.False(t, f.Active())
	assert.Equal(t, "", f.GetMessage())
	assert.Equal(t, "", f.GetText())
}

func TestPathOrAuthorFilterIgnoresMessageAndText(t *testing.T) {
	f := New("", "")
	f.SetMessage("retry")
	assert.False(t, f.HasPathOrAuthorFilter(), "the reflog and sub-commits use path and author only")
	f.SetText("foo")
	assert.False(t, f.HasPathOrAuthorFilter())
}
