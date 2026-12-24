package gocui

import (
	"fmt"
	"path"
	"strings"

	"github.com/rivo/uniseg"
)

// diffHeaderPart uses view-relative screen columns, shared by painting and hit testing.
type diffHeaderPart struct {
	text       string
	start, tab int
	// isTitle marks the title of a view without tabs, which isn't a tab to click on.
	isTitle bool
}

func clipHeader(s string, width int) string {
	var b strings.Builder
	for _, r := range s {
		w := uniseg.StringWidth(string(r))
		if w > width {
			break
		}
		b.WriteRune(r)
		width -= w
	}
	return b.String()
}

func (v *View) diffHeaderLayout() []diffHeaderPart {
	width := max(0, v.x1-v.x0-3)
	parts := []diffHeaderPart{}
	pos := 2
	add := func(s string, tab int) {
		if s == "" {
			return
		}
		s = clipHeader(s, width)
		if s == "" {
			return
		}
		parts = append(parts, diffHeaderPart{text: s, start: pos, tab: tab})
		n := uniseg.StringWidth(s)
		pos += n
		width -= n
	}
	prefix := v.TitlePrefix
	if prefix != "" {
		if len(v.FrameRunes) > 0 {
			prefix += string(v.FrameRunes[0])
		} else {
			prefix += "─"
		}
		add(prefix, -1)
	}
	active := v.Title
	if len(v.Tabs) > 0 && v.TabIndex >= 0 && v.TabIndex < len(v.Tabs) {
		active = v.Tabs[v.TabIndex]
	}
	// Reserve the comparison first, then show as much of the path as fits.
	if len(v.Tabs) > 1 {
		active = fmt.Sprintf("%d/%d %s", v.TabIndex+1, len(v.Tabs), active)
	}
	reserve := min(width, uniseg.StringWidth(active)+3)
	all := strings.Join(v.Tabs, " - ")
	if len(v.Tabs) > 0 && uniseg.StringWidth(path.Base(v.HeaderPath))+3+uniseg.StringWidth(all) <= width {
		reserve = uniseg.StringWidth(all) + 3
	}
	pathWidth := max(0, width-reserve)
	name := path.Base(v.HeaderPath)
	display := v.HeaderPath
	if uniseg.StringWidth(display) > pathWidth {
		if name != v.HeaderPath && pathWidth > uniseg.StringWidth(name)+2 {
			display = "…/" + name
		} else {
			display = name
		}
	}
	add(clipHeader(display, pathWidth), -1)
	if len(parts) > 0 && width > 0 {
		add(" - ", -1)
	}
	if len(v.Tabs) == 0 {
		before := len(parts)
		add(active, -1)
		if len(parts) > before {
			parts[before].isTitle = true
		}
		return parts
	}
	if uniseg.StringWidth(all) <= width {
		for i, t := range v.Tabs {
			if i > 0 {
				add(" - ", -1)
			}
			add(t, i)
		}
	} else {
		add(active, v.TabIndex)
	}
	return parts
}

func (g *Gui) drawDiffHeader(v *View, fg, bg Attribute) {
	for _, part := range v.diffHeaderLayout() {
		f, b := fg, bg
		if part.tab >= 0 && v == g.currentView {
			f, b = v.FgColor, v.BgColor
		}
		isActive := part.tab >= 0 && part.tab == v.TabIndex || part.isTitle && !v.IsPopup
		if isActive && g.IsFocused() {
			f = g.SelTabFgColor
			if v != g.currentView {
				f &= ^AttrBold
			}
		}
		x := v.x0 + part.start
		for _, r := range part.text {
			if x >= 0 && x < g.maxX {
				g.SetRune(x, v.y0, r, f, b)
			}
			x += uniseg.StringWidth(string(r))
		}
	}
}
