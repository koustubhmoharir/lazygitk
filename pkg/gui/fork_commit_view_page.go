package gui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/rivo/uniseg"
)

// Fork: lays out the parts of a commit's page that are not a file's rows: the header, the list of
// files and the heading over each file's diff (see fork_commit_view_task.go). Text from git is
// shown with its control characters made visible, so that it can't style the view or state records.

// commitViewStyles are the colours of the page, which are the palette's. They are read on the UI
// thread, where the theme is set.
type commitViewStyles struct {
	subject, hash, refs, subdued, added, deleted, failed style.TextStyle
	status                                               map[string]style.TextStyle
}

func newCommitViewStyles(lightBackground bool) commitViewStyles {
	subtext := style.New().SetFg(style.NewRGBColor(color.HEX(config.ForkPaletteSubtext(lightBackground))))
	statuses := map[string]style.TextStyle{}
	for _, status := range []string{"A", "C", "D", "M", "R", "T"} {
		statuses[status] = presentation.ChangeStatusStyle(status)
	}
	return commitViewStyles{
		subject: style.AttrBold,
		hash:    style.FgYellow,
		refs:    style.FgCyan,
		subdued: subtext,
		added:   style.FgGreen,
		deleted: style.FgRed,
		failed:  style.FgRed,
		status:  statuses,
	}
}

// commitViewLayout is what the page is laid out with.
type commitViewLayout struct {
	width                       int
	wrapLines                   bool
	tabWidth                    int
	tr                          *i18n.TranslationSet
	styles                      commitViewStyles
	timeFormat, shortTimeFormat string
	now                         time.Time
}

// text returns text from git as lines to show: its control characters but tabs and line breaks are
// visible, and, where the view doesn't wrap, the lines are wrapped here.
func (l commitViewLayout) text(text string) []string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		line = showControlCharacters(line)
		if l.wrapLines || line == "" {
			result = append(result, line)
			continue
		}
		wrapped, _, _ := utils.WrapViewLinesToWidth(true, false, line, l.width, l.tabWidth)
		result = append(result, wrapped...)
	}
	return result
}

// styled returns the lines of text from git, each in the style.
func (l commitViewLayout) styled(s style.TextStyle, text string) []string {
	lines := l.text(text)
	for i, line := range lines {
		lines[i] = s.Sprint(line)
	}
	return lines
}

// failure returns the lines that show a git error in place of what it failed to give.
func (l commitViewLayout) failure(err error) []string {
	return l.styled(l.styles.failed, strings.TrimRight(err.Error(), "\n"))
}

func (l commitViewLayout) date(timestamp int64) string {
	return fmt.Sprintf(l.tr.CommitViewDate,
		utils.UnixToDateSmart(l.now, timestamp, l.timeFormat, l.shortTimeFormat),
		utils.TimeAgo(l.now, timestamp))
}

// header returns the lines of a commit's header.
func (l commitViewLayout) header(h git_commands.CommitHeader) []string {
	lines := l.styled(l.styles.subject, h.Subject)
	lines = append(lines, l.text(h.AuthorName+" <"+h.AuthorEmail+">, "+l.date(h.AuthorTime))...)
	if h.CommitterName != h.AuthorName {
		lines = append(lines, l.text(fmt.Sprintf(l.tr.CommitViewCommittedBy, h.CommitterName, l.date(h.CommitterTime)))...)
	}
	hash := l.styles.hash.Sprint(h.ShortHash)
	if h.Refs != "" {
		hash += " " + l.styles.refs.Sprint("("+showControlCharacters(h.Refs)+")")
	}
	lines = append(lines, hash)
	if h.Body != "" {
		lines = append(lines, "")
		lines = append(lines, l.text(h.Body)...)
	}
	if h.Notes != "" {
		lines = append(lines, "", l.styles.subdued.Sprint(l.tr.CommitViewNotes))
		lines = append(lines, l.text(h.Notes)...)
	}
	return lines
}

// displayPath returns a path as it is shown, on one line.
func displayPath(path string) string {
	return strings.ReplaceAll(showControlCharacters(path), "\t", "^I")
}

// statablePath reports whether a record and a link can state the path: a control character would
// end them.
func statablePath(path string) bool {
	return !strings.ContainsFunc(path, unicode.IsControl)
}

// shortenLeft returns path cut on its left to width columns, at a folder where one is in reach,
// so that the file name is kept for as long as there is room for it.
func shortenLeft(path string, width int) string {
	if uniseg.StringWidth(path) <= width {
		return path
	}
	const ellipsis = "…"
	if width <= 1 {
		return ellipsis
	}
	for i := range path {
		if path[i] == '/' && uniseg.StringWidth(path[i:]) < width {
			return ellipsis + path[i:]
		}
	}
	rest := path
	for uniseg.StringWidth(rest) >= width {
		_, rest, _, _ = uniseg.FirstGraphemeClusterInString(rest, -1)
	}
	return ellipsis + rest
}

const renameArrow = " → "

// fileName returns the name of a file in width columns: its path, or both paths of a rename.
func fileName(file git_commands.ChangedFile, width int) string {
	path := displayPath(file.Path)
	if file.OldPath == file.Path {
		return shortenLeft(path, width)
	}
	old := displayPath(file.OldPath)
	room := width - uniseg.StringWidth(renameArrow)
	oldWidth, newWidth := uniseg.StringWidth(old), uniseg.StringWidth(path)
	if oldWidth+newWidth > room {
		// Each name has half, and what the other leaves of its half.
		newWidth = min(newWidth, max(room-min(oldWidth, room/2), 1))
		oldWidth = max(room-newWidth, 1)
	}
	return shortenLeft(old, oldWidth) + renameArrow + shortenLeft(path, newWidth)
}

// scaleLinear is git's scaling of a diffstat bar: a change of any size has a symbol.
func scaleLinear(count, width, largest int) int {
	if count == 0 {
		return 0
	}
	return 1 + count*(width-1)/largest
}

// statBar returns the numbers of + and - that show a file's change, where the largest change of
// the list has width symbols. It is git's arithmetic (see show_stats in git's diff.c).
func statBar(added, deleted, width, largest int) (int, int) {
	if largest <= width {
		return added, deleted
	}
	total := scaleLinear(added+deleted, width, largest)
	if total < 2 && added > 0 && deleted > 0 {
		total = 2
	}
	if added < deleted {
		added = scaleLinear(added, width, largest)
		return added, total - added
	}
	deleted = scaleLinear(deleted, width, largest)
	return total - deleted, deleted
}

// statWidths divides the room of a line of the list between the names and the bars, as git's
// diffstat does: names are cut before a bar gets less than about three eighths of the room.
func statWidths(room, longestName, largestChange int) (int, int) {
	name, bar := longestName, largestChange
	if name+bar > room {
		if bar > room*3/8 {
			bar = max(room*3/8, 6)
		}
		if name > room-bar {
			name = max(room-bar, 1)
		} else {
			bar = room - name
		}
	}
	return name, max(bar, 1)
}

// fileList returns the totals and a line for each file, with a link from each name to the file's
// diff below.
func (l commitViewLayout) fileList(files []git_commands.ChangedFile) []string {
	added, deleted, largest, longest := 0, 0, 0, 0
	addedWidth, deletedWidth := 0, 0
	binary := false
	for _, f := range files {
		added += f.Added
		deleted += f.Deleted
		largest = max(largest, f.Added+f.Deleted)
		name := uniseg.StringWidth(displayPath(f.Path))
		if f.OldPath != f.Path {
			name += uniseg.StringWidth(displayPath(f.OldPath) + renameArrow)
		}
		longest = max(longest, name)
		addedWidth = max(addedWidth, len(fmt.Sprintf("+%d", f.Added)))
		deletedWidth = max(deletedWidth, len(fmt.Sprintf("-%d", f.Deleted)))
		binary = binary || f.Binary
	}

	totals := l.tr.CommitViewOneFileChanged
	if len(files) != 1 {
		totals = fmt.Sprintf(l.tr.CommitViewFilesChanged, len(files))
	}
	lines := make([]string, 0, len(files)+1)
	lines = append(lines, totals+" "+l.styles.added.Sprintf("+%d", added)+" "+l.styles.deleted.Sprintf("-%d", deleted))

	countsWidth := addedWidth + 1 + deletedWidth
	if binary {
		countsWidth = max(countsWidth, uniseg.StringWidth(l.tr.CommitViewBinaryCount))
	}
	// The letter and its space, two spaces before the counts and one before the bar.
	nameWidth, barWidth := statWidths(l.width-countsWidth-5, longest, largest)
	for _, f := range files {
		name := fileName(f, nameWidth)
		padding := strings.Repeat(" ", max(nameWidth-uniseg.StringWidth(name), 0))
		if statablePath(f.Path) {
			name = style.PrintHyperlink(name, helpers.DiffStatLinkScheme+f.Path)
		}
		line := l.styles.status[f.Status].Sprint(f.Status) + " " + name + padding + "  "
		if f.Binary {
			line += l.tr.CommitViewBinaryCount
		} else {
			counts := l.styles.added.Sprintf("%*s", addedWidth, fmt.Sprintf("+%d", f.Added)) + " " +
				l.styles.deleted.Sprintf("%*s", deletedWidth, fmt.Sprintf("-%d", f.Deleted))
			line += counts
			plus, minus := statBar(f.Added, f.Deleted, barWidth, largest)
			if plus+minus > 0 {
				line += strings.Repeat(" ", countsWidth-addedWidth-1-deletedWidth+1)
				if plus > 0 {
					line += l.styles.added.Sprint(strings.Repeat("+", plus))
				}
				if minus > 0 {
					line += l.styles.deleted.Sprint(strings.Repeat("-", minus))
				}
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// heading returns the line over a file's diff. Its record states the file, so that the jumps
// between files and the actions on a file find it.
func (l commitViewLayout) heading(file git_commands.ChangedFile) string {
	record := ""
	if statablePath(file.Path) {
		record = "\x1b]1717;1;f;;;" + file.Path + "\x07"
	}
	name := fileName(file, max(l.width-2, 1))
	line := record + l.styles.status[file.Status].Sprint(file.Status) + " " + l.styles.subject.Sprint(name)
	if rule := l.width - uniseg.StringWidth(name) - 3; rule > 0 {
		line += " " + l.styles.subdued.Sprint(strings.Repeat("─", rule))
	}
	return line
}

// note returns the line that stands for a diff that is not shown.
func (l commitViewLayout) note(text string) string {
	return l.styles.subdued.Sprint("  " + text)
}
