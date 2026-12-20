package git_commands

import (
	"fmt"
	"strings"
	"unicode"
)

// ComparisonSummary returns a single-line, uncolored description of a commit.
func (self *DiffCommands) ComparisonSummary(hash string) (string, error) {
	if err := validateObjectID(hash); err != nil {
		return "", err
	}
	output, err := self.historicalComparisonOutput(NewGitCmd("show").Arg("-s", "--no-show-signature", "--no-notes", "--no-color", "--format=%an%x00%as%x00%s", hash, "--").ToArgv())
	if err != nil {
		return "", err
	}
	fields := strings.SplitN(strings.TrimSuffix(output, "\n"), "\x00", 3)
	if len(fields) != 3 {
		return "", fmt.Errorf("invalid commit summary")
	}
	clean := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, s)
	}
	return fmt.Sprintf("%.8s %s %s %s", hash, clean(fields[0]), clean(fields[1]), clean(fields[2])), nil
}
