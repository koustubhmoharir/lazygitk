package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIgnoreRuleFor(t *testing.T) {
	root := initHistoricalRepo(t)
	stopTrackingWrite(t, root, ".gitignore", "# output\nbuild/\n*.log\n!keep.log\n")
	stopTrackingWrite(t, root, "build/a b*.o", "x")
	workingTree := stopTrackingTestCommands(t, root)

	for _, test := range []struct {
		path    string
		rule    IgnoreRule
		ignored bool
	}{
		{"build/a b*.o", IgnoreRule{Source: ".gitignore", Line: 2, Pattern: "build/"}, true},
		{":(top)x.log", IgnoreRule{Source: ".gitignore", Line: 3, Pattern: "*.log"}, true},
		{"x.log", IgnoreRule{Source: ".gitignore", Line: 3, Pattern: "*.log"}, true},
		{"keep.log", IgnoreRule{Source: ".gitignore", Line: 4, Pattern: "!keep.log"}, false},
		{"other.txt", IgnoreRule{}, false},
	} {
		rule, ignored, err := workingTree.IgnoreRuleFor(test.path)
		assert.NoError(t, err, test.path)
		assert.Equal(t, test.ignored, ignored, test.path)
		assert.Equal(t, test.rule, rule, test.path)
	}
}
