package filediff

import "slices"

// Side says which of the two versions of a file a Take changes.
type Side int

const (
	// SideOld is the old version of the file.
	SideOld Side = iota
	// SideNew is the new version of the file.
	SideNew
)

// Take returns the edit that gives the target side the other side's content for the selected
// lines, and changes nothing else. The selections are sets of line indices, as the rows of the
// diff show them: selectedOld for old lines, selectedNew for new lines. blocks are the blocks
// between oldDoc and newDoc, from a Matcher.
//
// In each block with a selected line, the target keeps its own lines that are not selected,
// and takes the other side's lines that are. The old side's lines come first, then the new
// side's, so the other side's old lines go before the target's own new lines, and the target's
// own old lines go before the other side's new lines. Selected lines outside all blocks change
// nothing, and an empty edit means nothing was selected that differs.
func Take(oldDoc, newDoc Document, blocks []Block, target Side, selectedOld, selectedNew map[int]bool) Edit {
	return takeRows(oldDoc, newDoc, blocks, target, selectedOld, selectedNew, false)
}

// In a split view a selected row replaces its counterpart in place. Inline
// selections retain patch order, with removed lines before added lines.
func takeRows(oldDoc, newDoc Document, blocks []Block, target Side, selectedOld, selectedNew map[int]bool, paired bool) Edit {
	targetDoc, otherDoc := newDoc, oldDoc
	if target == SideOld {
		targetDoc, otherDoc = oldDoc, newDoc
	}

	var replacements []Replacement
	// offset is how far the earlier replacements moved the lines after them.
	offset := 0
	for _, blk := range blocks {
		if !hasSelection(blk, selectedOld, selectedNew) {
			continue
		}
		start, end := targetRange(blk, target)
		var added []Line
		if paired {
			for k := range max(blk.OldEnd-blk.OldStart, blk.NewEnd-blk.NewStart) {
				i, j := blk.OldStart+k, blk.NewStart+k
				if i < blk.OldEnd && keeps(target, SideOld, selectedOld[i]) {
					added = append(added, oldDoc.Lines[i])
				}
				if j < blk.NewEnd && keeps(target, SideNew, selectedNew[j]) {
					added = append(added, newDoc.Lines[j])
				}
			}
		} else {
			added = takenLines(oldDoc.Lines, newDoc.Lines, blk, target, selectedOld, selectedNew)
		}
		repl := Replacement{
			Start:   start + offset,
			Removed: slices.Clone(targetDoc.Lines[start:end]),
			Added:   added,
		}
		if start == len(targetDoc.Lines) && start > 0 && targetDoc.Lines[start-1].Ending == "" {
			// The lines go after a last line that has no ending, which would then be in the
			// middle. That line is replaced too, so that it can be given one.
			last := targetDoc.Lines[start-1]
			repl = Replacement{
				Start:   start - 1 + offset,
				Removed: []Line{last},
				Added:   append([]Line{last}, added...),
			}
		}
		replacements = append(replacements, repl)
		offset += len(repl.Added) - len(repl.Removed)
	}
	if len(replacements) == 0 {
		return Edit{}
	}

	// The endings are fixed on the whole result, since a line's ending depends on the line
	// before it, which may come from another replacement. The fixed lines are then copied back.
	result := applyReplacements(targetDoc.Lines, replacements)
	fixEndings(result)
	for i, repl := range replacements {
		repl.Added = slices.Clone(result[repl.Start : repl.Start+len(repl.Added)])
		replacements[i] = repl
	}

	// The target exists afterwards if it has lines. With no lines left it exists only when the
	// other side does, so that taking everything from a file that is gone removes the file.
	exists := len(result) > 0 || (targetDoc.Exists && otherDoc.Exists)
	return Edit{Replacements: replacements, ExistsBefore: targetDoc.Exists, ExistsAfter: exists}
}

// hasSelection reports whether a selected line lies in the block, on either side.
func hasSelection(blk Block, selectedOld, selectedNew map[int]bool) bool {
	for i := blk.OldStart; i < blk.OldEnd; i++ {
		if selectedOld[i] {
			return true
		}
	}
	for j := blk.NewStart; j < blk.NewEnd; j++ {
		if selectedNew[j] {
			return true
		}
	}
	return false
}

// targetRange returns the range of the target's lines that the block covers.
func targetRange(blk Block, target Side) (start, end int) {
	if target == SideOld {
		return blk.oldRange()
	}
	return blk.newRange()
}

// takenLines returns the lines that the block has in the target after the take, the old side's
// first and then the new side's.
func takenLines(oldLines, newLines []Line, blk Block, target Side, selectedOld, selectedNew map[int]bool) []Line {
	var lines []Line
	for i := blk.OldStart; i < blk.OldEnd; i++ {
		if keeps(target, SideOld, selectedOld[i]) {
			lines = append(lines, oldLines[i])
		}
	}
	for j := blk.NewStart; j < blk.NewEnd; j++ {
		if keeps(target, SideNew, selectedNew[j]) {
			lines = append(lines, newLines[j])
		}
	}
	return lines
}

// keeps reports whether a line of the given side is in the target after the take. The target
// keeps its own lines that are not selected, and takes the other side's lines that are.
func keeps(target, side Side, selected bool) bool {
	return (side == target) != selected
}

// applyReplacements returns the lines with the replacements made in order.
func applyReplacements(lines []Line, replacements []Replacement) []Line {
	grown, inOrder := 0, true
	end := 0
	for _, r := range replacements {
		grown += len(r.Added) - len(r.Removed)
		inOrder = inOrder && r.Start >= end
		end = r.Start + len(r.Added)
	}
	if !inOrder {
		result := slices.Clone(lines)
		for _, r := range replacements {
			result = slices.Replace(result, r.Start, r.Start+len(r.Removed), r.Added...)
		}
		return result
	}
	// Replacements that follow each other are made in one pass, since each one alone moves the rest
	// of the file.
	result := make([]Line, 0, len(lines)+grown)
	pos := 0
	for _, r := range replacements {
		kept := r.Start - len(result)
		result = append(result, lines[pos:pos+kept]...)
		result = append(result, r.Added...)
		pos += kept + len(r.Removed)
	}
	return append(result, lines[pos:]...)
}
