package oscommands

// ReturnWithoutPrompt marks the command to return to the app at once when it
// succeeds. A failure also returns at once when handledFailure is non-nil and
// reports true, which means the app presents that failure itself. Other
// failures keep the press-enter prompt so their output can be read.
func (self *CmdObj) ReturnWithoutPrompt(handledFailure func() bool) *CmdObj {
	self.subprocessReturn = &subprocessReturnPolicy{handledFailure: handledFailure}
	return self
}

// PromptsToReturn reports whether a finished subprocess waits for Enter.
// configured is the user's promptToReturnFromSubprocess setting. Unmarked
// commands use that setting, or prompt on any error. handledFailure is only
// consulted for a marked command that failed.
func (self *CmdObj) PromptsToReturn(configured bool, err error) bool {
	if self.subprocessReturn == nil {
		return configured || err != nil
	}
	if err == nil {
		return false
	}
	handled := self.subprocessReturn.handledFailure != nil && self.subprocessReturn.handledFailure()
	return !handled
}

// subprocessReturnPolicy is set by ReturnWithoutPrompt.
type subprocessReturnPolicy struct {
	handledFailure func() bool
}
