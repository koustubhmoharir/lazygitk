package mergegit

import "fmt"

// Refusal is why the merge editor does not open a file, or does not save it. The
// text that the user reads is made from it by the gui package (fork_merge_messages.go),
// so this package holds no text.
type Refusal struct {
	Reason Reason
	// Path is the file, or for FolderNotInRepo the path of the file below the folder.
	Path string
	// Folder is the parent folder that is a symlink or not a folder (FolderNotInRepo).
	Folder string
	// Count is the number of parents or merge bases (TooManyParents, MergeBases).
	Count int
}

// Reason says what refuses the file.
type Reason int

const (
	// NoConflicts: the file has no unmerged entries in the index.
	NoConflicts Reason = iota + 1
	// Binary: a version of the file is binary.
	Binary
	// Symlink: a version of the file is a symbolic link, and the one in a live conflict is
	// SymlinkInConflict, which the user can resolve by taking a side in Files.
	Symlink
	SymlinkInConflict
	// Submodule: a version of the file is a submodule, and SubmoduleInConflict likewise.
	Submodule
	SubmoduleInConflict
	// NotRegular: the working file is neither a regular file nor a symbolic link.
	NotRegular
	// FolderNotInRepo: a folder above the file is a symbolic link or not a folder.
	FolderNotInRepo
	// NotHash: no commit was named to compare the merge with, or it did not come as a hash.
	NotHash
	// NoSuchCommit: Path, which the user typed, names no commit.
	NoSuchCommit
	// NotMerge: the commit has fewer than two parents.
	NotMerge
	// TooManyParents: the merge has more than two parents.
	TooManyParents
	// NoCommonHistory: the two parents of the merge have no merge base.
	NoCommonHistory
	// MergeBases: the two parents have more than one merge base.
	MergeBases
	// ReadOnly: the final version is a commit, so it can't be saved.
	ReadOnly
	// WorkingChanged: the working file changed on disk since the editor opened it.
	WorkingChanged
	// IndexStaged: the index has a stage 0 entry for the file, so it is no longer conflicted.
	IndexStaged
	// IndexRemoved: the index has no entry for the file.
	IndexRemoved
	// IndexChanged: the index has other entries for the file than when the editor opened it.
	IndexChanged
)

// Reasons lists every reason, for the tests that check that each has its text.
func Reasons() []Reason {
	out := make([]Reason, 0, IndexChanged)
	for r := NoConflicts; r <= IndexChanged; r++ {
		out = append(out, r)
	}
	return out
}

func (e Refusal) Error() string {
	return fmt.Sprintf("merge refused (reason %d) for %q", e.Reason, e.Path)
}
