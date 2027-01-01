package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestMessageGrepPattern(t *testing.T) {
	tests := []struct {
		message  string
		expected string
	}{
		{"", ""},
		{"retry", "[rR][eE][tT][rR][yY]"},
		{"CAFÉ", `[cC][aA][fF]\(é\|É\)`},
		{"café", `[cC][aA][fF]\(é\|É\)`},
		{"42 ok", "42 [oO][kK]"},
		{".", "[.]"},
		{"*", "[*]"},
		{"[", "[[]"},
		{"]", "[]]"},
		{"$", "[$]"},
		{"^", `\^`},
		{`\`, `\\`},
		{"(a)+?{}|", "([aA])+?{}|"},
		{"-x", "-[xX]"},
		{"a.b[c]$*^\\", `[aA][.][bB][[][cC][]][$][*]\^\\`},
	}
	for _, test := range tests {
		assert.Equal(t, test.expected, messageGrepPattern(test.message), "message %q", test.message)
	}
}

// historySearchSubjects loads the commits of opts, and returns their subjects.
func historySearchSubjects(t *testing.T, root string, opts GetCommitsOptions) []string {
	t.Helper()
	loader, mainBranches := statusTestLoader(t, root)
	opts.MainBranches = mainBranches
	opts.HashPool = &utils.StringPool{}
	if opts.RefName == "" {
		opts.RefName = "HEAD"
	}
	commits, err := loader.GetCommits(opts)
	if !assert.NoError(t, err) {
		return nil
	}
	return namesOf(commits)
}

func namesOf(commits []*models.Commit) []string {
	names := []string{}
	for _, commit := range commits {
		names = append(names, commit.Name)
	}
	return names
}

// historySearchRepo commits one subject per author, with the file content of its
// subject, so that the text and message filters have something to find.
func historySearchRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	commit := func(file, contents, message, author string) {
		writeTestFile(t, root+"/"+file, []byte(contents), 0o644)
		gitTest(t, root, "add", "--", file)
		gitTest(t, root, "-c", "user.name="+author, "-c", "user.email=x@example.invalid", "commit", "-qm", message)
	}
	commit("a.txt", "one\n", "Retry with CAFÉ", "Ann")
	commit("a.txt", "two\n", "plain café ok", "Ben")
	commit("b.txt", "three\n", "literal a.c and a_c", "Ann")
	commit("b.txt", "four\n", "[x] star* $dollar ^caret \\back", "Ben")
	commit("c.txt", "five\n", "-dash (paren) plus+ {brace} a|b", "Cy")
	commit("c.txt", "six\n", "Ab", "Ann")
	commit("a.txt", "seven\n", "retry again", "Ben")
	return root
}

func TestMessageFilterIgnoresCaseAndMatchesLiterally(t *testing.T) {
	root := historySearchRepo(t)
	subjects := func(message string) []string {
		return historySearchSubjects(t, root, GetCommitsOptions{FilterMessage: message})
	}

	for _, locale := range []string{"C", "C.UTF-8"} {
		t.Run("LC_ALL="+locale, func(t *testing.T) {
			t.Setenv("LC_ALL", locale)
			assert.ElementsMatch(t, []string{"Retry with CAFÉ", "retry again"}, subjects("RETRY"))
			assert.ElementsMatch(t, []string{"Retry with CAFÉ", "plain café ok"}, subjects("café"))
			assert.ElementsMatch(t, []string{"Retry with CAFÉ", "plain café ok"}, subjects("CAFÉ"))
			assert.ElementsMatch(t, []string{"Retry with CAFÉ", "plain café ok"}, subjects("CAF"))
			assert.ElementsMatch(t, []string{"literal a.c and a_c"}, subjects("a.c"))
			assert.ElementsMatch(t, []string{"literal a.c and a_c"}, subjects("A.C"))
			assert.Empty(t, subjects("axc"), "a dot matches only a dot")
			assert.ElementsMatch(t, []string{"[x] star* $dollar ^caret \\back"}, subjects("[x] STAR*"))
			assert.ElementsMatch(t, []string{"[x] star* $dollar ^caret \\back"}, subjects("$DOLLAR"))
			assert.ElementsMatch(t, []string{"[x] star* $dollar ^caret \\back"}, subjects("^CARET"))
			assert.ElementsMatch(t, []string{"[x] star* $dollar ^caret \\back"}, subjects(`\BACK`))
			assert.ElementsMatch(t, []string{"-dash (paren) plus+ {brace} a|b"}, subjects("-DASH"))
			assert.ElementsMatch(t, []string{"-dash (paren) plus+ {brace} a|b"}, subjects("(PAREN)"))
			assert.ElementsMatch(t, []string{"-dash (paren) plus+ {brace} a|b"}, subjects("PLUS+"))
			assert.ElementsMatch(t, []string{"-dash (paren) plus+ {brace} a|b"}, subjects("{BRACE}"))
			assert.ElementsMatch(t, []string{"-dash (paren) plus+ {brace} a|b"}, subjects("A|B"))
			assert.ElementsMatch(t, []string{"Ab"}, subjects("ab"))
			assert.Empty(t, subjects("zzz"))
		})
	}
}

func TestMessageFilterWithGrepPatternTypeConfig(t *testing.T) {
	root := historySearchRepo(t)
	for _, patternType := range []string{"perl", "fixed", "extended"} {
		gitTest(t, root, "config", "grep.patternType", patternType)
		assert.ElementsMatch(t, []string{"Retry with CAFÉ", "retry again"},
			historySearchSubjects(t, root, GetCommitsOptions{FilterMessage: "RETRY"}), patternType)
		assert.ElementsMatch(t, []string{"literal a.c and a_c"},
			historySearchSubjects(t, root, GetCommitsOptions{FilterMessage: "a.c"}), patternType)
		assert.ElementsMatch(t, []string{"[x] star* $dollar ^caret \\back"},
			historySearchSubjects(t, root, GetCommitsOptions{FilterMessage: "[X] STAR*"}), patternType)
		assert.ElementsMatch(t, []string{"Retry with CAFÉ", "plain café ok"},
			historySearchSubjects(t, root, GetCommitsOptions{FilterMessage: "CAFÉ"}), patternType)
	}
	gitTest(t, root, "config", "--unset", "grep.patternType")
}

// textSearchRepo commits file contents with known cases and literal characters, and
// a file that a textconv filter would change, so that -S must read the raw contents.
func textSearchRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	commit := func(file, contents, message string) {
		writeTestFile(t, root+"/"+file, []byte(contents), 0o644)
		gitTest(t, root, "add", "--", file)
		gitTest(t, root, "commit", "-qm", message)
	}
	commit("x.txt", "Alpha\n", "add upper")
	commit("y.txt", "alpha\n", "add lower")
	commit("x.txt", "", "remove upper")
	commit("z.txt", "a.c\n", "add dot")
	commit("raw.bin", "abc\n", "add raw")
	gitTest(t, root, "config", "diff.up.textconv", "tr a-z A-Z <")
	writeTestFile(t, root+"/.gitattributes", []byte("*.bin diff=up\n"), 0o644)
	commit(".gitattributes", "*.bin diff=up\n", "use textconv")
	return root
}

func TestTextFilterIsCaseSensitiveAndLiteral(t *testing.T) {
	root := textSearchRepo(t)
	subjects := func(text string) []string {
		return historySearchSubjects(t, root, GetCommitsOptions{FilterText: text})
	}
	assert.ElementsMatch(t, []string{"add upper", "remove upper"}, subjects("Alpha"))
	assert.ElementsMatch(t, []string{"add lower"}, subjects("alpha"))
	assert.ElementsMatch(t, []string{"add dot"}, subjects("a.c"))
	assert.Empty(t, subjects("axc"), "a dot matches only a dot")
	assert.Empty(t, subjects("a.*"), "the text is literal")
	assert.Empty(t, subjects("ALPHA"), "the text is case-sensitive")
	assert.ElementsMatch(t, []string{"add raw"}, subjects("abc"), "the raw contents are searched, not the textconv output")
	assert.Empty(t, subjects("ABC"))
}
