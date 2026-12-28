package theme

import (
	"os"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
)

// PathStyles are the colours of paths and file names. Only the last part of a path is coloured,
// as a file or a folder, and a file's extension has the colour of its kind.
//
// A PathStyles is never changed once built, so a caller may copy it on the UI thread and use the
// copy on another goroutine while the theme changes.
type PathStyles struct {
	file   style.TextStyle
	folder style.TextStyle
	// extensions is indexed by FileKind. It is an array so that a copy shares nothing that
	// could be written to.
	extensions [fileKindCount]style.TextStyle
}

// Paths are the current theme's path styles. UpdateBasicColors replaces them; until then they
// are those of a dark background.
var Paths = NewPathStyles(false)

// NewPathStyles returns the path styles for a background.
func NewPathStyles(lightBackground bool) PathStyles {
	rgb := func(hex string) style.TextStyle {
		return style.New().SetFg(style.NewRGBColor(color.HEX(hex)))
	}
	file := rgb(config.ForkPathFile(lightBackground))

	return PathStyles{
		file:   file,
		folder: rgb(config.ForkPathFolder(lightBackground)),
		extensions: [fileKindCount]style.TextStyle{
			FileKindOther:     file,
			FileKindScript:    rgb(config.ForkPathScript(lightBackground)),
			FileKindCode:      rgb(config.ForkPathCode(lightBackground)),
			FileKindProject:   rgb(config.ForkPathProject(lightBackground)),
			FileKindText:      rgb(config.ForkPathText(lightBackground)),
			FileKindDocument:  rgb(config.ForkPathDocument(lightBackground)),
			FileKindData:      rgb(config.ForkPathData(lightBackground)),
			FileKindMedia:     rgb(config.ForkPathMedia(lightBackground)),
			FileKindArchive:   rgb(config.ForkPathArchive(lightBackground)),
			FileKindGenerated: rgb(config.ForkPathGenerated(lightBackground)),
		},
	}
}

// File styles the path of a file. base is the style of the text around it, which the folders
// keep; the last part takes its colour over base, so that base's bold and the like survive. A
// path that ends in a separator can only be a folder's, and is styled as one.
func (p PathStyles) File(path string, base style.TextStyle) string {
	if path != "" && os.IsPathSeparator(path[len(path)-1]) {
		return p.Folder(path, base)
	}

	folders, name := splitLastPart(path)
	if name == "" {
		return ""
	}

	extension := ExtensionOf(name)
	result := styleRun(folders, base) + styleRun(name[:len(name)-len(extension)], base.MergeStyle(p.file))
	if extension != "" {
		result += styleRun(extension, base.MergeStyle(p.extensions[FileKindOf(extension)]))
	}
	return result
}

// Folder styles the path of a folder, as File does a file's. A folder has no extension.
func (p PathStyles) Folder(path string, base style.TextStyle) string {
	folders, name := splitLastPart(path)
	return styleRun(folders, base) + styleRun(name, base.MergeStyle(p.folder))
}

// styleRun styles text, leaving out the escape codes when there is nothing to style.
func styleRun(text string, textStyle style.TextStyle) string {
	if text == "" {
		return ""
	}
	return textStyle.Sprint(text)
}

// splitLastPart splits a path before its last part. Separators that end the path belong to that
// part, so "pkg/" and "/" have no folders before it.
func splitLastPart(path string) (string, string) {
	end := len(path)
	for end > 0 && os.IsPathSeparator(path[end-1]) {
		end--
	}
	start := end
	for start > 0 && !os.IsPathSeparator(path[start-1]) {
		start--
	}
	return path[:start], path[start:]
}
