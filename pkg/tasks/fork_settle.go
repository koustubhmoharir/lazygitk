package tasks

import "time"

// SettleTime is how long the cursor of a list has to rest before the main view reads what it is on. It is about
// the time between key presses when a key is pressed several times in quick succession.
const SettleTime = 200 * time.Millisecond

// Fork: while the user moves through a list, the content that the main view is asked for is likely to be replaced
// at once. SettleNextTasks makes the tasks that are asked for while f runs wait before they read anything, so that
// the items the cursor only passes are never read. Tasks asked for in any other way start right away. Showing
// content that the view shows already doesn't wait either.
func (self *ViewBufferManager) SettleNextTasks(f func()) {
	self.settleTasks.Store(true)
	defer self.settleTasks.Store(false)
	f()
}

// WaitToSettle returns once the task may read its content. It returns early when the task is stopped.
func (self TaskOpts) WaitToSettle() {
	if !self.settle {
		return
	}
	timer := time.NewTimer(SettleTime)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-self.Stop:
	}
}
