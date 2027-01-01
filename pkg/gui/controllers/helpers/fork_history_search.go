package helpers

import (
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: a text filter without a path (w t) searches the whole history of what Commits
// shows. The search is a session (modes/filtering/fork_history_search.go) that runs on a
// worker and adds the commits it finds to Commits as it goes. Its rules:
//   - A refresh of Commits never runs the text search over the whole history again. The
//     tips of the log are resolved, and only the tips whose histories the session has not
//     covered are searched, from those tips down to the covered ones. The list itself is
//     the log with the message and author filters, without the limit, kept to the commits
//     the session found; so amended and dropped commits vanish, and the order is Git's.
//   - While a search runs, refreshes wait for its end, which refreshes once.
//   - A stopped or failed search keeps what it found; a refresh then only filters the log.
//   - Session state is changed on the UI thread only, and every callback checks that its
//     session is still the repository's current one and that the repository is the same.
//
// The integration points are RefreshHelper.refreshCommitsAndCommitFiles, which routes a
// text filter without a path here, and ModeHelper.changeFilteringWithLayout, which ends
// the session when a filter changes.

// historySearchFlushInterval is how often the commits found are added to the list.
const historySearchFlushInterval = 250 * time.Millisecond

type historySearchAction int

const (
	// historySearchWait: nothing to do. A search is running, and its end refreshes, or the
	// filter has changed since, which refreshes too.
	historySearchWait historySearchAction = iota
	// historySearchShow: the list shows what the session found.
	historySearchShow
	// historySearchCheck: the search is complete; the tips are resolved to see whether the
	// session needs to cover more.
	historySearchCheck
	// historySearchStart: a new session has been started, and searches from the start.
	historySearchStart
)

// historySearchKey is the combination of filters that a session belongs to.
func historySearchKey(captured capturedCommitState, refName string) filtering.HistorySearchKey {
	return filtering.HistorySearchKey{
		Message: captured.filterMessage,
		Text:    captured.filterText,
		Author:  captured.filterAuthor,
		All:     captured.showWholeGitGraph,
		Ref:     refName,
	}
}

// historySearchOptions are the git options of a history search for key.
func historySearchOptions(key filtering.HistorySearchKey, hashPool *utils.StringPool) git_commands.GetCommitsOptions {
	return git_commands.GetCommitsOptions{
		FilterMessage: key.Message,
		FilterText:    key.Text,
		FilterAuthor:  key.Author,
		HashPool:      hashPool,
	}
}

// historySearchKeyIsSet reports whether the filters that are set now are those of key. A refresh
// that began before the filter changed has the key of the old one. It is called on the UI thread.
func (self *RefreshHelper) historySearchKeyIsSet(key filtering.HistorySearchKey) bool {
	filter := self.c.Modes().Filtering
	return filter.GetPath() == "" && filter.GetText() == key.Text && filter.GetMessage() == key.Message &&
		filter.GetAuthor() == key.Author && self.c.Contexts().LocalCommits.GetShowWholeGitGraph() == key.All
}

// endUnneededHistorySearch ends the history search when the filters that are set now need none.
// It is called on the UI thread.
func (self *RefreshHelper) endUnneededHistorySearch() {
	filter := self.c.Modes().Filtering
	if filter.GetText() == "" || filter.GetPath() != "" {
		endHistorySearch(self.c)
	}
}

// endHistorySearch ends the history search of the repository, if it has one. A search that
// runs is stopped, without a toast: the session it belongs to is no longer the current one.
func endHistorySearch(c *HelperCommon) {
	session := c.Modes().HistorySearch
	if session == nil {
		return
	}
	c.Modes().HistorySearch = nil
	session.RequestStop()
	if session.Running() {
		stopHistorySearchCommand(c, session)
	}
}

// stopHistorySearch stops a running history search, as Escape does, and reports whether one was
// running. The search then ends, and its end says so.
func stopHistorySearch(c *HelperCommon) bool {
	session := c.Modes().HistorySearch
	if session == nil || !session.Running() {
		return false
	}
	session.RequestStop()
	stopHistorySearchCommand(c, session)
	return true
}

// stopHistorySearchCommand stops the git command of session's search, which is found by its
// arguments among the running commands.
func stopHistorySearchCommand(c *HelperCommon, session *filtering.HistorySearch) {
	args := git_commands.HistorySearchArgs(historySearchOptions(session.Key, nil))
	running := c.OS().RunningCommands()
	for _, command := range running.List() {
		if slices.Equal(command.Args, args) {
			running.Stop(command.Id)
		}
	}
}

// CommitsEmptyText is what the main view says about the commit that is not there, when Commits
// shows no commit. A message or text filter names no commit, and while its search runs, it says so.
func (self *ModeHelper) CommitsEmptyText() string {
	filtering := self.c.Modes().Filtering
	if !filtering.HasMessageOrTextFilter() {
		return self.c.Tr.NoCommitsThisBranch
	}
	if self.HistorySearchRunning() && len(self.c.Model().Commits) == 0 {
		return self.c.Tr.SearchingCommits
	}
	return self.c.Tr.NoCommitFound
}

// HistorySearchRunning reports whether a history search runs. Escape stops it first.
func (self *ModeHelper) HistorySearchRunning() bool {
	session := self.c.Modes().HistorySearch
	return session != nil && session.Running()
}

// StopHistorySearch stops the running history search, and reports whether one was running.
func (self *ModeHelper) StopHistorySearch() bool {
	return stopHistorySearch(self.c)
}

// planHistorySearch decides what a refresh of Commits does, for a text filter without a path
// that makes key. It runs on the UI thread, and it starts a new session when the key differs.
func (self *RefreshHelper) planHistorySearch(key filtering.HistorySearchKey) (historySearchAction, *filtering.HistorySearch) {
	// The change of the filter has a refresh of its own, so an older one has nothing to do.
	if !self.historySearchKeyIsSet(key) {
		return historySearchWait, nil
	}
	if session := self.c.Modes().HistorySearch; session != nil {
		if session.Key == key {
			switch {
			case session.Running():
				return historySearchWait, session
			case session.Interrupted():
				return historySearchShow, session
			default:
				return historySearchCheck, session
			}
		}
		endHistorySearch(self.c)
	}

	session := filtering.NewHistorySearch(key)
	self.c.Modes().HistorySearch = session
	self.c.Model().Commits = []*models.Commit{}
	// The commits found are added without a graph, so the list has none from now on.
	self.c.Model().CommitsWereFilteredAtLastRefresh = true
	self.c.Contexts().LocalCommits.SetSelection(0)
	return historySearchStart, session
}

// refreshHistorySearch is the refresh of Commits while a text filter without a path is set.
// It runs on a refresh goroutine, and waits for the UI thread, so a demo, whose UI thread waits for
// the refresh, can't use a text filter without a path.
func (self *RefreshHelper) refreshHistorySearch(captured capturedCommitState, commitSelection types.CommitSelectionBehavior, env refreshEnv) {
	refName, _ := self.refForLog(env)
	key := historySearchKey(captured, refName)

	var action historySearchAction
	var session *filtering.HistorySearch
	if !self.captureOnUIThread(true, env.background, func() {
		action, session = self.planHistorySearch(key)
	}) {
		return
	}

	switch action {
	case historySearchWait:
	case historySearchShow:
		self.showHistorySearch(session, captured, commitSelection, env)
	case historySearchStart:
		// The list is empty until the first commit is found.
		self.refreshView(self.c.Contexts().LocalCommits, env)
		self.startHistorySearchRun(session, key, env, captured.hashPool, nil, nil)
	case historySearchCheck:
		self.checkHistorySearch(session, key, captured, commitSelection, env)
	}
}

// checkHistorySearch resolves the tips of a complete session and, when some of them are not
// covered yet, searches from them. Otherwise it shows the list.
func (self *RefreshHelper) checkHistorySearch(session *filtering.HistorySearch, key filtering.HistorySearchKey, captured capturedCommitState, commitSelection types.CommitSelectionBehavior, env refreshEnv) {
	tips, err := env.git.Loaders.CommitLoader.HistorySearchTips(key.Ref, key.All)
	if err != nil {
		self.onUIThreadUnlessRepoChanged(env, func() { self.c.ErrorToast(err.Error()) })
		return
	}
	// The session is checked again on the UI thread: it may have changed while the tips were resolved.
	var outcome historySearchAction
	var covered []string
	if !self.captureOnUIThread(true, env.background, func() {
		if self.c.Modes().HistorySearch != session || session.State != filtering.HistorySearchComplete {
			return
		}
		if lo.SomeBy(tips, func(tip string) bool { return !session.IsCovered(tip) }) {
			session.State = filtering.HistorySearchRunning
			covered = session.CoveredTips()
			outcome = historySearchStart
			return
		}
		outcome = historySearchShow
	}) {
		return
	}
	switch outcome {
	case historySearchStart:
		self.startHistorySearchRun(session, key, env, captured.hashPool, tips, covered)
	case historySearchShow:
		self.showHistorySearch(session, captured, commitSelection, env)
	}
}

// startHistorySearchRun runs the search of session on a worker, with a waiting status that
// does not block input. hashPool is the model's, read on the UI thread before. tips is nil when
// the search resolves them itself; covered is the tips that the session has covered.
func (self *RefreshHelper) startHistorySearchRun(session *filtering.HistorySearch, key filtering.HistorySearchKey, env refreshEnv, hashPool *utils.StringPool, tips []string, covered []string) {
	self.c.WithWaitingStatus(self.c.Tr.SearchingHistory, func(gocui.Task) error {
		self.runHistorySearch(session, key, env, hashPool, tips, covered)
		return nil
	})
}

// runHistorySearch searches the uncovered tips of session, and adds what it finds to the list
// as it goes. It runs on a worker.
func (self *RefreshHelper) runHistorySearch(session *filtering.HistorySearch, key filtering.HistorySearchKey, env refreshEnv, hashPool *utils.StringPool, tips []string, covered []string) {
	loader := env.git.Loaders.CommitLoader
	if tips == nil {
		var err error
		if tips, err = loader.HistorySearchTips(key.Ref, key.All); err != nil {
			self.finishHistorySearch(session, env, nil, err)
			return
		}
		var proceed bool
		if !self.captureOnUIThread(true, env.background, func() {
			proceed = self.c.Modes().HistorySearch == session && session.Running()
			if proceed {
				covered = session.CoveredTips()
			}
		}) || !proceed {
			return
		}
	}

	fresh := lo.Filter(tips, func(tip string, _ int) bool { return !slices.Contains(covered, tip) })
	if len(fresh) == 0 {
		self.finishHistorySearch(session, env, tips, nil)
		return
	}

	// The commits found are added in batches, every historySearchFlushInterval, on the UI thread.
	var mutex sync.Mutex
	var pending []*models.Commit
	flush := func() {
		mutex.Lock()
		defer mutex.Unlock()
		if len(pending) == 0 {
			return
		}
		batch := pending
		pending = nil
		self.c.OnUIThread(func() error {
			self.addHistorySearchCommits(session, env.generation, batch)
			return nil
		})
	}
	done := make(chan struct{})
	var flushing sync.WaitGroup
	flushing.Add(1)
	go utils.Safe(func() {
		defer flushing.Done()
		ticker := time.NewTicker(historySearchFlushInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				flush()
			case <-done:
				return
			}
		}
	})

	err := loader.StreamHistorySearch(historySearchOptions(key, hashPool), fresh, covered, func(commit *models.Commit) bool {
		mutex.Lock()
		pending = append(pending, commit)
		mutex.Unlock()
		return session.StopRequested()
	})
	close(done)
	flushing.Wait()
	flush()
	self.finishHistorySearch(session, env, tips, err)
}

// finishHistorySearch ends a run of session, on the UI thread. A run that was stopped keeps what
// it found, and says so; one that failed shows its error. A complete run covers tips. Either way
// Commits is refreshed once.
func (self *RefreshHelper) finishHistorySearch(session *filtering.HistorySearch, env refreshEnv, tips []string, err error) {
	self.c.OnUIThread(func() error {
		if !self.historySearchIsCurrent(session, env.generation) {
			// Nothing waits for a run that is over, also when its repository is opened again.
			session.State = filtering.HistorySearchInterrupted
			return nil
		}
		switch {
		case session.StopRequested() || errors.Is(err, oscommands.ErrCommandStopped):
			session.State = filtering.HistorySearchInterrupted
			if session.StopRequested() {
				self.c.Toast(self.c.Tr.SearchStoppedToast)
			}
		case err != nil:
			session.State = filtering.HistorySearchInterrupted
			self.c.ErrorToast(err.Error())
		default:
			session.State = filtering.HistorySearchComplete
			session.Cover(tips...)
		}
		self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.COMMITS}})
		return nil
	})
}

// historySearchIsCurrent reports whether session is still the repository's history search, and
// the repository is the one that the search started for. It is called on the UI thread.
func (self *RefreshHelper) historySearchIsCurrent(session *filtering.HistorySearch, generation int) bool {
	return self.c.State().GetRepoGeneration() == generation && self.c.Modes().HistorySearch == session
}

// addHistorySearchCommits adds the commits that a run found to the end of the list, skipping
// those that are there already. It runs on the UI thread.
func (self *RefreshHelper) addHistorySearchCommits(session *filtering.HistorySearch, generation int, found []*models.Commit) {
	if !self.historySearchIsCurrent(session, generation) {
		return
	}
	added := []*models.Commit{}
	for _, commit := range found {
		if !session.IsFound(commit.Hash()) {
			session.AddFound(commit.Hash())
			added = append(added, commit)
		}
	}
	if len(added) == 0 {
		return
	}
	self.c.Model().Commits = append(self.c.Model().Commits, added...)
	self.RefreshAuthors(added)
	self.c.PostRefreshUpdate(self.c.Contexts().LocalCommits)
}

// showHistorySearch loads the log of the session's key, without the text, and shows the commits
// the session found. Nothing is shown while a run is in progress.
func (self *RefreshHelper) showHistorySearch(session *filtering.HistorySearch, captured capturedCommitState, commitSelection types.CommitSelectionBehavior, env refreshEnv) {
	loaded, err := self.loadCommitsForRefresh(captured, env, true)
	if err != nil {
		self.onUIThreadUnlessRepoChanged(env, func() { self.c.ErrorToast(err.Error()) })
		return
	}
	self.applyLoadedCommits(captured, commitSelection, env, loaded, func(commits []*models.Commit) ([]*models.Commit, bool) {
		if self.c.Modes().HistorySearch != session || session.Running() {
			return nil, false
		}
		return lo.Filter(commits, func(commit *models.Commit, _ int) bool { return session.IsFound(commit.Hash()) }), true
	})
	self.refreshView(self.c.Contexts().LocalCommits, env)
}
