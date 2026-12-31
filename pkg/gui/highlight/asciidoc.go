// Fork: chroma has no AsciiDoc lexer, so this one is ours. Its rules read the language as Asciidoctor does, with the colours of the Markdown lexer, and they are plain
// regular expressions, so that the machine of this package can run them.
//
// Each rule is one construct, matched whole, so that an unclosed mark or block colours nothing it should not. A
// delimited block of four to six characters is a state: its opening line pushes the state, and only a line of the
// same delimiter, of the same length, pops it, so that the machine runs its content. A block of seven or more
// characters, and a listing, literal or passthrough block, is one rule whose back-reference finds its closing line.
// An unclosed block runs to the end of the text, as in Asciidoctor. Lines are never joined: the inline rules stop at
// a line break, and the patterns that end a line allow for a carriage return before it.
package highlight

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// asciidocLexer is the AsciiDoc lexer. Registering it lets lexers.Match find it by the names of its files.
var asciidocLexer = lexers.Register(chroma.MustNewLexer(
	&chroma.Config{
		Name:      "AsciiDoc",
		Aliases:   []string{"asciidoc", "adoc"},
		Filenames: []string{"*.adoc", "*.asciidoc", "*.asc"},
		MimeTypes: []string{"text/x-asciidoc"},
		EnsureNL:  true,
	},
	asciidocRules,
))

// blockEnd is the end of a block that is one rule: a line with the opening delimiter (group 1) and nothing else, or
// the end of the text when the block is not closed. The block's lines are whole lines, so that the closing line is
// tested at the start of each line and not at each character.
const blockEnd = `(^\1[ \t]*\r?$|\z)`

// blockLines are the lines of such a block, up to its closing line.
const blockLines = `((?:[^\n]*\n)*?)`

// lineRules are the rules of the lines of a document. They start at the beginning of a line.
var lineRules = []chroma.Rule{
	// Section titles: = for the title, == to ====== for the sections. A title needs text after its marks, so
	// that == on its own is no title, and ======= (seven) is no title either.
	{Pattern: `^=[ \t]+\S[^\r\n]*`, Type: chroma.GenericHeading},
	{Pattern: `^={2,6}[ \t]+\S[^\r\n]*`, Type: chroma.GenericSubheading},
	// Markdown-style headings, which Asciidoctor also takes.
	{Pattern: `^#[ \t]+\S[^\r\n]*`, Type: chroma.GenericHeading},
	{Pattern: `^#{2,6}[ \t]+\S[^\r\n]*`, Type: chroma.GenericSubheading},

	// A block anchor or attribute line, such as [source,go], [#id.role%opt], [cols="1,2"], [NOTE] or [[anchor]].
	{Pattern: `^\[(?:[\w.#%{,"'\[][^\r\n]*)?\][ \t]*\r?$`, Type: chroma.NameDecorator},
	// A block title: a dot and then no space and no further dot. ". x" is a list item, and "..." is text.
	{Pattern: `^\.\.?[^ \t.\r\n][^\r\n]*`, Type: chroma.GenericStrong},

	// An attribute entry: the name with its colons, then the value, whose references are coloured.
	{Pattern: `^(:!?\w[\w-]*!?:)([^\r\n]*)`, Type: chroma.ByGroups(chroma.NameAttribute, chroma.UsingSelf("value"))},

	// A block macro, such as include::file[leveloffset=+1] or ifdef::attribute[], on a line of its own.
	{Pattern: `^(\w[\w-]*)(::)([^\[\]\r\n]*)(\[)([^\]\r\n]*)(\])[ \t]*\r?$`, Type: chroma.ByGroups(chroma.Keyword, chroma.Keyword, chroma.NameTag, chroma.Text, chroma.NameAttribute, chroma.Text)},
	// An admonition label at the start of a paragraph, which is the start of the text or follows a blank line.
	{Pattern: `^(?:(?<![\s\S])|(?<=\n[ \t]*\r?\n))(?:NOTE|TIP|IMPORTANT|WARNING|CAUTION):(?=[ \t])`, Type: chroma.Keyword},

	// List items: the marker, which may be indented. A checkbox after a bullet or number is a marker too.
	{Pattern: `^([ \t]*)(\*{1,5}|-|\.{1,5}|\d+\.|[a-z]\.)([ \t]+)(\[[ xX*]\])(?=[ \t]|\r?$)`, Type: chroma.ByGroups(chroma.Text, chroma.Keyword, chroma.Text, chroma.Keyword)},
	{Pattern: `^([ \t]*)(\*{1,5}|-|\.{1,5}|\d+\.|[a-z]\.|<(?:\d+|\.)>)(?=[ \t])`, Type: chroma.ByGroups(chroma.Text, chroma.Keyword)},
	// A description term, with its :: (:::, ::::) or ;; marker. The rest of the line is the item's text.
	{Pattern: `^([ \t]*)([^ \t\r\n/|][^\r\n]*?)(::{1,3}|;;)(?=[ \t]|\r?$)`, Type: chroma.ByGroups(chroma.Text, chroma.NameTag, chroma.Keyword)},

	// A thematic break and a page break, on their own lines.
	{Pattern: `^'''[ \t]*\r?$`, Type: chroma.Keyword},
	{Pattern: `^<<<[ \t]*\r?$`, Type: chroma.Keyword},
	// A list continuation: a plus sign on a line of its own.
	{Pattern: `^\+[ \t]*\r?$`, Type: chroma.Keyword},
}

// verbatimRules are the listing, literal and passthrough blocks, and the comment blocks: their content is text.
var verbatimRules = []chroma.Rule{
	// Comment blocks, of //// or more, with the same closing rule. A line comment is one line.
	{Pattern: `^(/{4,})[ \t]*\r?\n` + blockLines + blockEnd, Type: chroma.CommentMultiline},
	{Pattern: `^//(?!/)[^\r\n]*`, Type: chroma.CommentSingle},
	{Pattern: `^(-{4,})([ \t]*\r?\n)` + blockLines + blockEnd, Type: chroma.ByGroups(chroma.String, chroma.String, chroma.Text, chroma.String)},
	{Pattern: `^(\.{4,})([ \t]*\r?\n)` + blockLines + blockEnd, Type: chroma.ByGroups(chroma.String, chroma.String, chroma.Text, chroma.String)},
	{Pattern: `^(\+{4,})([ \t]*\r?\n)` + blockLines + blockEnd, Type: chroma.ByGroups(chroma.String, chroma.String, chroma.Text, chroma.String)},
}

// codeRules are the blocks whose code is in the language of a [source,LANG] line above them, or of a fence.
var codeRules = []chroma.Rule{
	// A listing or literal block after a [source,LANG] line, with other attribute or title lines possibly between
	// them. Its content is LANG, as chroma's lexer for LANG gives it, and text when there is no such lexer.
	{Pattern: `^(\[(?:source)?(?:%[^,\]\r\n]*)?[ \t]*,[ \t]*)([^\s,\]]+)([^\]\r\n]*\][ \t]*\r?\n)` +
		`((?:(?:\[[^\r\n]*\]|\.[^.\s][^\r\n]*)[ \t]*\r?\n)*)` +
		`(-{4,}|\.{4,})([ \t]*\r?\n(?:[^\n]*\n)*?)(^\5[ \t]*\r?$|\z)`, Type: codeBlock(2, 6,
		chroma.NameDecorator, chroma.NameDecorator, chroma.NameDecorator, chroma.UsingSelf("attributes"),
		chroma.String, chroma.Text, chroma.String),
	},
	// A fenced block: exactly three backticks, the language after them, and a line of three backticks to close it.
	{Pattern: "^(```)([^\\s`]*)([^`\\r\\n]*)(\\r?\\n(?:[^\\n]*\\n)*?)(^```[ \\t]*\\r?$|\\z)", Type: codeBlock(2, 4, chroma.String, chroma.String, chroma.String, chroma.Text, chroma.String)},
}

// tableKinds are the first characters of the tables, and their names in the names of the states.
var tableKinds = []struct{ char, name string }{{`\|`, "bar"}, {",", "comma"}, {":", "colon"}, {"!", "bang"}}

// blockKinds are the characters of the blocks whose content is AsciiDoc, and their names in the names of the states.
// The open block is only --, which has a length of two, and has a state of its own.
var blockKinds = []struct{ char, name string }{{`=`, "example"}, {`\*`, "sidebar"}, {`_`, "quote"}}

// shortest and longest are the lengths of the delimiters that have a state of their own. A table's delimiter may be one
// shorter, as |=== is the shortest table.
const (
	shortest = 4
	longest  = 6
)

// stateName is the name of the state of the block or table whose delimiter is the character repeated n times.
func stateName(kind string, n int) string {
	return fmt.Sprintf("%s-%d", kind, n)
}

// withCloser returns the rules of a block's content, with the rule that closes the block first. The closing line is
// a line of the block's delimiter, and it pops the block's state.
func withCloser(pattern string, typ chroma.TokenType, rules []chroma.Rule) []chroma.Rule {
	return append([]chroma.Rule{{Pattern: pattern, Type: typ, Mutator: chroma.Pop(1)}}, rules...)
}

// asciidocRules returns the rules of the root state, and of the states of the blocks and tables.
func asciidocRules() chroma.Rules {
	rules := chroma.Rules{}

	// The states of the blocks with AsciiDoc content: the example, sidebar and quote blocks, and the open block.
	// A line of the same delimiter, of the same length, pops the state.
	var blockOpeners []chroma.Rule
	for _, kind := range blockKinds {
		for n := shortest; n <= longest; n++ {
			name := stateName("block-"+kind.name, n)
			blockOpeners = append(blockOpeners, chroma.Rule{
				Pattern: `^(` + kind.char + `{` + fmt.Sprint(n) + `})[ \t]*\r?$`, Type: chroma.String, Mutator: chroma.Push(name),
			})
		}
	}
	blockOpeners = append(blockOpeners, chroma.Rule{Pattern: `^(--)[ \t]*\r?$`, Type: chroma.String, Mutator: chroma.Push(stateName("block-open", 2))})

	// The states of the tables: a table is closed by a line of the same bars and the same length.
	var tableOpeners []chroma.Rule
	for _, kind := range tableKinds {
		for n := shortest - 1; n <= longest; n++ {
			tableOpeners = append(tableOpeners, chroma.Rule{
				Pattern: `^(` + kind.char + `={` + fmt.Sprint(n) + `})[ \t]*\r?$`,
				Type:    chroma.Keyword,
				Mutator: chroma.Push(stateName("table-"+kind.name, n)),
			})
		}
	}

	// Blocks of seven or more characters, which are one rule each, with the back-reference that closes them.
	longBlocks := []chroma.Rule{
		{
			Pattern: `^(={7,})([ \t]*\r?\n)` + blockLines + blockEnd,
			Type:    chroma.ByGroups(chroma.String, chroma.String, chroma.UsingSelf("root"), chroma.String),
		},
		{
			Pattern: `^(\*{7,})([ \t]*\r?\n)` + blockLines + blockEnd,
			Type:    chroma.ByGroups(chroma.String, chroma.String, chroma.UsingSelf("root"), chroma.String),
		},
		{
			Pattern: `^(_{7,})([ \t]*\r?\n)` + blockLines + blockEnd,
			Type:    chroma.ByGroups(chroma.String, chroma.String, chroma.UsingSelf("root"), chroma.String),
		},
		{
			Pattern: `^([|,:!]={7,})([ \t]*\r?\n)` + blockLines + `(^\1[ \t]*\r?$|\z)`,
			Type:    chroma.ByGroups(chroma.Keyword, chroma.Keyword, chroma.UsingSelf("table"), chroma.Keyword),
		},
	}

	var root []chroma.Rule
	for _, group := range [][]chroma.Rule{blockOpeners, tableOpeners, longBlocks, verbatimRules, codeRules, lineRules, {plainText}, inlineRules} {
		root = append(root, group...)
	}
	rules["root"] = root

	// The content of a block with AsciiDoc in it: the root's rules, with the closing rule first.
	for _, kind := range blockKinds {
		for n := shortest; n <= longest; n++ {
			rules[stateName("block-"+kind.name, n)] = withCloser(
				`^`+kind.char+`{`+fmt.Sprint(n)+`}[ \t]*\r?$`, chroma.String, root)
		}
	}
	rules[stateName("block-open", 2)] = withCloser(`^--[ \t]*\r?$`, chroma.String, root)

	// The content of a table: its cells, with the blocks that a cell may hold. A cell's text is inline, so the line
	// rules do not apply in it.
	var table []chroma.Rule
	for _, group := range [][]chroma.Rule{cellRules, blockOpeners, verbatimRules, codeRules, {tableWords, tableSpace}, inlineRules} {
		table = append(table, group...)
	}
	for _, kind := range tableKinds {
		for n := shortest - 1; n <= longest; n++ {
			rules[stateName("table-"+kind.name, n)] = withCloser(
				`^`+kind.char+`={`+fmt.Sprint(n)+`}[ \t]*\r?$`, chroma.Keyword, table)
		}
	}
	rules["table"] = table

	// The lines above a listing block, between its [source,LANG] line and its delimiter.
	rules["attributes"] = []chroma.Rule{
		{Pattern: `^\[[^\r\n]*\]`, Type: chroma.NameDecorator},
		{Pattern: `^\.[^ \t.\r\n][^\r\n]*`, Type: chroma.GenericStrong},
		{Pattern: `.|\n`, Type: chroma.Text},
	}
	// The value of an attribute entry: its references and URLs are coloured, and the rest is a string.
	rules["value"] = []chroma.Rule{
		{Pattern: `(?<!\\)\{(?:\w[\w-]*|(?:set|counter2?):[^{}\r\n]*)\}`, Type: chroma.NameVariable},
		{Pattern: `(?<![\w\\])(?:https?|ftp|irc|file)://[^\s\[\]<>]{0,2048}[^\s\[\]<>.,;:!?()'"*_\x60#]`, Type: chroma.NameTag},
		{Pattern: `.`, Type: chroma.String},
	}
	return rules
}

// plainText is a run of characters that start no inline construct, so that a run of ordinary words is one token and not
// a try of the rules at each of its characters. The letters h, f, i, x, l and m are left out: they start the URLs and
// the macros (http, file, image, xref, link and mailto). The marks, the brackets and the line break are left out too.
var plainText = chroma.Rule{Pattern: `[a-egjkn-wyzA-Z0-9 \t,.;!?()/&"'\-]+`, Type: chroma.Text}

// tableWords and tableSpace are the runs of a cell's text that start no inline construct. A cell's spec starts a word
// after a space, and the cell rules are tried first at each word, so a run may take the rest of the word.
var (
	tableWords = chroma.Rule{Pattern: `[a-egjkn-wyzA-Z0-9,.;!?()/&"'\-]+`, Type: chroma.Text}
	tableSpace = chroma.Rule{Pattern: `[ \t]+`, Type: chroma.Text}
)

// cellRules are the cells of a table. A cell bar is coloured with its spec, such as 2+^.^s, when the spec follows
// white space or the start of the line; an escaped bar is text.
var cellRules = []chroma.Rule{{Pattern: `(?<!\\)(?:(?<!\S)(?:\d+\*)?(?:\d+\+)?(?:\.\d+\+)?[<^>]?(?:\.[<^>])?[a-z]?)?\|`, Type: chroma.Keyword}}

// inlineRules is the inline markup of a line: one rule per construct, the marks included, so that an unclosed mark
// colours nothing.
var inlineRules = []chroma.Rule{
	// Inline anchors, and cross references.
	{Pattern: `(?<!\\)\[\[[^\[\]\r\n]+\]\]`, Type: chroma.NameDecorator},
	// A role before a mark, such as [.role]#text#.
	{Pattern: `(\[\.[\w.-]+\])(##?)([^#\r\n]+)(##?)`, Type: chroma.ByGroups(chroma.NameDecorator, chroma.GenericEmph, chroma.GenericEmph, chroma.GenericEmph)},
	{Pattern: `(?<!\\)<<[\w#/.:{][^<>\r\n]*>>`, Type: chroma.NameTag},
	// Inline macros: an image, and a link, a cross reference or a mail address, each with its target and its text.
	{Pattern: `(?<![\w\\])(image:)(?!:)([^\s\[\]\r\n]{1,2048}(?:[ ][^\s\[\]\r\n]{1,256}){0,8})(\[)((?:[^\[\]\r\n]|\[[^\[\]\r\n]*\])*)(\])`, Type: chroma.ByGroups(chroma.Keyword, chroma.NameTag, chroma.Text, chroma.NameAttribute, chroma.Text)},
	{Pattern: `(?<![\w\\])((?:xref|link|mailto):)(?!:)([^\s\[\]\r\n]{1,2048})(\[)((?:[^\[\]\r\n]|\[[^\[\]\r\n]*\])*)(\])`, Type: chroma.ByGroups(chroma.Keyword, chroma.NameTag, chroma.Text, chroma.NameAttribute, chroma.Text)},
	// A URL, without the punctuation after it, and its link text when it has one.
	{Pattern: `(?<![\w\\])((?:https?|ftp|irc|file)://[^\s\[\]<>]{0,2048}[^\s\[\]<>.,;:!?()'"*_\x60#])(?:(\[)((?:[^\[\]\r\n]|\[[^\[\]\r\n]*\])*)(\]))?`, Type: chroma.ByGroups(chroma.NameTag, chroma.Text, chroma.NameAttribute, chroma.Text)},
	// Attribute references, and the counters and the set references of Asciidoctor.
	{Pattern: `(?<!\\)\{(?:\w[\w-]*|(?:set|counter2?):[^{}\r\n]*)\}`, Type: chroma.NameVariable},

	// Unconstrained marks, which may stand inside a word: doubled, and closed by the same doubled mark.
	{Pattern: `(?<!\\)\*\*(?>(?:[^*\r\n]|\*(?!\*))+)\*\*`, Type: chroma.GenericStrong},
	{Pattern: `(?<!\\)__(?>(?:[^_\r\n]|_(?!_))+)__`, Type: chroma.GenericEmph},
	{Pattern: `(?<!\\)\x60\x60(?>(?:[^\x60\r\n]|\x60(?!\x60))+)\x60\x60`, Type: chroma.LiteralStringBacktick},
	{Pattern: `(?<!\\)##(?>(?:[^#\r\n]|#(?!#))+)##`, Type: chroma.GenericEmph},
	{Pattern: `(?<!\\)\+\+(?>(?:[^+\r\n]|\+(?!\+))+)\+\+`, Type: chroma.LiteralStringBacktick},

	// Constrained marks, of one character: they open at a word boundary before a non-space, and close after a
	// non-space before a non-word character. Their content is on one line.
	{Pattern: `(?<![\w;:}\\*])\*(?![\s*])(?:[^*\r\n]|(?<=[\w;:}\\*])\*|(?<![\w;:}\\*])\*(?=\s))*?(?<![\s*])\*(?![\w*])`, Type: chroma.GenericStrong},
	{Pattern: `(?<![\w;:}\\])_(?![\s_])(?:[^_\r\n]|(?<=[\w;:}\\])_|(?<![\w;:}\\])_(?=\s))*?(?<![\s_])_(?!\w)`, Type: chroma.GenericEmph},
	{Pattern: `(?<![\w;:"'\x60}\\])\x60(?![\s\x60])(?:[^\x60\r\n]|(?<=[\w;:"'\x60}\\])\x60|(?<![\w;:"'\x60}\\])\x60(?=\s))*?(?<![\s\x60])\x60(?![\w"'\x60])`, Type: chroma.LiteralStringBacktick},
	{Pattern: `(?<![\w&;:}\\#])#(?![\s#])(?:[^#\r\n]|(?<=[\w&;:}\\#])#|(?<![\w&;:}\\#])#(?=\s))*?(?<![\s#])#(?![\w#])`, Type: chroma.GenericEmph},
	{Pattern: `(?<![\w;:"'+}\\])\+(?![\s+])(?:[^+\r\n]|(?<=[\w;:"'+}\\])\+|(?<![\w;:"'+}\\])\+(?=\s))*?(?<![\s+])\+(?![\w"'+])`, Type: chroma.LiteralStringBacktick},

	// A line break: a plus sign at the end of a line.
	{Pattern: `(?<=[ \t])\+(?=[ \t]*\r?$)`, Type: chroma.Keyword},
	// Any other character, a line break included.
	{Pattern: `.|\n`, Type: chroma.Text},
}

// codeBlock is the emitter of a block whose code is in the language that another group names, as chroma's
// UsingByGroup gives it, but with the line breaks of the code kept: UsingByGroup normalises them, so that the
// carriage return of a CRLF line would have no token. The code is a nested text, which ends with a line break.
func codeBlock(nameGroup, codeGroup int, emitters ...chroma.Emitter) chroma.Emitter {
	return &codeBlockEmitter{nameGroup: nameGroup, codeGroup: codeGroup, emitters: emitters}
}

type codeBlockEmitter struct {
	nameGroup, codeGroup int
	// emitters are for the groups other than the code, in order, as UsingByGroup has them.
	emitters []chroma.Emitter
}

func (e *codeBlockEmitter) Emit(groups []string, state *chroma.LexerState) chroma.Iterator {
	var sublexer chroma.Lexer
	if state.Registry != nil {
		sublexer = state.Registry.Get(groups[e.nameGroup])
	}
	iterators := make([]chroma.Iterator, 0, len(e.emitters))
	for i, group := range groups[1:] {
		if i == e.codeGroup-1 && sublexer != nil {
			iterators = append(iterators, sublanguage(sublexer, groups[e.codeGroup]))
			continue
		}
		if emitter := e.emitters[i]; emitter != nil {
			iterators = append(iterators, emitter.Emit([]string{group}, state))
		}
	}
	return chroma.Concaterator(iterators...)
}

// sublanguage returns the tokens of the code of a block, as chroma's lexer of its language gives them. The tokens are
// those of this package's machine, which is much faster than chroma's loop, and they spell out the code, its carriage
// returns included. A line break has no token of its own in the machine's tokens, so it is one of text here.
func sublanguage(lexer chroma.Lexer, code string) chroma.Iterator {
	lines := strings.Split(code, "\n")
	var perLine [][]Token
	ForLexer(lexer).Tokenise([]rune(code), len(lines), func() bool { return false }, func(b Batch) bool {
		perLine = append(perLine, b.Lines...)
		return true
	})
	var tokens []chroma.Token
	for k, line := range perLine {
		pos := 0
		for _, token := range line {
			tokens = append(tokens, chroma.Token{Type: token.Type(), Value: lines[k][pos : pos+int(token.Len)]})
			pos += int(token.Len)
		}
		if k < len(perLine)-1 {
			tokens = append(tokens, chroma.Token{Type: chroma.Text, Value: "\n"})
		}
	}
	return chroma.Literator(tokens...)
}
