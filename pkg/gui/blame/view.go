package blame

// ClampView returns the cursor and the origin of the blame view that a frame restores, put inside the
// text and the view. The text has lines lines and the view height rows (at least one). The cursor is on a
// line of the text, and the origin is where the view starts, so that the cursor's line is one the view shows.
func ClampView(cursor int, origin int, lines int, height int) (int, int) {
	height = max(height, 1)
	if lines <= 0 {
		return 0, 0
	}
	cursor = min(max(cursor, 0), lines-1)
	// The origin is inside the text, as far as the view can scroll it.
	origin = min(max(origin, 0), max(lines-height, 0))
	// The cursor's line is one the view shows.
	if cursor < origin {
		origin = cursor
	} else if cursor >= origin+height {
		origin = cursor - height + 1
	}
	return cursor, origin
}

// ClampLine returns the index of a line that the text of lines lines has, nearest to index.
func ClampLine(index int, lines int) int {
	return min(max(index, 0), max(lines-1, 0))
}

// Current reports whether a blame that was loaded is the one the view holds now. A blame that was
// superseded while it loaded is not drawn, and its lines are not the ones the view acts on.
func Current(loadedKey string, heldKey string) bool {
	return loadedKey == heldKey
}

// DrawnPosition returns the cursor and the scroll that a blame is drawn at. A reload keeps the position the
// view was at; a blame that is new is drawn at its frame's cursor, with the frame's scroll, or centred on the
// cursor when the frame has none. The position is kept within the lines of a view of the given height.
func DrawnPosition(reload bool, frameCursor int, frameOrigin int, previousCursor int, previousOrigin int, lines int, height int) (int, int) {
	cursor, origin := frameCursor, frameOrigin
	if reload {
		cursor, origin = previousCursor, previousOrigin
	}
	if origin < 0 {
		origin = cursor - height/2
	}
	return ClampView(cursor, origin, lines, height)
}
