package highlight

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// goModSample is a go.mod with a comment, each kind of directive, the blocks of some of them, and the forms of a
// version and a path.
const goModSample = "// Module comment.\nmodule example.com/app/v2\n\ngo 1.22.0\n\ntoolchain go1.22.3\n\n" +
	"godebug default=go1.21\n\nrequire (\n\tgithub.com/a/b v1.2.3 // indirect\n" +
	"\tgolang.org/x/net v0.0.0-20240101000000-abcdef123456\n)\n\nrequire example.com/c v1.0.0+incompatible\n\n" +
	"replace (\n\texample.com/d => ../d\n\texample.com/e v1.0.0 => \"example.com/f\" v1.1.0\n)\n\n" +
	"exclude example.com/g v0.9.0\n\nretract [v1.0.0, v1.0.2] // broken\n\n" +
	"use (\n\t./tool\n\t`./raw dir`\n)\n"

// spelledTokens returns each token of the line as its type and its text, so that a test can read the line.
func spelledTokens(lexer *Lexer, line string) []string {
	var spelled []string
	pos := 0
	for _, token := range lexer.TokeniseLine(line + "\n") {
		spelled = append(spelled, fmt.Sprintf("%v %q", token.Type(), line[pos:pos+int(token.Len)]))
		pos += int(token.Len)
	}
	return spelled
}

func TestGoModTokens(t *testing.T) {
	lexer := ForFile("go.mod", "", nil)
	lines := strings.Split(goModSample, "\n")

	assert.Equal(t, []string{`CommentSingle "// Module comment."`}, spelledTokens(lexer, lines[0]))
	assert.Equal(t, []string{
		`Keyword "module"`, `Text " "`, `Name "example.com/app/v2"`,
	}, spelledTokens(lexer, lines[1]))
	assert.Equal(t, []string{
		`Keyword "require"`, `Text " "`, `Punctuation "("`,
	}, spelledTokens(lexer, lines[9]))
	assert.Equal(t, []string{
		`Text "\t"`, `Name "github.com/a/b"`, `Text " "`, `LiteralNumber "v1.2.3"`, `Text " "`, `CommentSingle "// indirect"`,
	}, spelledTokens(lexer, lines[10]))
	assert.Equal(t, []string{
		`Text "\t"`, `Name "example.com/e"`, `Text " "`, `LiteralNumber "v1.0.0"`, `Text " "`, `Operator "=>"`,
		`Text " "`, `LiteralString "\"example.com/f\""`, `Text " "`, `LiteralNumber "v1.1.0"`,
	}, spelledTokens(lexer, lines[18]))
	assert.Equal(t, []string{
		`Keyword "retract"`, `Text " "`, `Punctuation "["`, `LiteralNumber "v1.0.0"`, `Punctuation ","`, `Text " "`,
		`LiteralNumber "v1.0.2"`, `Punctuation "]"`, `Text " "`, `CommentSingle "// broken"`,
	}, spelledTokens(lexer, lines[23]))
	assert.Equal(t, []string{`Text "\t"`, `LiteralString "` + "`./raw dir`" + `"`}, spelledTokens(lexer, lines[27]))
}

// A directive's word is a keyword only at the start of a line, so that a path in a block is not one.
func TestGoModDirectiveWordsInABlockAreNames(t *testing.T) {
	lexer := ForFile("go.mod", "", nil)
	assert.Equal(t, []string{`Text "\t"`, `Name "module"`}, spelledTokens(lexer, "\tmodule"))
	assert.Equal(t, []string{`Keyword "go"`}, spelledTokens(lexer, "go"))
	assert.Equal(t, []string{`Text "\t"`, `Name "go"`}, spelledTokens(lexer, "\tgo"))
}
