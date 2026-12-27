package gui

import (
	"errors"
	"io"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
)

// Fork: renders a types.CommitViewTask, the built-in view's page of a commit. The render's reader
// produces the page as it is read: the header and the list of files first, then one file at a
// time, so that a file's content is only asked of git once the view reads that far. The reader
// does its work in Read, on the goroutine that reads it, so stopping the render leaves no
// goroutine or process of its own behind.

func (gui *Gui) newCommitViewTask(view *gocui.View, task *types.CommitViewTask) error {
	// The terminal's appearance and the theme are read here, on the UI thread.
	appearance := fileHighlightAppearance{
		lightBackground: gui.terminalHasLightBackground(),
		trueColor:       gui.g.TrueColor(),
	}
	layout := commitViewLayout{
		wrapLines:       task.Options.WrapLines,
		tabWidth:        task.Options.TabWidth,
		tr:              gui.c.Tr,
		styles:          newCommitViewStyles(appearance.lightBackground),
		timeFormat:      gui.UserConfig().Gui.TimeFormat,
		shortTimeFormat: gui.UserConfig().Gui.ShortTimeFormat,
		now:             time.Now(),
	}
	// The command is never run: it names the render in the log.
	cmd := exec.Command("git", "show", task.Commit, task.From, task.To)
	run := func(spec renderSpec) (startRender, onCloseRender) {
		layout.width = spec.width
		page := &commitViewPage{task: task, layout: layout, appearance: appearance, escapes: newEscapeMemo()}
		start := func() (tasks.Cmd, io.Reader) {
			// The view wraps to this width, as a plain render does (see plainRender).
			spec.view.SetContentWidth(spec.width)
			return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, &chunkReader{next: page.next, closed: &page.closed}
		}
		return start, func() { page.closed.Store(true) }
	}
	return gui.newCmdTaskWithRenderKeyed(view, cmd, nil, task.Key, run)
}

// commitViewPage produces the page, a part at a time.
type commitViewPage struct {
	task       *types.CommitViewTask
	layout     commitViewLayout
	appearance fileHighlightAppearance
	// closed is set once the render is stopped, from any goroutine. Nothing is asked of git then.
	closed atomic.Bool

	started bool
	// from and to are the revisions compared.
	from, to string
	files    []git_commands.ChangedFile
	// drawn is the number of files drawn so far.
	drawn int

	// What git is asked once, about all the files, when the first one is reached.
	asked               bool
	filtered, generated map[string]bool
	sizes               map[string]int64
	// filteredErr and sizesErr are shown by each file that needs what failed.
	filteredErr, sizesErr error

	// escapes are shared by the drawing of the page's files, all on the render's goroutine.
	escapes *escapeMemo
}

// next returns the next part of the page, which ends in a newline, and false after the last.
func (p *commitViewPage) next() (string, bool) {
	if p.closed.Load() {
		return "", false
	}
	if !p.started {
		p.started = true
		return joinLines(p.top()), true
	}
	if p.drawn >= len(p.files) {
		return "", false
	}

	if !p.asked {
		p.asked = true
		p.askAboutFiles()
		if p.closed.Load() {
			return "", false
		}
	}
	file := p.files[p.drawn]
	p.drawn++
	lines := append([]string{"", p.layout.heading(file)}, p.fileLines(file)...)
	return joinLines(lines), !p.closed.Load()
}

// top returns the lines above the first file's diff: the header and the list of files.
func (p *commitViewPage) top() []string {
	p.from, p.to = p.task.From, p.task.To
	var lines []string
	if p.task.Commit == "" {
		lines = p.layout.styled(p.layout.styles.subject, p.task.RangeTitle)
	} else {
		// A merge is compared with its first parent, and a root commit with the empty tree.
		p.from, p.to = p.task.Commit+"^", p.task.Commit
		header, err := p.task.Source.CommitHeader(p.task.Commit)
		if err != nil {
			lines = p.layout.failure(err)
		} else {
			lines = p.layout.header(header)
			if len(header.Parents) == 0 {
				p.from = models.EmptyTreeCommitHash
			}
		}
	}
	if p.closed.Load() {
		return nil
	}

	lines = append(lines, "")
	files, err := p.task.Source.ChangedFilesBetween(p.from, p.to, p.task.Paths)
	if err != nil {
		return append(lines, p.layout.failure(err)...)
	}
	p.files = files
	return append(lines, p.layout.fileList(files)...)
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n") + "\n"
}

// chunkReader reads the parts that next returns, asking for one only once the one before it has
// been read.
type chunkReader struct {
	next    func() (string, bool)
	closed  *atomic.Bool
	pending string

	// The number of lines up to the end of each part returned so far (see EndsPart).
	mutex sync.Mutex
	ends  []int
}

// EndsPart makes the task show each part as soon as it has read it.
func (r *chunkReader) EndsPart(line int) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	_, found := slices.BinarySearch(r.ends, line)
	return found
}

func (r *chunkReader) Read(p []byte) (int, error) {
	for r.pending == "" {
		if r.closed.Load() {
			return 0, io.EOF
		}
		chunk, ok := r.next()
		if !ok {
			return 0, io.EOF
		}
		r.pending = chunk
		r.addPart(chunk)
	}
	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

// addPart records where the part ends, before any of it is handed out.
func (r *chunkReader) addPart(chunk string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	lines := strings.Count(chunk, "\n")
	if len(r.ends) > 0 {
		lines += r.ends[len(r.ends)-1]
	}
	r.ends = append(r.ends, lines)
}

var errRenderStopped = errors.New("the render was stopped")

// stoppableReader is a FileReader that asks nothing more once the render is stopped, so that a
// file being read when it is stops after the git command in hand.
type stoppableReader struct {
	types.FileReader
	closed *atomic.Bool
}

func (r stoppableReader) Stat(side types.FileRevision) (types.FileStat, error) {
	if r.closed.Load() {
		return types.FileStat{}, errRenderStopped
	}
	return r.FileReader.Stat(side)
}

func (r stoppableReader) Read(side types.FileRevision, stat types.FileStat) (string, error) {
	if r.closed.Load() {
		return "", errRenderStopped
	}
	return r.FileReader.Read(side, stat)
}

func (r stoppableReader) HasFilter(paths []string) (bool, error) {
	if r.closed.Load() {
		return false, errRenderStopped
	}
	return r.FileReader.HasFilter(paths)
}
