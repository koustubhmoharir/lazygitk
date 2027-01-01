package types

import (
	"github.com/jesseduffield/lazygit/pkg/gui/modes/cherrypicking"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/marked_base_commit"
)

type Modes struct {
	Filtering        filtering.Filtering
	CherryPicking    *cherrypicking.CherryPicking // shared by all repo states; see Gui.cherryPicking
	MarkedBaseCommit marked_base_commit.MarkedBaseCommit

	// Fork: the history search of the text filter, or nil (see modes/filtering/fork_history_search.go).
	HistorySearch *filtering.HistorySearch
}
