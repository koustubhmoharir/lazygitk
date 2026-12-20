package mergeview

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/rivo/uniseg"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
)

// Review presents the files in a historical merge review.
type Review struct {
	set              *mergegit.ReviewSet
	filter           int
	pattern          string
	editing          bool
	draft            []rune
	cursor           int
	selected, offset int
	rows             []string
}

func NewReview(set *mergegit.ReviewSet) *Review { return &Review{set: set} }

func cleanReview(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}

func (r *Review) files() []mergegit.Entry {
	g, err := filetree.CompileGlob(r.pattern)
	if err != nil {
		return nil
	}
	var result []mergegit.Entry
	if r.set == nil {
		return result
	}
	for _, f := range r.set.Files {
		ok := []bool{true, f.Both, f.Novel, f.Since, f.Remerge}[r.filter]
		if ok && (g == nil || g.Matches(f.Path)) {
			result = append(result, f)
		}
	}
	return result
}

func (r *Review) Draw(width, height int) string {
	if width <= 0 || height <= 0 {
		r.rows = nil
		return ""
	}
	var lines []string
	if r.set != nil {
		for i, v := range r.set.Versions {
			hash := v.Hash
			if len(hash) > 8 {
				hash = hash[:8]
			}
			subject := strings.Split(v.Details, "\n")
			s := ""
			if len(subject) > 1 {
				s = subject[1]
			}
			lines = append(lines, fmt.Sprintf("%s %s %s %s", []string{"B", "J", "K", "F"}[i], cleanReview(hash), cleanReview(v.Branch), cleanReview(s)))
		}
	}
	names := []string{"All", "Both", "Novel", "Since", "Remerge"}
	glob := cleanReview(r.pattern)
	if r.editing {
		glob = cleanReview(string(r.draft[:r.cursor])) + "▏" + cleanReview(string(r.draft[r.cursor:]))
	}
	lines = append(lines, fmt.Sprintf("Filter: %s (Tab)  Glob: %s (/)  J K F", names[r.filter], glob))
	files := r.files()
	if r.selected >= len(files) {
		r.selected = len(files) - 1
	}
	if r.selected < 0 {
		r.selected = 0
	}
	available := height - len(lines)
	if available < 0 {
		available = 0
	}
	if r.selected < r.offset {
		r.offset = r.selected
	}
	if available > 0 && r.selected >= r.offset+available {
		r.offset = r.selected - available + 1
	}
	if r.offset > len(files) {
		r.offset = len(files)
	}
	r.rows = make([]string, height)
	for i := r.offset; i < len(files) && i < r.offset+available; i++ {
		f := files[i]
		marker := "  "
		if i == r.selected {
			marker = "> "
		}
		row := len(lines)
		lines = append(lines, marker+cleanReview(f.Status)+" "+cleanReview(f.Path))
		if row < height {
			r.rows[row] = f.Path
		}
	}
	if len(files) == 0 && available > 0 {
		lines = append(lines, "  No matching files")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	for i, s := range lines {
		g := uniseg.NewGraphemes(s)
		var out strings.Builder
		used := 0
		for g.Next() {
			cluster := g.Str()
			n := uniseg.StringWidth(cluster)
			if used+n > width {
				break
			}
			out.WriteString(cluster)
			used += n
		}
		lines[i] = out.String()
	}
	return strings.Join(lines, "\n")
}

func (r *Review) Key(key gocui.Key) (string, bool, error) {
	if r.editing {
		if key.Mod()&(gocui.ModCtrl|gocui.ModAlt) != 0 {
			return "", false, nil
		}
		switch key.KeyName() {
		case gocui.KeyEsc:
			r.editing = false
		case gocui.KeyEnter:
			pattern := string(r.draft)
			_, err := filetree.CompileGlob(pattern)
			if err != nil {
				return "", false, err
			}
			r.pattern = pattern
			r.editing = false
			r.selected, r.offset = 0, 0
		case gocui.KeyBackspace:
			if r.cursor > 0 {
				r.draft = append(r.draft[:r.cursor-1], r.draft[r.cursor:]...)
				r.cursor--
			}
		case gocui.KeyDelete:
			if r.cursor < len(r.draft) {
				r.draft = append(r.draft[:r.cursor], r.draft[r.cursor+1:]...)
			}
		case gocui.KeyArrowLeft:
			if r.cursor > 0 {
				r.cursor--
			}
		case gocui.KeyArrowRight:
			if r.cursor < len(r.draft) {
				r.cursor++
			}
		case gocui.KeyHome:
			r.cursor = 0
		case gocui.KeyEnd:
			r.cursor = len(r.draft)
		default:
			r.insert(key.Str())
		}
		return "", false, nil
	}
	if key.Mod() != 0 {
		return "", false, nil
	}
	switch key.KeyName() {
	case gocui.KeyEsc:
		return "", true, nil
	case gocui.KeyEnter:
		f := r.files()
		if r.selected < len(f) {
			return f[r.selected].Path, false, nil
		}
	case gocui.KeyArrowUp:
		r.selected--
	case gocui.KeyArrowDown:
		r.selected++
	case gocui.KeyTab:
		r.filter = (r.filter + 1) % 5
		r.selected = 0
		r.offset = 0
	default: // Printable navigation keys below.
	}
	switch key.Str() {
	case "j":
		r.selected++
	case "k":
		r.selected--
	case "/":
		r.editing = true
		r.draft = []rune(r.pattern)
		r.cursor = len(r.draft)
	}
	f := r.files()
	if r.selected >= len(f) {
		r.selected = len(f) - 1
	}
	if r.selected < 0 {
		r.selected = 0
	}
	return "", false, nil
}

func (r *Review) insert(text string) {
	var chars []rune
	for _, ch := range text {
		if unicode.IsPrint(ch) {
			chars = append(chars, ch)
		}
	}
	tail := append([]rune(nil), r.draft[r.cursor:]...)
	r.draft = append(r.draft[:r.cursor], chars...)
	r.draft = append(r.draft, tail...)
	r.cursor += len(chars)
}

func (r *Review) Paste(text string) {
	if r.editing {
		r.insert(text)
	}
}

func (r *Review) Click(y int) string {
	if y >= 0 && y < len(r.rows) {
		return r.rows[y]
	}
	return ""
}
