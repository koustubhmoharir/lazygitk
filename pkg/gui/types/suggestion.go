package types

type Suggestion struct {
	// value is the thing that we're matching on and the thing that will be submitted if you select the suggestion
	Value string
	// label is what is actually displayed so it can e.g. contain color
	Label string
	// Fork: if set, gives the label its colours when it is drawn. Only the visible suggestions
	// are, so a long list costs nothing here.
	StyleLabel func(label string) string
}

// Conforming to the HasID interface, which is needed for list contexts
func (self *Suggestion) ID() string {
	return self.Value
}
