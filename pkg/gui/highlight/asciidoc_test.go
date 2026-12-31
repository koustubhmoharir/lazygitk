package highlight

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/stretchr/testify/assert"
)

// run is a run of a line's text of one type.
type run struct {
	text string
	typ  chroma.TokenType
}

// asciidocLines returns the runs of each line of the text, and checks that they spell out the lines.
func asciidocLines(t *testing.T, text string) [][]run {
	t.Helper()
	lines := strings.Split(text, "\n")
	var result [][]run
	complete := ForFile("a.adoc", "", nil).Tokenise([]rune(text), len(lines), never, func(b Batch) bool {
		for i, tokens := range b.Lines {
			line := lines[b.First+i]
			var runs []run
			pos := 0
			for _, token := range tokens {
				runs = append(runs, run{line[pos : pos+int(token.Len)], token.Type()})
				pos += int(token.Len)
			}
			assert.Equal(t, len(line), pos, "tokens of line %q", line)
			result = append(result, runs)
		}
		return true
	})
	assert.True(t, complete)
	assert.Len(t, result, len(lines))
	return result
}

// check asserts the runs of a line, which is the whole text.
func check(t *testing.T, line string, want ...run) {
	t.Helper()
	got := asciidocLines(t, line)
	if assert.Len(t, got, 1, "%q", line) {
		assert.Equal(t, want, got[0], "%q", line)
	}
}

// checkLines asserts the runs of each line of a text.
func checkLines(t *testing.T, text string, want ...[]run) {
	t.Helper()
	got := asciidocLines(t, text)
	if assert.Len(t, got, len(want), "%q", text) {
		for i := range want {
			assert.Equal(t, want[i], got[i], "line %d of %q", i+1, text)
		}
	}
}

func plain(text string) run { return run{text, chroma.Text} }

// r is a run of a type, by the name the test gives it.
func r(text string, typ chroma.TokenType) run { return run{text, typ} }

func TestAsciidocIsRegistered(t *testing.T) {
	for _, path := range []string{"a.adoc", "b.asciidoc", "c.asc", "dir/d.adoc"} {
		lexer := lexers.Match(path)
		if assert.NotNil(t, lexer, path) {
			assert.Equal(t, "AsciiDoc", lexer.Config().Name, path)
		}
	}
	assert.Same(t, lexers.Get("adoc"), lexers.Get("asciidoc"))
}

// A line tokenised on its own gives its own tokens, which spell it out.
func TestAsciidocTokeniseLine(t *testing.T) {
	lexer := ForFile("a.adoc", "", nil)
	for _, line := range []string{"== Title *a*\r\n", "[source,go]\r\n", "*a b", "x |===\r\n"} {
		tokens := lexer.TokeniseLine(line)
		length := 0
		for _, token := range tokens {
			length += int(token.Len)
		}
		assert.Equal(t, len(strings.TrimSuffix(line, "\n")), length, "%q", line)
	}
	tokens := lexer.TokeniseLine("== Title\n")
	if assert.NotEmpty(t, tokens) {
		assert.Equal(t, chroma.GenericSubheading, tokens[0].Type())
	}
}

// The machine runs this lexer's rules, not chroma's own loop.
func TestAsciidocRunsOnTheMachine(t *testing.T) {
	assert.NotNil(t, ForLexer(asciidocLexer).machine())
	assert.Nil(t, ForLexer(asciidocLexer).skip)
}

func TestAsciidocSectionTitles(t *testing.T) {
	check(t, "= Title", r("= Title", chroma.GenericHeading))
	check(t, "# Title", r("# Title", chroma.GenericHeading))
	for _, line := range []string{"== Title", "=== Title", "==== Title", "===== Title", "====== Title", "## Title", "###### Title"} {
		check(t, line, r(line, chroma.GenericSubheading))
	}
	check(t, "== A *bold* `title`", r("== A *bold* `title`", chroma.GenericSubheading))
	for _, line := range []string{"=Title", "======= Title", " == Title", "a == b", "== ", "=", "#"} {
		check(t, line, plain(line))
	}
}

func TestAsciidocBlockTitles(t *testing.T) {
	check(t, ".Title of a block", r(".Title of a block", chroma.GenericStrong))
	check(t, "..hidden file", r("..hidden file", chroma.GenericStrong))
	check(t, "...etc", plain("...etc"))
	check(t, "see .NET", plain("see .NET"))
}

func TestAsciidocAttributeEntries(t *testing.T) {
	check(t, ":toc:", r(":toc:", chroma.NameAttribute))
	check(t, ":!sectids:", r(":!sectids:", chroma.NameAttribute))
	check(t, ":name!: x", r(":name!:", chroma.NameAttribute), r(" x", chroma.LiteralString))
	check(t, ":source-highlighter: rouge_x *y*",
		r(":source-highlighter:", chroma.NameAttribute), r(" rouge_x *y*", chroma.LiteralString))
	check(t, ":url: http://a.org/ {v}",
		r(":url:", chroma.NameAttribute), r(" ", chroma.LiteralString), r("http://a.org/", chroma.NameTag),
		r(" ", chroma.LiteralString), r("{v}", chroma.NameVariable))
	check(t, ":no space", plain(":no space"))
	check(t, "a :b: c", plain("a :b: c"))
}

func TestAsciidocBlockAttributeLines(t *testing.T) {
	for _, line := range []string{
		"[source,csharp]", `[cols="1,3",options="header"]`, "[.role]", "[#id]", "[NOTE]", "[]", "[[anchor]]", "[[anchor,Reference text]]",
	} {
		check(t, line, r(line, chroma.NameDecorator))
	}
	check(t, "[1] and more", plain("[1] and more"))
	check(t, "an [x]", plain("an [x]"))
}

func TestAsciidocComments(t *testing.T) {
	check(t, "// a *b* c", r("// a *b* c", chroma.CommentSingle))
	check(t, "//", r("//", chroma.CommentSingle))
	check(t, "/// not", plain("/// not"))
	check(t, "a // not", plain("a // not"))
	// A comment block of five slashes is not closed by four.
	checkLines(t, "/////\n////\n/////\nx",
		[]run{r("/////", chroma.CommentMultiline)},
		[]run{r("////", chroma.CommentMultiline)},
		[]run{r("/////", chroma.CommentMultiline)},
		[]run{plain("x")})
}

// Listing, literal and passthrough blocks hold text, with no markup in it, between their delimiters.
func TestAsciidocVerbatimBlocks(t *testing.T) {
	const content = "== x *a* _b_ {c} <<d>> // e"
	for _, delimiter := range []string{"----", "....", "++++"} {
		checkLines(t, delimiter+"\n"+content+"\n\n* f\n"+delimiter+"\n*g*",
			[]run{r(delimiter, chroma.String)},
			[]run{plain(content)},
			nil,
			[]run{plain("* f")},
			[]run{r(delimiter, chroma.String)},
			[]run{r("*g*", chroma.GenericStrong)})
	}
}

// A block is closed only by a line of the same characters and the same length.
func TestAsciidocBlockClosesAtItsOwnLength(t *testing.T) {
	for _, tc := range []struct {
		char          string
		length, other int
	}{{"-", 4, 5}, {".", 5, 4}, {"+", 6, 4}, {"-", 5, 6}, {"-", 7, 9}, {"-", 9, 7}} {
		delimiter := strings.Repeat(tc.char, tc.length)
		inner := strings.Repeat(tc.char, tc.other)
		checkLines(t, delimiter+"\n"+inner+"\nx\n"+delimiter+"\n*g*",
			[]run{r(delimiter, chroma.String)},
			[]run{plain(inner)},
			[]run{plain("x")},
			[]run{r(delimiter, chroma.String)},
			[]run{r("*g*", chroma.GenericStrong)})
	}
}

// A block of seven or more dashes is closed only by a line of the same seven or more: a line of another length is text.
func TestAsciidocLongDelimiterNeedsItsOwnLength(t *testing.T) {
	checkLines(t, "-------\n----\n---------\n*g*",
		[]run{r("-------", chroma.String)},
		[]run{plain("----")},
		[]run{plain("---------")},
		[]run{plain("*g*")})
}

func TestAsciidocFencedBlocks(t *testing.T) {
	checkLines(t, "```ruby\nputs *a*\n```\n`b`",
		[]run{r("```ruby", chroma.String)},
		// The content is Ruby, as chroma's Ruby lexer gives it.
		chromaLine(t, "ruby", "puts *a*"),
		[]run{r("```", chroma.String)},
		[]run{r("`b`", chroma.LiteralStringBacktick)})
	// A fence of four backticks is no fence.
	check(t, "````", plain("````"))
	// An unknown language is text, and loses nothing.
	checkLines(t, "```nope\nputs *a*\n```",
		[]run{r("```nope", chroma.String)},
		[]run{plain("puts *a*")},
		[]run{r("```", chroma.String)})
}

// chromaLine returns the runs of a line that chroma's lexer of the language gives it, with runs of one type merged.
func chromaLine(t *testing.T, language, line string) []run {
	t.Helper()
	lexer := lexers.Get(language)
	if !assert.NotNil(t, lexer, language) {
		return nil
	}
	tokens, err := lexer.Tokenise(nil, line+"\n")
	assert.NoError(t, err)
	var runs []run
	for token := tokens(); token != chroma.EOF; token = tokens() {
		if token.Value == "\n" {
			continue
		}
		runs = appendRun(runs, run{token.Value, token.Type})
	}
	return runs
}

// appendRun adds a run to the runs of a line, as the highlighter does: a run of the type of the last one is part of it.
func appendRun(runs []run, next run) []run {
	if n := len(runs); n > 0 && runs[n-1].typ == next.typ {
		runs[n-1].text += next.text
		return runs
	}
	return append(runs, next)
}

// The content of a listing block after [source,LANG] is LANG, with attribute and title lines between the two.
func TestAsciidocSourceLanguage(t *testing.T) {
	for _, attributes := range []string{
		"[source,nope]", "[source%linenums,nope]", "[,nope]", "[source, nope]",
	} {
		checkLines(t, attributes+"\n----\nputs *a*\n----\n*b*",
			[]run{r(attributes, chroma.NameDecorator)},
			[]run{r("----", chroma.String)},
			[]run{plain("puts *a*")},
			[]run{r("----", chroma.String)},
			[]run{r("*b*", chroma.GenericStrong)})
	}
	checkLines(t, "[source,nope]\n.Title\n[#id]\n....\n*x*\n....",
		[]run{r("[source,nope]", chroma.NameDecorator)},
		[]run{r(".Title", chroma.GenericStrong)},
		[]run{r("[#id]", chroma.NameDecorator)},
		[]run{r("....", chroma.String)},
		[]run{plain("*x*")},
		[]run{r("....", chroma.String)})
	// The language is only a name for chroma's lexer: a block of the same name is highlighted as that language.
	checkLines(t, "[source,go]\n----\nx\n----",
		[]run{r("[source,go]", chroma.NameDecorator)},
		[]run{r("----", chroma.String)},
		chromaLine(t, "go", "x"),
		[]run{r("----", chroma.String)})
}

func TestAsciidocUnclosedBlocksRunToTheEnd(t *testing.T) {
	for _, delimiter := range []string{"----", "....", "++++", "```"} {
		text := delimiter + "\n*a*\n== b"
		checkLines(t, text,
			[]run{r(delimiter, chroma.String)},
			[]run{plain("*a*")},
			[]run{plain("== b")})
	}
}

// Example, sidebar, quote and open blocks hold AsciiDoc: only their delimiter lines are coloured as delimiters.
func TestAsciidocContainerBlocks(t *testing.T) {
	for _, delimiter := range []string{"====", "=====", "****", "____", "--"} {
		checkLines(t, delimiter+"\n*a*\n"+delimiter,
			[]run{r(delimiter, chroma.String)},
			[]run{r("*a*", chroma.GenericStrong)},
			[]run{r(delimiter, chroma.String)})
	}
	// A line of = that has text after it is a heading, not a delimiter.
	checkLines(t, "====\n==== text\n====",
		[]run{r("====", chroma.String)},
		[]run{r("==== text", chroma.GenericSubheading)},
		[]run{r("====", chroma.String)})
}

func TestAsciidocTables(t *testing.T) {
	checkLines(t, "a | b\n|===\n|*c* |d\\|e\n2+|f\n|===\ng | h\n|===\n|===\n|i",
		[]run{plain("a | b")},
		[]run{r("|===", chroma.Keyword)},
		[]run{r("|", chroma.Keyword), r("*c*", chroma.GenericStrong), plain(" "), r("|", chroma.Keyword), plain("d\\|e")},
		[]run{r("2+|", chroma.Keyword), plain("f")},
		[]run{r("|===", chroma.Keyword)},
		[]run{plain("g | h")},
		[]run{r("|===", chroma.Keyword)},
		[]run{r("|===", chroma.Keyword)},
		[]run{plain("|i")})
	// A cell with a block in it: the block is verbatim, and the table closes at its own delimiter.
	checkLines(t, "|===\na|\n----\n|x\n----\n|===\n|y",
		[]run{r("|===", chroma.Keyword)},
		[]run{r("a|", chroma.Keyword)},
		[]run{r("----", chroma.String)},
		[]run{plain("|x")},
		[]run{r("----", chroma.String)},
		[]run{r("|===", chroma.Keyword)},
		[]run{plain("|y")})
	// The other table delimiters.
	for _, delimiter := range []string{",===", ":===", "!==="} {
		checkLines(t, delimiter+"\nx\n"+delimiter, []run{r(delimiter, chroma.Keyword)}, []run{plain("x")}, []run{r(delimiter, chroma.Keyword)})
	}
	// An escaped bar is text, and a table with no closing line runs to the end.
	checkLines(t, "|===\na\\|b", []run{r("|===", chroma.Keyword)}, []run{plain("a\\|b")})
}

func TestAsciidocListMarkers(t *testing.T) {
	for _, tc := range []struct{ line, marker string }{
		{"* item", "*"}, {"*** item", "***"}, {"- item", "-"}, {". item", "."}, {".. item", ".."},
		{"12. item", "12."}, {"a. item", "a."}, {"<1> item", "<1>"}, {"<.> item", "<.>"},
	} {
		check(t, tc.line, r(tc.marker, chroma.Keyword), plain(tc.line[len(tc.marker):]))
	}
	check(t, "  ** *a*", plain("  "), r("**", chroma.Keyword), plain(" "), r("*a*", chroma.GenericStrong))
	check(t, "* a * b", r("*", chroma.Keyword), plain(" a * b"))
	check(t, "* [x] done", r("*", chroma.Keyword), plain(" "), r("[x]", chroma.Keyword), plain(" done"))
	check(t, "- [ ] todo", r("-", chroma.Keyword), plain(" "), r("[ ]", chroma.Keyword), plain(" todo"))
	check(t, "1. [*] star", r("1.", chroma.Keyword), plain(" "), r("[*]", chroma.Keyword), plain(" star"))
	for _, line := range []string{"1.5 times", "-x", "a - b"} {
		check(t, line, plain(line))
	}
}

func TestAsciidocDescriptionLists(t *testing.T) {
	check(t, "term:: text", r("term", chroma.NameTag), r("::", chroma.Keyword), plain(" text"))
	check(t, "A longer term:::", r("A longer term", chroma.NameTag), r(":::", chroma.Keyword))
	check(t, "t;; text", r("t", chroma.NameTag), r(";;", chroma.Keyword), plain(" text"))
	check(t, "std::vector", plain("std::vector"))
}

func TestAsciidocAdmonitions(t *testing.T) {
	for _, label := range []string{"NOTE", "TIP", "IMPORTANT", "WARNING", "CAUTION"} {
		check(t, label+": *a*", r(label+":", chroma.Keyword), plain(" "), r("*a*", chroma.GenericStrong))
		check(t, "a "+label+": b", plain("a "+label+": b"))
	}
	// Only at the start of a paragraph: after a line of text it is text.
	checkLines(t, "x\nNOTE: y", []run{plain("x")}, []run{plain("NOTE: y")})
	checkLines(t, "x\n\nNOTE: y", []run{plain("x")}, nil, []run{r("NOTE:", chroma.Keyword), plain(" y")})
}

func TestAsciidocBlockMacros(t *testing.T) {
	check(t, "include::a/b_c_.adoc[leveloffset=+1]",
		r("include::", chroma.Keyword), r("a/b_c_.adoc", chroma.NameTag), plain("["), r("leveloffset=+1", chroma.NameAttribute), plain("]"))
	check(t, "ifdef::env[]", r("ifdef::", chroma.Keyword), r("env", chroma.NameTag), plain("[]"))
	check(t, "toc::[]", r("toc::", chroma.Keyword), plain("[]"))
	check(t, "image::a b.png[Alt *text*]",
		r("image::", chroma.Keyword), r("a b.png", chroma.NameTag), plain("["), r("Alt *text*", chroma.NameAttribute), plain("]"))
}

func TestAsciidocInlineMarks(t *testing.T) {
	for _, tc := range []struct {
		markup string
		typ    chroma.TokenType
	}{
		{"*a b*", chroma.GenericStrong}, {"_a b_", chroma.GenericEmph}, {"`a b`", chroma.LiteralStringBacktick},
		{"#a b#", chroma.GenericEmph}, {"**a b**", chroma.GenericStrong}, {"__a b__", chroma.GenericEmph},
		{"``a b``", chroma.LiteralStringBacktick}, {"##a b##", chroma.GenericEmph}, {"+a b+", chroma.LiteralStringBacktick},
		{"++a b++", chroma.LiteralStringBacktick}, {"*a*", chroma.GenericStrong}, {"*2*3*", chroma.GenericStrong},
		{"*a_b*", chroma.GenericStrong}, {"_snake_case_", chroma.GenericEmph}, {"`a*b_c`", chroma.LiteralStringBacktick},
		{"`*a*`", chroma.LiteralStringBacktick},
	} {
		check(t, tc.markup, r(tc.markup, tc.typ))
		check(t, "x ("+tc.markup+"), y", plain("x ("), r(tc.markup, tc.typ), plain("), y"))
	}
	check(t, "a**b**c d__e__f g``h``i j##k##l",
		plain("a"), r("**b**", chroma.GenericStrong), plain("c d"), r("__e__", chroma.GenericEmph), plain("f g"),
		r("``h``", chroma.LiteralStringBacktick), plain("i j"), r("##k##", chroma.GenericEmph), plain("l"))
	check(t, "*Bold*: x", r("*Bold*", chroma.GenericStrong), plain(": x"))
}

func TestAsciidocRolesOnMarks(t *testing.T) {
	check(t, "[.role]#text# and", r("[.role]", chroma.NameDecorator), r("#text#", chroma.GenericEmph), plain(" and"))
	check(t, "a [[anchor]] b", plain("a "), r("[[anchor]]", chroma.NameDecorator), plain(" b"))
}

func TestAsciidocConstrainedMarksNeedWordBoundaries(t *testing.T) {
	for _, line := range []string{
		"snake_case_name", "2*3*4", "a*b*", "*a*b", "a * b * c", "x *a * y", "x * a* y",
		"C# and F#", "&#8212; and &#x2014;", "x:_a_ y;*b* z}`c`", "\\*a* \\_b_ \\`c` \\{d} \\<<e>>", "x \"`a`\" y",
	} {
		check(t, line, plain(line))
	}
	check(t, "* a*", r("*", chroma.Keyword), plain(" a*"))
}

func TestAsciidocUnclosedMarksColourNothing(t *testing.T) {
	for _, line := range []string{"x *a b", "x _a b", "x `a b", "x #a b", "x **a b", "x __a b", "x ``a b", "x ##a b", "x <<a b", "x {a b", "x link:a[b"} {
		checkLines(t, line+"\nplain* _ ` # >> }} ]", []run{plain(line)}, []run{plain("plain* _ ` # >> }} ]")})
	}
	check(t, "*a *b*", plain("*a "), r("*b*", chroma.GenericStrong))
	check(t, "`a _b_", plain("`a "), r("_b_", chroma.GenericEmph))
}

func TestAsciidocMacrosURLsAndReferences(t *testing.T) {
	for _, tc := range []struct {
		markup string
		parts  []run
	}{
		{"xref:a.adoc#_b_c[See *this*]", []run{r("xref:", chroma.Keyword), r("a.adoc#_b_c", chroma.NameTag), plain("["), r("See *this*", chroma.NameAttribute), plain("]")}},
		{"xref:a.adoc[]", []run{r("xref:", chroma.Keyword), r("a.adoc", chroma.NameTag), plain("[]")}},
		{"link:http://a.org/x_y_[z]", []run{r("link:", chroma.Keyword), r("http://a.org/x_y_", chroma.NameTag), plain("["), r("z", chroma.NameAttribute), plain("]")}},
		{"link:a.pdf[see [1]]", []run{r("link:", chroma.Keyword), r("a.pdf", chroma.NameTag), plain("["), r("see [1]", chroma.NameAttribute), plain("]")}},
		{"image:a.png[Alt]", []run{r("image:", chroma.Keyword), r("a.png", chroma.NameTag), plain("["), r("Alt", chroma.NameAttribute), plain("]")}},
		{"image:a b.png[]", []run{r("image:", chroma.Keyword), r("a b.png", chroma.NameTag), plain("[]")}},
		{"http://a.org/x_y_z?q=*1*&r", []run{r("http://a.org/x_y_z?q=*1*&r", chroma.NameTag)}},
		{"https://a.org[the *site*]", []run{r("https://a.org", chroma.NameTag), plain("["), r("the *site*", chroma.NameAttribute), plain("]")}},
		{"<<_a_b>>", []run{r("<<_a_b>>", chroma.NameTag)}},
		{"<<id,Some text>>", []run{r("<<id,Some text>>", chroma.NameTag)}},
		{"{a-b}", []run{r("{a-b}", chroma.NameVariable)}},
		{"{counter:n}", []run{r("{counter:n}", chroma.NameVariable)}},
	} {
		want := append([]run{plain("see ")}, tc.parts...)
		check(t, "see "+tc.markup+" now", appendRun(want, plain(" now"))...)
	}
	check(t, "at http://a.org/b.", plain("at "), r("http://a.org/b", chroma.NameTag), plain("."))
	check(t, "(http://a.org), x", plain("("), r("http://a.org", chroma.NameTag), plain("), x"))
	for _, line := range []string{"a << b >> c", "{ x }", "xref: none", "http: no"} {
		check(t, line, plain(line))
	}
}

func TestAsciidocLineBreaksAndContinuations(t *testing.T) {
	checkLines(t, "a +\nb", []run{plain("a "), r("+", chroma.Keyword)}, []run{plain("b")})
	check(t, "a+b+", plain("a+b+"))
	checkLines(t, "+\nb", []run{r("+", chroma.Keyword)}, []run{plain("b")})
	check(t, "'''", r("'''", chroma.Keyword))
	check(t, "<<<", r("<<<", chroma.Keyword))
}

func TestAsciidocCommentsAndCRLF(t *testing.T) {
	checkLines(t, "== T\r\n----\r\n*a*\r\n----\r\n|===\r\n|b\r\n|===\r\n// c\r\n*d*\r\n",
		[]run{r("== T", chroma.GenericSubheading), plain("\r")},
		[]run{r("----\r", chroma.String)},
		[]run{plain("*a*\r")},
		[]run{r("----\r", chroma.String)},
		[]run{r("|===\r", chroma.Keyword)},
		[]run{r("|", chroma.Keyword), plain("b\r")},
		[]run{r("|===\r", chroma.Keyword)},
		[]run{r("// c", chroma.CommentSingle), plain("\r")},
		[]run{r("*d*", chroma.GenericStrong), plain("\r")},
		nil)
	checkLines(t, "[source,nope]\r\n----\r\nx\r\n----\r\n",
		[]run{r("[source,nope]\r", chroma.NameDecorator)},
		[]run{r("----", chroma.String), plain("\r")},
		[]run{plain("x\r")},
		[]run{r("----\r", chroma.String)},
		nil)
}

// The constructs that Markdown colours as the same types have the same types here.
func TestAsciidocSharedTypesAreMarkdowns(t *testing.T) {
	markdown := ForFile("a.md", "", nil)
	for _, tc := range []struct {
		markup string
		offset int
		typ    chroma.TokenType
	}{
		{"# Title", 0, chroma.GenericHeading}, {"x **bold**", 2, chroma.GenericStrong},
		{"x *emph*", 2, chroma.GenericEmph}, {"x `code`", 2, chroma.LiteralStringBacktick}, {"x [a](b)", 3, chroma.NameTag},
	} {
		want := typesOf(t, markdown, tc.markup+"\n")[0][tc.offset]
		assert.Equal(t, tc.typ, want, tc.markup)
	}
}

// The hostile lines: each is a start and a unit that is repeated to a length of about 20,000 characters. They are
// the constructs whose rules backtrack when they are unclosed or repeated, and each must be coloured in time.
var asciidocHostile = []struct{ start, unit string }{
	{"*a", "a** "}, {"_a", "a__ "}, {"`a", "a`` "}, {"#a", "a## "}, {"", "*a "}, {"", "_a "}, {"", "`a "}, {"", "#a "},
	{"", "a* "}, {"", "a_ "}, {"", "a` "}, {"", "a# "}, {"", "**a "}, {"", "__a "}, {"", "``a "}, {"", "##a "},
	{"", "*"}, {"", "_"}, {"", "`"}, {"", "#"}, {"*a", "a*a*x "}, {"_a", "a_a_x "}, {"`a", "a`a`x "}, {"#a", "a#a#x "},
	{"**a", "* "}, {"__a", "_ "}, {"``a", "` "}, {"##a", "# "}, {"", "\\**a "}, {"", "\\__a "}, {"", "\\``a "}, {"", "\\##a "},
	{"", "**a`"}, {"", "*a`_"},
	{"", "image:a["}, {"", "image:a "}, {"image:", "a "}, {"", "image:a[["}, {"image:a[", "[] "}, {"image:a[", "a"},
	{"", "xref:a["}, {"", "link:a[["}, {"", "mailto:a "}, {"", "<<a"}, {"<<a", "<"}, {"", "<<a>"}, {"", "{"}, {"", "{a"},
	{"", "{set:"}, {"{set:", "a"}, {"", "{counter:a "}, {"", "http://"}, {"", "http://a["}, {"", "(http://a"},
	{"", "(http://a["}, {"http://a", "."}, {"http://a[", "[] "}, {"", "http://a.,"}, {"", "["}, {"", "[["}, {"", "]["},
	{"[", "[] "},
	{"[", "a]  "}, {"[", "] "}, {"", " "}, {" ", "- "}, {"", "*. "}, {"", "."}, {"", ":"}, {":", "a"}, {":a", ": "},
	{"", "a:: "}, {"a", ":"}, {"", "a;; "}, {"", "="}, {"= ", "a "}, {"include::", "a["}, {"image::", "[] "}, {"", "-"},
	{"", "|"}, {"", "```"}, {"```", "a`"}, {"", "/"},
	{"", "[source,go]\n"}, {"", "----\n"}, {"", "|===\n"}, {"", "[source,go]\n----\n"},
}

// Each hostile line must be coloured within the limit. A line that does not end fails its subtest rather than hanging
// the test, and the lines run in parallel.
func TestAsciidocHostileLinesAreFast(t *testing.T) {
	const length = 20000
	const limit = 5 * time.Second
	for _, hostile := range asciidocHostile {
		repeats := (length - len(hostile.start)) / len(hostile.unit)
		line := hostile.start + strings.Repeat(hostile.unit, repeats)
		name := fmt.Sprintf("%q_x_%d", hostile.start+hostile.unit, repeats)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				ForFile("a.adoc", "", nil).TokeniseLine(line)
			}()
			select {
			case <-done:
			case <-time.After(limit):
				t.Fatalf("not coloured within %v", limit)
			}
		})
	}
}
