// Fork: chroma gives go.mod the AMPL lexer and go.work none, and it has no Go module lexer, so this one is ours. It
// is not registered with chroma's registry, so that lexers.Match does not find it: ForFile names it.
package highlight

import "github.com/alecthomas/chroma/v2"

// goModLexer colours go.mod and go.work: the directives, the paths and versions of their lines, and the strings,
// comments and brackets of their blocks. Anything else is text.
var goModLexer = chroma.MustNewLexer(
	&chroma.Config{
		Name:      "Go Module",
		Filenames: []string{"go.mod", "go.work"},
		EnsureNL:  true,
	},
	goModRules,
)

func goModRules() chroma.Rules {
	return chroma.Rules{
		"root": {
			{Pattern: `//[^\n]*`, Type: chroma.CommentSingle},
			// A directive is a keyword only at the start of a line, so that its word inside a block is a name.
			{Pattern: `^(?:module|go|toolchain|godebug|require|replace|exclude|retract|use|tool|ignore)\b`, Type: chroma.Keyword},
			{Pattern: `"(?:[^"\\\n]|\\.)*"|` + "`[^`]*`", Type: chroma.LiteralString},
			{Pattern: `=>`, Type: chroma.Operator},
			{Pattern: `v?[0-9][0-9A-Za-z.+\-]*`, Type: chroma.LiteralNumber},
			{Pattern: `[()\[\],]`, Type: chroma.Punctuation},
			// A path, which may hold slashes but not two in a row, so that a comment after it is not part of it.
			{Pattern: "(?:[^\\s()\\[\\],\"`=/]|/[^\\s()\\[\\],\"`=/])+", Type: chroma.Name},
			{Pattern: `[ \t\r]+`, Type: chroma.Text},
			{Pattern: `\n`, Type: chroma.Text},
			{Pattern: `.`, Type: chroma.Text},
		},
	}
}
