package gui

// Fork: the side-by-side layout of the built-in view puts the old side of a file in the left column
// and the new side in the right one, with a one-column bar between them. The rules for choosing the
// layout are in types (fork_file_diff_layout.go), since the keys need them too. The drawing is in
// fork_file_diff_side_by_side.go.

// numbersFit reports whether a column of colWidth columns can show line numbers of numWidth digits
// with at least one column of text after them. When they don't fit, the numbers are left out
// rather than cut, since a number cut in half says nothing.
func numbersFit(colWidth int, numWidth int) bool {
	return colWidth-numWidth-1 >= 1
}
