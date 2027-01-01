package context

// Fork: with a text filter, a commit's page or a file's diff is shown at the first occurrence of the
// text (see gui/fork_commit_view_occurrences.go). The occurrence can be far down, and the content is
// often rendered again while it is being read, as when a history search ends. So the pane keeps what
// it is still to be shown at its first occurrence, and a render that replaces another takes it over.

// PlanLanding is called for each render of the pane. identity is what the render shows, and shown
// says that the pane shows it already. With wanted, a newly shown content is planned to be shown at
// its first occurrence, and one that is shown already keeps its plan, if it still has one.
func (self *MainContext) PlanLanding(identity string, wanted bool, shown bool) {
	switch {
	case !wanted:
		self.landing = ""
	case !shown:
		self.landing = identity
	case self.landing != identity || self.moved():
		self.landing = ""
	}
}

// Landing reports whether the pane is still to be shown at the first occurrence of identity: it is
// planned, and the user has neither scrolled the pane nor focused it.
func (self *MainContext) Landing(identity string) bool {
	return self.landing == identity && !self.moved()
}

// EndLanding says that the pane was shown at its first occurrence, or is not to be any more.
func (self *MainContext) EndLanding() {
	self.landing = ""
}

func (self *MainContext) moved() bool {
	return self.GetView().OriginY() != 0 || self.GetView().Highlight
}
