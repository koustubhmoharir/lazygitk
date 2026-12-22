package gocui

// DispatchHintKey runs a footer shortcut on the UI thread. Use the same
// search, review and editor handling as a physical key, without queuing an
// event that could arrive in a different view.
func (g *Gui) DispatchHintKey(key Key) error {
	return g.onKey(&GocuiEvent{Type: eventKey, Key: key})
}
