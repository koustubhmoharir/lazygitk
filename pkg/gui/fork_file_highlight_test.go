package gui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripAnsi(s string) string {
	return ansiEscape.ReplaceAllString(s, "")
}

var darkTrueColor = fileHighlightAppearance{lightBackground: false, trueColor: true}

// highlightFileContent returns the file's content as the view shows it once its colours are there, with the
// line break at its end that the content has.
func highlightFileContent(path string, content []byte, appearance fileHighlightAppearance) string {
	text := finalText(newFileContentRows(path, content, appearance, testWork))
	if strings.HasSuffix(string(content), "\n") {
		text += "\n"
	}
	return text
}

func TestHighlightFileContentColoursGoAndNumbersLines(t *testing.T) {
	out := highlightFileContent("main.go", []byte("package main\n\nfunc main() {}\n"), darkTrueColor)

	assert.Contains(t, out, "\x1b[38;2;", "24-bit colour escapes for true colour")
	assert.Equal(t, "1 package main\n2 \n3 func main() {}\n", stripAnsi(out))
}

func TestHighlightFileContentFindsTheLanguageFromAPathInADirectory(t *testing.T) {
	out := highlightFileContent("pkg/gui/main.go", []byte("package main\n"), darkTrueColor)

	assert.Contains(t, out, "\x1b[38;2;")
}

func TestHighlightFileContentUses256ColoursWithoutTrueColour(t *testing.T) {
	out := highlightFileContent("main.go", []byte("package main\n"), fileHighlightAppearance{trueColor: false})

	assert.Contains(t, out, "\x1b[38;5;")
	assert.NotContains(t, out, "\x1b[38;2;")
	assert.Equal(t, "1 package main\n", stripAnsi(out))
}

func TestHighlightFileContentUsesTheLightStyleOnALightBackground(t *testing.T) {
	dark := highlightFileContent("main.go", []byte("package main\n"), darkTrueColor)
	light := highlightFileContent("main.go", []byte("package main\n"), fileHighlightAppearance{lightBackground: true, trueColor: true})

	assert.NotEqual(t, dark, light)
	assert.Equal(t, stripAnsi(dark), stripAnsi(light))
}

func TestHighlightFileContentNumbersLinesToTheWidthOfTheLargestNumber(t *testing.T) {
	content := strings.Repeat("x\n", 12)
	out := highlightFileContent("notes.unknownext", []byte(content), darkTrueColor)

	lines := strings.Split(stripAnsi(out), "\n")
	assert.Equal(t, " 1 x", lines[0])
	assert.Equal(t, " 9 x", lines[8])
	assert.Equal(t, "10 x", lines[9])
	assert.Equal(t, "12 x", lines[11])
	assert.Equal(t, "", lines[12])
}

func TestHighlightFileContentOfAnUnknownTypeIsNumberedPlainText(t *testing.T) {
	out := highlightFileContent("notes.unknownext", []byte("alpha\nbeta\n"), darkTrueColor)

	assert.Equal(t, "1 alpha\n2 beta\n", stripAnsi(out))
	// Only the numbers are coloured: after the number and its space, the text has no escapes.
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		_, text, found := strings.Cut(line, " ")
		assert.True(t, found)
		assert.NotContains(t, text, "\x1b")
	}
}

func TestHighlightFileContentWithoutTrailingNewlineKeepsItsLines(t *testing.T) {
	out := highlightFileContent("main.go", []byte("package main\nfunc main() {}"), darkTrueColor)

	assert.Equal(t, "1 package main\n2 func main() {}", stripAnsi(out))
}

func TestHighlightFileContentKeepsCRLFLinesWhole(t *testing.T) {
	out := highlightFileContent("main.go", []byte("package main\r\n\r\nfunc main() {}\r\n"), darkTrueColor)

	assert.NotContains(t, out, "\r")
	assert.Equal(t, "1 package main\n2 \n3 func main() {}\n", stripAnsi(out))
}

func TestHighlightFileContentKeepsALineOfAMultiLineTokenWhole(t *testing.T) {
	out := highlightFileContent("main.go", []byte("/* one\ntwo */\nvar x = 1\n"), darkTrueColor)

	assert.Equal(t, "1 /* one\n2 two */\n3 var x = 1\n", stripAnsi(out))
	assert.Equal(t, 3, strings.Count(out, "\n"))
}

func TestHighlightFileContentOfEmptyAndBlankFiles(t *testing.T) {
	assert.Equal(t, "", highlightFileContent("main.go", []byte(""), darkTrueColor))
	assert.Equal(t, "1 \n", stripAnsi(highlightFileContent("main.go", []byte("\n"), darkTrueColor)))
}

// A comment that spans many lines has its colour on each of them, also more than a megabyte into the file.
func TestFileContentHighlightsALargeFile(t *testing.T) {
	const line = "some words of a comment"
	code := strings.Join(sourceLines(2*mediumFileLines), "\n") + "\n"
	assert.Greater(t, len(code), 1<<20)
	comment := "/*\n" + strings.Repeat(line+"\n", 1000) + "*/\n"
	rows := newFileContentRows("a.go", []byte(code+comment), darkTrueColor, testWork)
	rows.wait(rows.count, nil)
	want := strings.Split(highlightFileContent("a.go", []byte("/*\n"+line+"\n*/\n"), darkTrueColor), "\n")[1]
	want = want[strings.Index(want, "\x1b[0m"):]
	for _, i := range []int{1, 500, 1000} {
		got := rows.line(2*mediumFileLines + i)
		assert.Contains(t, got, line)
		assert.Equal(t, want, got[strings.Index(got, "\x1b[0m"):])
	}
}
