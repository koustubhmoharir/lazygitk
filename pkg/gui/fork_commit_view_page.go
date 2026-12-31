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
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/rivo/uniseg"
)

// Fork: lays out the parts of a commit's page that are not a file's rows: the header, the list of
// files and the heading over each file's diff (see fork_commit_view_task.go). Text from git is
// shown with its control characters made visible, so that it can't style the view or state records.

// commitViewStyles are the colours of the page, which are the palette's. They are read on the UI
// thread, where the theme is set, so the layout uses these and not the theme's. The authors'
// colours are asked for there as the header is laid out (see commitViewLayout.authorStyle).
type commitViewStyles struct {
	subject, hash, refs, date, subdued, added, deleted, failed style.TextStyle
	status                                                     map[string]style.TextStyle
	// text is the default text, and paths the colours of file names over it or the subject.
	text  style.TextStyle
	paths theme.PathStyles
}

func newCommitViewStyles(lightBackground bool) commitViewStyles {
	subtext := style.New().SetFg(style.NewRGBColor(color.HEX(config.ForkPaletteSubtext(lightBackground))))
	statuses := map[string]style.TextStyle{}
	// The letters of a folder's list add ? for an untracked file and U for a conflicted one.
	for _, status := range []string{"A", "C", "D", "M", "R", "T", "?", "U"} {
		statuses[status] = presentation.ChangeStatusStyle(status)
	}
	return commitViewStyles{
		subject: style.AttrBold,
		hash:    style.FgYellow,
		refs:    style.FgCyan,
		date:    style.FgBlue,
		subdued: subtext,
		added:   style.FgGreen,
		deleted: style.FgRed,
		failed:  style.FgRed,
		status:  statuses,
		text:    theme.DefaultTextColor,
		paths:   theme.Paths,
	}
}

// commitViewLayout is what the page is laid out with.
type commitViewLayout struct {
	width      int
	wrapLines  bool
	tabWidth   int
	tr         *i18n.TranslationSet
	styles     commitViewStyles
	timeFormat string
	now        time.Time
	// authorStyle returns the colour of an author, as in the Commits list. It is called while the
	// header is laid out, away from the UI thread.
	authorStyle func(name string) style.TextStyle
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

// date returns a date of the commit with its age. The date is in the user's time format, followed
// by the time and the offset that the commit records, unless the format states them already.
func (l commitViewLayout) date(t time.Time) string {
	text := t.Format(l.timeFormat)
	statesClock, statesOffset := timeFormatStates(l.timeFormat)
	if !statesClock {
		text += t.Format(" 15:04:05")
	}
	if !statesOffset {
		text += t.Format(" -0700")
	}
	return fmt.Sprintf(l.tr.CommitViewDate, text, utils.TimeAgo(l.now, t.Unix()))
}

// timeFormatStates reports whether a time format states the time of day, and whether it states the
// offset of the zone. It judges by what the format prints, not by its layout: two times on one day
// and zone that differ in hour, minute and second must print differently, and the same wall clock
// in two zones must print differently too.
func timeFormatStates(format string) (clock bool, offset bool) {
	earlier := time.Date(2026, time.March, 7, 1, 2, 3, 0, time.UTC)
	later := time.Date(2026, time.March, 7, 13, 14, 15, 0, time.UTC)
	clock = earlier.Format(format) != later.Format(format)

	wall := time.Date(2026, time.March, 7, 12, 0, 0, 0, time.FixedZone("", 0))
	shifted := time.Date(2026, time.March, 7, 12, 0, 0, 0, time.FixedZone("", 5*3600+30*60))
	offset = wall.Format(format) != shifted.Format(format)
	return clock, offset
}

// textSpan is a part of a line: text from git or the interface, and its colour, or nil.
type textSpan struct {
	text  string
	style *style.TextStyle
}

// spans returns a line made of the spans as lines to show, as text does, each part in its colour
// on whichever line it lands. Tabs are shown as ^I, so that wrapping changes no character.
func (l commitViewLayout) spans(spans ...textSpan) []string {
	var whole strings.Builder
	for i := range spans {
		spans[i].text = displayPath(spans[i].text)
		whole.WriteString(spans[i].text)
	}
	line := whole.String()
	pieces := []string{line}
	if !l.wrapLines && line != "" {
		pieces, _, _ = utils.WrapViewLinesToWidth(true, false, line, l.width, l.tabWidth)
	}

	// Each piece is a stretch of the line; wrapping drops the spaces between some of them.
	end := 0
	for i, piece := range pieces {
		start := end + strings.Index(line[end:], piece)
		end = start + len(piece)
		var styled strings.Builder
		offset := 0
		for _, span := range spans {
			from, to := max(start, offset), min(end, offset+len(span.text))
			offset += len(span.text)
			switch {
			case from >= to:
			case span.style == nil:
				styled.WriteString(line[from:to])
			default:
				styled.WriteString(span.style.Sprint(line[from:to]))
			}
		}
		pieces[i] = styled.String()
	}
	return pieces
}

// author returns the span of a person's name, in the colour the Commits list gives it.
func (l commitViewLayout) author(name string) textSpan {
	authorStyle := l.authorStyle(name)
	return textSpan{text: name, style: &authorStyle}
}

// messageIndent is what git show puts before the lines of a commit's message.
const messageIndent = "    "

// indented returns text from git as text does, each line indented and in the style, unless nil. The
// lines that are wrapped here have the indent too; those that the view wraps are left to it.
func (l commitViewLayout) indented(text string, s *style.TextStyle) []string {
	l.width = max(l.width-len(messageIndent), 1)
	lines := l.text(text)
	for i, line := range lines {
		if line == "" {
			continue
		}
		if s != nil {
			line = s.Sprint(line)
		}
		lines[i] = messageIndent + line
	}
	return lines
}

// header returns the lines of a commit's header, laid out as git show lays it out.
func (l commitViewLayout) header(h git_commands.CommitHeader) []string {
	label := func(text string) textSpan { return textSpan{text: text, style: &l.styles.subdued} }

	first := []textSpan{label(l.tr.CommitViewCommitLabel), {text: " "}, {text: h.Hash, style: &l.styles.hash}}
	if h.Refs != "" {
		first = append(first, textSpan{text: " "}, textSpan{text: "(" + h.Refs + ")", style: &l.styles.refs})
	}
	lines := l.spans(first...)
	if len(h.Parents) > 1 {
		merge := make([]textSpan, 0, 1+2*len(h.Parents))
		merge = append(merge, label(l.tr.CommitViewMergeLabel))
		for _, parent := range h.Parents {
			merge = append(merge, textSpan{text: " "}, textSpan{text: utils.ShortHash(parent), style: &l.styles.hash})
		}
		lines = append(lines, l.spans(merge...)...)
	}

	// The committer is named when they, or the time of their commit, differ from the author's, as
	// after an amend or a rebase. The offset counts too, since the same instant may be written in
	// another zone.
	_, authorOffset := h.AuthorTime.Zone()
	_, committerOffset := h.CommitterTime.Zone()
	committed := h.CommitterName != h.AuthorName || h.CommitterEmail != h.AuthorEmail ||
		!h.CommitterTime.Equal(h.AuthorTime) || committerOffset != authorOffset

	// The values of the fields start in one column.
	labels := []string{l.tr.CommitViewAuthorLabel, l.tr.CommitViewDateLabel}
	if committed {
		labels = append(labels, l.tr.CommitViewCommitterLabel)
	}
	column := 0
	for _, text := range labels {
		column = max(column, uniseg.StringWidth(text)+1)
	}
	field := func(name string, values ...textSpan) {
		padding := textSpan{text: strings.Repeat(" ", column-uniseg.StringWidth(name))}
		lines = append(lines, l.spans(append([]textSpan{label(name), padding}, values...)...)...)
	}
	field(l.tr.CommitViewAuthorLabel,
		l.author(h.AuthorName),
		textSpan{text: " "},
		textSpan{text: "<" + h.AuthorEmail + ">", style: &l.styles.subdued})
	if committed {
		field(l.tr.CommitViewCommitterLabel,
			l.author(h.CommitterName),
			textSpan{text: " "},
			textSpan{text: "<" + h.CommitterEmail + ">", style: &l.styles.subdued},
			textSpan{text: ", "},
			textSpan{text: l.date(h.CommitterTime), style: &l.styles.date})
	}
	field(l.tr.CommitViewDateLabel, textSpan{text: l.date(h.AuthorTime), style: &l.styles.date})

	lines = append(lines, "")
	lines = append(lines, l.indented(h.Subject, &l.styles.subject)...)
	if h.Body != "" {
		lines = append(lines, "")
		lines = append(lines, l.indented(h.Body, nil)...)
	}
	if h.Notes != "" {
		lines = append(lines, "", l.styles.subdued.Sprint(l.tr.CommitViewNotes))
		lines = append(lines, l.indented(h.Notes, nil)...)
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

// fileNames returns the names of a file in width columns, with renameArrow between them: its
// path, or both paths of a rename, the old one first.
func fileNames(file git_commands.ChangedFile, width int) []string {
	path := displayPath(file.Path)
	if file.OldPath == file.Path {
		return []string{shortenLeft(path, width)}
	}
	old := displayPath(file.OldPath)
	room := width - uniseg.StringWidth(renameArrow)
	oldWidth, newWidth := uniseg.StringWidth(old), uniseg.StringWidth(path)
	if oldWidth+newWidth > room {
		// Each name has half, and what the other leaves of its half.
		newWidth = min(newWidth, max(room-min(oldWidth, room/2), 1))
		oldWidth = max(room-newWidth, 1)
	}
	return []string{shortenLeft(old, oldWidth), shortenLeft(path, newWidth)}
}

// styledFileName returns the names of a file in width columns as they read, and in the colours
// of paths over base, which the arrow of a rename has too.
func (l commitViewLayout) styledFileName(file git_commands.ChangedFile, width int, base style.TextStyle) (string, string) {
	stylePath := l.styles.paths.File
	if isSubmoduleChange(file) {
		stylePath = l.styles.paths.Folder
	}
	names := fileNames(file, width)
	styled := make([]string, len(names))
	for i, name := range names {
		styled[i] = stylePath(name, base)
	}
	return strings.Join(names, renameArrow), strings.Join(styled, base.Sprint(renameArrow))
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
		plain, name := l.styledFileName(f, nameWidth, l.styles.text)
		padding := strings.Repeat(" ", max(nameWidth-uniseg.StringWidth(plain), 0))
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
	plain, name := l.styledFileName(file, max(l.width-2, 1), l.styles.subject)
	line := record + l.styles.status[file.Status].Sprint(file.Status) + " " + name
	if rule := l.width - uniseg.StringWidth(plain) - 3; rule > 0 {
		line += " " + l.styles.subdued.Sprint(strings.Repeat("─", rule))
	}
	return line
}

// note returns the line that stands for a diff that is not shown.
func (l commitViewLayout) note(text string) string {
	return l.styles.subdued.Sprint("  " + text)
}
