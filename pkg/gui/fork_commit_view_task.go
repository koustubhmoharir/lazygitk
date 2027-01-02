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

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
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
	appearance := gui.fileHighlightAppearance()
	layout := commitViewLayout{
		wrapLines:   task.Options.WrapLines,
		tabWidth:    task.Options.TabWidth,
		tr:          gui.c.Tr,
		styles:      newCommitViewStyles(appearance.lightBackground),
		timeFormat:  gui.UserConfig().Gui.TimeFormat,
		now:         time.Now(),
		authorStyle: gui.authorStyleOnUIThread,
	}
	// The command is never run: it names the render in the log.
	cmd := exec.Command("git", "show", task.Commit, task.From, task.To)
	identity := task.Identity
	// The pane's review is for the main view alone.
	pane := gui.mainContextForView(view)
	if view != gui.Views.Main {
		pane = nil
	}
	var place *pagePlace
	scroll := 0
	if pane != nil {
		place, scroll = gui.commitViewPlaceToRestore(view, pane, identity)
	}
	if pane != nil {
		shown := pane.Review != nil && pane.Review.Place != nil && pane.Review.Comparison == identity
		pane.PlanLanding(identity, task.Text != "" && place == nil, shown)
	}
	run := func(spec renderSpec) (startRender, onCloseRender) {
		layout.width = spec.width
		page := &commitViewPage{task: task, layout: layout, appearance: appearance, escapes: newEscapeMemo(), offset: scroll}
		page.report = func(err error) { gui.c.Log.Error(err) }
		reader, onClose := page.output(gui.syntaxWork(spec))
		// A folder's comparisons are the view's tabs, shown once they are listed (see folderTop).
		page.showTabs = func(tabs []string) {
			if err := gui.g.OnUIThreadAndWaitBackground(func() {
				if !spec.superseded() {
					view.Tabs, view.TabIndex = tabs, task.Folder.TabIndex
				}
			}); err != nil {
				gui.c.Log.Error(err)
			}
		}
		var review *pageReview
		if pane != nil {
			split := types.SplitDiff(task.Options.Layout, spec.width, task.Options.WrapLines)
			review = newPageReview(gui, pane, view, identity, split, scroll)
			review.text = task.Text
			page.add = func(b *pageBlock) {
				if err := gui.g.OnUIThreadAndWaitBackground(func() { review.add(b) }); err != nil {
					gui.c.Log.Error(err)
				}
			}
			if place != nil {
				gui.restoreCommitViewPlace(view, pane, review, page, place)
			}
		}
		start := func() (tasks.Cmd, io.Reader) {
			// The view wraps to this width, as a plain render does (see plainRender).
			spec.view.SetContentWidth(spec.width)
			err := gui.g.OnUIThreadAndWaitBackground(func() {
				if !spec.superseded() {
					gui.showFreshLines(view, task.Key, page.diffs.fresh)
					if review != nil {
						gui.getManager(view).AddPaintHookForNextTask(task.Key, func() {
							gui.installPageReview(view, review)
							gui.landOnOccurrence(view, pane, identity)
						}, func() {})
					}
				}
			})
			if err != nil {
				gui.c.Log.Error(err)
			}
			return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, reader
		}
		return start, onClose
	}
	return gui.newCmdTaskWithRenderKeyed(view, cmd, nil, task.Key, run)
}

// authorStyleOnUIThread returns the author's colour from a render's goroutine: the colours are
// kept in maps that only the UI thread may touch.
func (gui *Gui) authorStyleOnUIThread(name string) style.TextStyle {
	result := style.New()
	if err := gui.g.OnUIThreadAndWaitBackground(func() { result = *authors.AuthorStyle(name) }); err != nil {
		gui.c.Log.Error(err)
	}
	return result
}

// commitViewPlaceToRestore returns where to show the page of the identity, and how far its columns
// are scrolled: where the page was left for a file of it, or where it is now when this is a
// re-render of it.
func (gui *Gui) commitViewPlaceToRestore(view *gocui.View, pane *context.MainContext, identity string) (*pagePlace, int) {
	old := pane.Review
	samePage := old != nil && old.Place != nil && old.Comparison == identity
	place, ok := pane.RestorePlace.(*pagePlace)
	if !ok || place.identity != identity {
		place = nil
		if samePage && view.Highlight {
			place, _ = old.Place().(*pagePlace)
		}
	}
	pane.RestorePlace = nil
	if place != nil {
		// Kept until it is shown, for a render that replaces this one.
		pane.RestorePlace = place
		return place, place.scroll
	}
	if samePage {
		return nil, old.Scroll
	}
	return nil, 0
}

// restoreCommitViewPlace has the render read the page as far as the place, and show it there.
func (gui *Gui) restoreCommitViewPlace(view *gocui.View, pane *context.MainContext, review *pageReview, page *commitViewPage, place *pagePlace) {
	page.wanted = []pageRowRef{place.cursor}
	if place.far != nil {
		page.wanted = append(page.wanted, *place.far)
	}
	height := view.InnerHeight()
	gui.getManager(view).SetRestoreForNextTask(&tasks.RenderRestore{
		FirstPaintReady: func() bool {
			line := int(page.reached.Load())
			return line > 0 && view.OffscreenLineCount() >= line+height
		},
		Apply: func(swapIn func()) {
			swapIn()
			review.show(place)
		},
		Done: func() {
			if pane.RestorePlace == place {
				pane.RestorePlace = nil
			}
		},
	})
}

// commitViewPage produces the page, a part at a time.
type commitViewPage struct {
	task       *types.CommitViewTask
	layout     commitViewLayout
	appearance fileHighlightAppearance
	// closed is set once the page is read to its end or the render is stopped, from any goroutine. Nothing is
	// asked of git then.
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
	// linkTargets are the targets of the links that are described by them, and linkTargetsErr is what failed.
	linkTargets    map[string]string
	linkTargetsErr error
	// filteredErr and sizesErr are shown by each file that needs what failed.
	filteredErr, sizesErr error

	// escapes are shared by the drawing of the page's files, all on the render's goroutine.
	escapes *escapeMemo
	// diffs are the lines of the files' diffs so far, and work the tokenising of the files.
	diffs lazyParts
	work  syntaxWork

	// add, unless nil, gives the page's review the blocks of a part before the part is shown.
	add func(*pageBlock)
	// lines is the number of lines of the parts so far.
	lines int
	// offset is how far the files' columns are scrolled sideways.
	offset int
	// links are the files that lines of the top go to, by line.
	links map[int]string
	// wanted are the rows of the place to restore that no part has had yet, and reached is how far
	// down the page the parts with the others go, once all have been found.
	wanted  []pageRowRef
	found   int
	reached atomic.Int64

	// counted are the files that Git names for the text filter, whose changed lines are the page's
	// occurrences. report gets what the page cannot show, such as a failed git command.
	counted *set.Set[string]
	report  func(error)

	// folder is what the page's files are, when the page is one of a folder (see types.CommitViewFolder).
	folder *types.CommitViewFiles
	// showTabs shows the comparisons of a folder's page in the view, once they are listed.
	showTabs func(tabs []string)
}

// output returns the page's reader, and what its task calls when it reads no more. That is at the end of the
// page too, which is still shown then, so it doesn't end the work on the page's colours: the work ends when
// the view is asked to show something else.
func (p *commitViewPage) output(work syntaxWork) (io.Reader, onCloseRender) {
	p.work = work
	return &chunkReader{next: p.next, closed: &p.closed}, func() { p.closed.Store(true) }
}

// pagePart is a part of a page: lines of text, and then a file's diff, if it has one.
type pagePart struct {
	lines []string
	diff  *lazyRows
}

// next returns the next part of the page, and false after the last.
func (p *commitViewPage) next() (pagePart, bool) {
	if p.closed.Load() {
		return pagePart{}, false
	}
	if !p.started {
		p.started = true
		lines := p.top()
		submodules := map[string]bool{}
		for _, file := range p.files {
			if isSubmoduleChange(file) {
				submodules[file.Path] = true
			}
		}
		p.addBlock(&pageBlock{links: p.links, submodules: submodules}, lines, nil)
		return pagePart{lines: lines}, true
	}
	if p.drawn >= len(p.files) {
		return pagePart{}, false
	}

	if !p.asked {
		p.asked = true
		p.askAboutFiles()
		if p.closed.Load() {
			return pagePart{}, false
		}
	}
	file := p.files[p.drawn]
	p.drawn++
	heading := []string{"", p.layout.heading(file)}
	body, drawn := p.fileLines(file)
	key := pageKey{path: file.Path}
	part := pagePart{lines: slices.Concat(heading, body)}
	headingBlock := &pageBlock{key: key, file: &file}
	// Fork: when the file's diff is not shown, its heading is the occurrence of the file.
	if drawn == nil && p.counts(file.Path) {
		headingBlock.stops = []reviewStop{{offset: 1}}
	}
	p.addBlock(headingBlock, part.lines, nil)
	if drawn != nil {
		part.diff = drawn.lines
		p.diffs.add(p.lines, drawn.lines)
		key.diff = true
		p.addBlock(&pageBlock{key: key, file: &file}, nil, drawn)
	}
	return part, !p.closed.Load()
}

// addBlock gives the next lines of the page, which are text unless drawn is given, to the page's
// review.
func (p *commitViewPage) addBlock(b *pageBlock, lines []string, drawn *drawnRows) {
	first, count := p.lines, len(lines)
	if drawn != nil {
		count = drawn.lines.count
	}
	p.lines += count
	if p.add == nil || count == 0 || p.closed.Load() {
		return
	}
	// The review's state is the page's, which add gives the block.
	state := &context.DiffReview{}
	if drawn == nil {
		b.review = newTextReview(state, lines, p.layout.width, p.layout.tabWidth, p.layout.wrapLines)
	} else {
		b.review = newDiffReview(state, *drawn, p.task.Options, p.layout.width)
		if b.file != nil && p.counts(b.file.Path) {
			b.stops = b.review.occurrenceStops(p.task.Text)
		}
	}
	b.review.first = first
	p.wanted = slices.DeleteFunc(p.wanted, func(ref pageRowRef) bool {
		if ref.key != b.key {
			return false
		}
		p.found = max(p.found, ref.bufferIn(b.review)+1)
		return true
	})
	p.add(b)
	if len(p.wanted) == 0 {
		p.reached.Store(int64(p.found))
	}
}

// top returns the lines above the first file's diff: the header and the list of files.
func (p *commitViewPage) top() []string {
	if p.task.Folder != nil {
		return p.folderTop()
	}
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
	var files []git_commands.ChangedFile
	var err error
	if p.task.Stash {
		files, err = p.task.Source.StashChangedFiles(p.to)
	} else {
		files, err = p.task.Source.ChangedFilesBetween(p.from, p.to, p.task.Paths)
	}
	if err != nil {
		return append(lines, p.layout.failure(err)...)
	}
	p.files = files
	return p.listFiles(lines, files)
}

// folderTop returns the lines above the first file's diff of a folder's page: its heading, and the list of
// the files that it lists. The comparisons of the page are shown with its list.
func (p *commitViewPage) folderTop() []string {
	lines := p.layout.styled(p.layout.styles.subject, p.task.Folder.Heading)
	files, err := p.task.Folder.List()
	if p.closed.Load() {
		return nil
	}
	lines = append(lines, "")
	if err != nil {
		return append(lines, p.layout.failure(err)...)
	}
	p.folder = &files
	p.files = files.Changed
	if p.showTabs != nil {
		p.showTabs(files.Tabs)
	}
	if len(files.Changed) == 0 {
		return append(lines, p.layout.note(files.NoChanges))
	}
	return p.listFiles(lines, files.Changed)
}

// listFiles returns the lines after lines that list the files: the totals and a line for each file, each
// name a link to the file's diff below.
func (p *commitViewPage) listFiles(lines []string, files []git_commands.ChangedFile) []string {
	p.links = map[int]string{}
	for i, file := range files {
		if statablePath(file.Path) {
			p.links[len(lines)+1+i] = file.Path
		}
	}
	return append(lines, p.layout.fileList(files)...)
}

// chunkReader reads the parts that next returns, asking for one only once the one before it has
// been read, and drawing the lines of a diff as they are read.
type chunkReader struct {
	next    func() (pagePart, bool)
	closed  *atomic.Bool
	pending string
	// diff is the diff being read, and line the next line of it.
	diff *lazyRows
	line int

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
		if r.diff != nil && r.line < r.diff.count {
			r.pending = r.diff.line(r.line) + "\n"
			r.line++
			break
		}
		part, ok := r.next()
		if !ok {
			return 0, io.EOF
		}
		r.diff, r.line = part.diff, 0
		r.addPart(part)
		if len(part.lines) > 0 {
			r.pending = strings.Join(part.lines, "\n") + "\n"
		}
	}
	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

// addPart records where the part ends, before any of it is handed out.
func (r *chunkReader) addPart(part pagePart) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	lines := len(part.lines)
	if part.diff != nil {
		lines += part.diff.count
	}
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
