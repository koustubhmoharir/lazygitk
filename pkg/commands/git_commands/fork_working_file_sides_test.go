package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWorkingFileComparisonCycles(t *testing.T) {
	assert.Equal(t, ComparisonCommittedStaged, ComparisonCommittedWorking.Next())
	assert.Equal(t, ComparisonStagedWorking, ComparisonCommittedStaged.Next())
	assert.Equal(t, ComparisonCommittedWorking, ComparisonStagedWorking.Next(), "the last comparison wraps round to the first")

	assert.Equal(t, ComparisonStagedWorking, ComparisonCommittedWorking.Previous(), "the first comparison wraps round to the last")
	assert.Equal(t, ComparisonCommittedWorking, ComparisonCommittedStaged.Previous())
	assert.Equal(t, ComparisonCommittedStaged, ComparisonStagedWorking.Previous())
}

func TestIndexEntriesFromStageListing(t *testing.T) {
	output := "100644 1111 0\tnotes.txt\x00" +
		"100755 2222 0\tbin/run\x00" +
		"120000 3333 0\tlink\x00" +
		"160000 4444 0\tsub\x00"

	entries, err := indexEntriesFromStageListing(output)

	assert.NoError(t, err)
	assert.Equal(t, []TreeEntry{
		{Path: "notes.txt", Mode: "100644", Type: "blob", Object: "1111", Size: -1},
		{Path: "bin/run", Mode: "100755", Type: "blob", Object: "2222", Size: -1},
		{Path: "link", Mode: "120000", Type: "blob", Object: "3333", Size: -1},
		{Path: "sub", Mode: "160000", Type: "commit", Object: "4444", Size: -1},
	}, entries)
}

func TestIndexEntriesFromStageListingOfAConflictedPathIsAnError(t *testing.T) {
	_, err := indexEntriesFromStageListing("100644 5555 1\tconflicted.txt\x00100644 6666 2\tconflicted.txt\x00")

	assert.ErrorContains(t, err, "conflicted.txt has merge conflicts")
}

func TestIndexEntriesFromStageListingOfAMalformedRecordIsAnError(t *testing.T) {
	_, err := indexEntriesFromStageListing("100644 1111\tnotes.txt\x00")

	assert.Error(t, err)
}
