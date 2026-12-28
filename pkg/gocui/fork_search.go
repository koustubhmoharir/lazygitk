package gocui

// Fork: a list whose lines can stand for several items, as the simplified commit graph's
// do, is searched by item: each model result is one match, so that the "n of m" count and
// the current match stay the same when lines are expanded or collapsed. What is
// highlighted is kept apart from the matches. See View.SearchCountsModelResults.

// updateCountedSearchPositions works out one position for each model result. The caller
// holds writeMutex.
func (v *View) updateCountedSearchPositions(searchPositionsForLine func([]cell, int) []SearchPosition) {
	v.searcher.highlights = nil
	highlightedLine := -1
	for _, result := range v.searcher.modelSearchResults {
		if result.Y >= len(v.buf.lines) {
			break
		}

		var found []SearchPosition
		if line := v.buf.lines[result.Y].cells; line == nil {
			// The line is not rendered, so there is nothing to highlight yet
			result.XStart, result.XEnd = -1, -1
		} else if result.Hidden {
			// Whatever the line shows, it is not this item's
			found = []SearchPosition{result}
		} else if found = searchPositionsForLine(line, result.Y); len(found) > 0 {
			result.XStart, result.XEnd = found[0].XStart, found[0].XEnd
		} else {
			// The line abbreviates what matched
			found = []SearchPosition{result}
		}
		v.searcher.searchPositions = append(v.searcher.searchPositions, result)

		// The results are in list order, so those of one line are adjacent
		if result.Y != highlightedLine {
			v.searcher.highlights = append(v.searcher.highlights, found...)
			highlightedLine = result.Y
		}
	}
}

// isCountedSearchMatch is isPatternMatchedRune for counted results: the whole line of the
// current match is highlighted as current.
func (v *View) isCountedSearchMatch(x, y int) (bool, bool) {
	if len(v.searcher.searchPositions) == 0 {
		return false, false
	}
	adjustedY := y + v.oy
	adjustedX := v.contentX(x)
	for _, pos := range v.searcher.highlights {
		if adjustedY == pos.Y && adjustedX >= pos.XStart && adjustedX < pos.XEnd {
			return true, pos.Y == v.searcher.searchPositions[v.searcher.currentSearchIndex].Y
		}
	}
	return false, false
}

// cursorBeforeMatch reports whether the cursor's item comes before the match.
func (v *View) cursorBeforeMatch(match SearchPosition) bool {
	cursor := v.oy + v.cy
	return cursor < match.Y || (cursor == match.Y && match.Hidden)
}

// UpdateSearchResultPositions takes the model results of the running search again, for
// lines that have moved. The matches are the same, so the current one stays current.
func (v *View) UpdateSearchResultPositions(modelSearchResults []SearchPosition) {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	v.searcher.modelSearchResults = modelSearchResults
	v.updateSearchPositions()
}
