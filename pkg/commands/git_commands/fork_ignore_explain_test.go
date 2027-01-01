package git_commands

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// explainRepo makes a repository whose .gitignore has a folder rule, a rule for *.log and a negated rule.
func explainRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	stopTrackingWrite(t, root, ".gitignore", "build/\n*.log\n!keep.log\n!build/keep.o\n")
	stopTrackingWrite(t, root, "plain.txt", "plain\n")
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-qm", "base")
	return root
}

func TestExplainIgnoreGivesTheRuleOfEachCase(t *testing.T) {
	root := explainRepo(t)
	stopTrackingWrite(t, root, "debug.log", "x")
	stopTrackingWrite(t, root, "keep.log", "x")
	stopTrackingWrite(t, root, "build/a.o", "x")
	stopTrackingWrite(t, root, "build/keep.o", "x")
	stopTrackingWrite(t, root, "a:b.log", "x")
	forceStage(t, root, "tracked.log", "x")
	forceStage(t, root, "build/tracked.o", "x")
	commands := stopTrackingTestCommands(t, root)

	for _, test := range []struct {
		name     string
		path     string
		tracked  bool
		expected IgnoreExplanation
	}{
		{"own rule", "debug.log", false, IgnoreExplanation{Kind: IgnoreByRule, Rule: IgnoreRule{Source: ".gitignore", Line: 2, Pattern: "*.log"}}},
		{"rule with a colon in the path", "a:b.log", false, IgnoreExplanation{Kind: IgnoreByRule, Rule: IgnoreRule{Source: ".gitignore", Line: 2, Pattern: "*.log"}}},
		{"folder above", "build/a.o", false, IgnoreExplanation{Kind: IgnoreByFolder, Rule: IgnoreRule{Source: ".gitignore", Line: 1, Pattern: "build/"}, Folder: "build"}},
		{"negated rule for the file, but the folder above ignores it", "build/keep.o", false, IgnoreExplanation{Kind: IgnoreByFolder, Rule: IgnoreRule{Source: ".gitignore", Line: 1, Pattern: "build/"}, Folder: "build"}},
		{"tracked, and a rule matches", "tracked.log", true, IgnoreExplanation{Kind: IgnoreTracked, Rule: IgnoreRule{Source: ".gitignore", Line: 2, Pattern: "*.log"}}},
		{"tracked, in a folder that a rule ignores", "build/tracked.o", true, IgnoreExplanation{Kind: IgnoreTracked, Rule: IgnoreRule{Source: ".gitignore", Line: 1, Pattern: "build/"}, Folder: "build"}},
		{"the last rule keeps it", "keep.log", false, IgnoreExplanation{Kind: IgnoreKept, Rule: IgnoreRule{Source: ".gitignore", Line: 3, Pattern: "!keep.log"}}},
		{"a folder that holds a tracked file", "build", false, IgnoreExplanation{Kind: IgnoreByRule, Rule: IgnoreRule{Source: ".gitignore", Line: 1, Pattern: "build/"}}},
		{"no rule", "plain.txt", false, IgnoreExplanation{Kind: IgnoreNone}},
	} {
		explanation, err := commands.ExplainIgnore(test.path, test.tracked)
		assert.NoError(t, err, test.name)
		assert.Equal(t, test.expected, explanation, test.name)
	}
}

func TestExplainIgnoreNamesTheExcludeFilesToo(t *testing.T) {
	root := explainRepo(t)
	stopTrackingWrite(t, root, "local.info", "x")
	writeTestFile(t, filepath.Join(root, ".git", "info", "exclude"), []byte("*.info\n"), 0o644)

	globalIgnore := filepath.Join(t.TempDir(), "global-ignore")
	writeTestFile(t, globalIgnore, []byte("*.ex\n"), 0o644)
	gitTest(t, root, "config", "core.excludesFile", globalIgnore)
	stopTrackingWrite(t, root, "x.ex", "x")

	commands := stopTrackingTestCommands(t, root)
	explanation, err := commands.ExplainIgnore("local.info", false)
	noErrorOrFail(t, err)
	assert.Equal(t, IgnoreExplanation{Kind: IgnoreByRule, Rule: IgnoreRule{Source: ".git/info/exclude", Line: 1, Pattern: "*.info"}}, explanation)

	explanation, err = commands.ExplainIgnore("x.ex", false)
	noErrorOrFail(t, err)
	assert.Equal(t, IgnoreExplanation{Kind: IgnoreByRule, Rule: IgnoreRule{Source: globalIgnore, Line: 1, Pattern: "*.ex"}}, explanation)
}

func TestExplainIgnoreOfAFileThatIsNotThere(t *testing.T) {
	root := explainRepo(t)
	explanation, err := stopTrackingTestCommands(t, root).ExplainIgnore("missing/deep/file.txt", false)
	noErrorOrFail(t, err)
	assert.Equal(t, IgnoreExplanation{Kind: IgnoreNone}, explanation)
}

func TestIgnoreRulesForKeepsTheLastRuleOfEachPath(t *testing.T) {
	root := explainRepo(t)
	stopTrackingWrite(t, root, "tracked.log", "x")
	gitTest(t, root, "add", "-f", "--", "tracked.log")
	commands := stopTrackingTestCommands(t, root)

	rules, err := commands.IgnoreRulesFor([]string{"tracked.log", "debug.log", "nothing.txt"})
	noErrorOrFail(t, err)
	logs := IgnoreRule{Source: ".gitignore", Line: 2, Pattern: "*.log"}
	assert.Equal(t, map[string]IgnoreRule{"tracked.log": logs, "debug.log": logs}, rules)
}

func TestStageIgnoredFilesAddsOnlyTheNamedLiteralPaths(t *testing.T) {
	root := explainRepo(t)
	stopTrackingWrite(t, root, "lit*.log", "star")
	stopTrackingWrite(t, root, "litX.log", "other")
	noErrorOrFail(t, stopTrackingTestCommands(t, root).StageIgnoredFiles([]string{"lit*.log"}))

	staged := gitTest(t, root, "diff", "--cached", "--name-only")
	assert.Equal(t, "lit*.log", staged)
}
