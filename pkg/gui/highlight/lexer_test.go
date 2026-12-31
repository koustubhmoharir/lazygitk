package highlight

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/stretchr/testify/assert"
)

// samples are texts with what the lexers find hard: tokens that span lines, text of another language, and
// rules whose patterns only chroma's regex engine reads as they are meant.
var samples = map[string]string{
	"a.go": "package main\n\n/* a comment\n   of two lines */\nvar s = `raw\nstring` + \"x\\n\" // é世\n" +
		"func f(a int) { return 0x1F + 3.25e3 }\n",
	"a.py":      "def f(x):\n    \"\"\"Doc\n    string.\"\"\"\n    return f\"{x!r}\" + r'\\d' # note\n@dec\nclass A(B): pass\n",
	"a.c":       "#include <stdio.h>\n#define A(x) \\\n  (x)\nint main(void) { char c = 'a'; return 0; }\n",
	"a.sh":      "for f in \"$@\"; do\n  cat <<EOF\ntext $f\nEOF\n  echo ${f%.*} `ls`\ndone\n",
	"a.yaml":    "a: 1\nb:\n  - \"x\"\n  - |\n    text\n    more\nc: &id {x: ~}\n# end\n",
	"a.json":    "{\"a\": [1, 2.5, true, null], \"b\": {\"c\": \"\\u00e9\"}}\n",
	"a.html":    "<!DOCTYPE html>\n<p class=\"a\">x &amp; y</p>\n<script>\nvar a = /re/;\n</script>\n<style>p { color: red }</style>\n",
	"a.ts":      "const a: string = `x ${b + `y`} z`;\n/** doc */\nexport class A<T> { b?: number }\n",
	"a.md":      "# Title\n\nSome *text* and `code`.\n\n```go\nfunc f() {}\n```\n\n- [a](b)\n",
	"front.md":  "---\na: 1\n---\n# Title\n",
	"a.ml":      "let s = {eos|a\nb|eos} in (* x *) s\n",
	"a.graphql": "query { zone(size: 50) { id } }\n",
	"a.hx":      "class A { #if js var a = 1; #else var b = 2; #end }\n",
	"a.erb":     "<p><%= a.b %></p>\n<% if x %>y<% end %>\n",
	"a.php":     "<html><?php echo \"a $b\"; ?></html>\n",
	"a.rb":      "x = <<~EOS\n  text #{a}\nEOS\ndef a?; :b; end\n",
	"a.sql":     "SELECT a, 'b''c' FROM t -- x\nWHERE a = 1;\n",
	"Makefile":  "a: b\n\techo $(X)\n",
	"go.mod":    goModSample,
	"a.adoc": "= Title\n:toc: x {v}\n\n== Section *bold* _it_ `mono`\n[source,go]\n----\nfunc f() { return 1 }\n----\n" +
		"// c\n////\nblock *x*\n////\n.Block title\n* item *a* and `b`\n  ** nested #mark# [.role]#x#\n1. one\n" +
		"term:: NOTE: a\nNOTE: careful, see <<id,here>> and https://a.org[the *site*]\n" +
		"include::a.adoc[leveloffset=+1]\n|===\na|b | c\n2+|d\n|===\n```ruby\nputs *a*\n```\n" +
		"link:x.html[y] image:a.png[] {counter:n} snake_case_name 2*3*4\n'''\n+ foo\n",
}

func never() bool { return false }

// typesOf returns the type of each byte of the text's lines as this package gives them, one line per line.
func typesOf(t *testing.T, lexer *Lexer, text string) [][]chroma.TokenType {
	t.Helper()
	lines := strings.Split(text, "\n")
	var result [][]chroma.TokenType
	complete := lexer.Tokenise([]rune(text), len(lines), never, func(b Batch) bool {
		assert.Equal(t, len(result), b.First)
		for _, tokens := range b.Lines {
			var types []chroma.TokenType
			for _, token := range tokens {
				for range token.Len {
					types = append(types, token.Type())
				}
			}
			result = append(result, types)
		}
		return true
	})
	assert.True(t, complete)
	assert.Len(t, result, len(lines))
	return result
}

// chromaTypesOf is typesOf as chroma gives them. ok is false when chroma's tokens don't spell out the text.
func chromaTypesOf(t *testing.T, lexer chroma.Lexer, text string) (types [][]chroma.TokenType, ok bool) {
	t.Helper()
	tokens, err := lexer.Tokenise(nil, text)
	assert.NoError(t, err)
	types = [][]chroma.TokenType{nil}
	spelled := ""
	for token := tokens(); token != chroma.EOF; token = tokens() {
		spelled += token.Value
		for _, c := range []byte(token.Value) {
			if c == '\n' {
				types = append(types, nil)
				continue
			}
			types[len(types)-1] = append(types[len(types)-1], token.Type)
		}
	}
	return types, strings.TrimSuffix(spelled, "\n") == strings.TrimSuffix(text, "\n")
}

func TestTokensAreChromas(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for name, sample := range samples {
		t.Run(name, func(t *testing.T) {
			texts := []string{sample, strings.TrimSuffix(sample, "\n"), sample + sample}
			for range 20 {
				texts = append(texts, damaged(random, sample))
			}
			reference := ForFile(name, "", nil)
			if !assert.NotNil(t, reference) {
				return
			}
			for _, text := range texts {
				want, ok := chromaTypesOf(t, reference.chroma, text)
				if !ok {
					continue
				}
				got := typesOf(t, reference, text)
				for i := range got {
					var wanted []chroma.TokenType
					if i < len(want) {
						wanted = want[i]
					}
					assert.Equal(t, wanted, got[i], "line %d of %q", i, text)
				}
			}
		})
	}
}

// damaged returns the text with a few characters gone or replaced, as it is while it is being edited.
func damaged(random *rand.Rand, text string) string {
	runes := []rune(text)
	for range 1 + random.IntN(3) {
		i := random.IntN(len(runes))
		if random.IntN(2) == 0 {
			runes = append(runes[:i:i], runes[min(len(runes), i+1+random.IntN(5)):]...)
		} else {
			runes[i] = []rune("\"'`{}()/*#<>\n\\é \t")[random.IntN(17)]
		}
		if len(runes) == 0 {
			break
		}
	}
	return string(runes)
}

// The rules that can't match at a character are not tried there. What the regex engine and Go's syntax read in
// two ways must not make that skip a rule that does match.
func TestNoRuleThatMatchesIsSkipped(t *testing.T) {
	text := ""
	for c := rune(' '); c < 0x7f; c++ {
		text += string(c)
	}
	text += "\t\u017f\u212a\u00e9\n"
	for _, pattern := range []string{
		`\p{Lu}`, `\P{Lu}`, `\p{Ll}`, `\P{Ll}`, `\P{L}`, `\p{L}+`, `[\p{Lu}]`, `[\P{Lu}]`, `[^\p{Lu}]`, `[^\p{Ll}]`,
		`[^k]`, `[^K]`, `[k-s]`, `[^k-s]`, `k`, `\x{212a}`, `[^\x{212a}]`, `[\x{212a}]`, `[^\x{17f}]`, `[^\W]`, `\S`, `\D`, `\W`,
	} {
		for _, flags := range []string{"", "(?i)"} {
			lexer := chroma.MustNewLexer(&chroma.Config{Name: "test"}, func() chroma.Rules {
				return chroma.Rules{"root": {{Pattern: flags + pattern, Type: chroma.Keyword}, {Pattern: `(?s).`, Type: chroma.Text}}}
			})
			want, ok := chromaTypesOf(t, lexer, text)
			assert.True(t, ok)
			assert.Equal(t, want[0], typesOf(t, ForLexer(lexer), text)[0], flags+pattern)
		}
	}
}

func TestMostLexersHaveMachines(t *testing.T) {
	for _, name := range []string{"go", "python", "markdown", "html", "typescript", "yaml", "c", "bash"} {
		assert.NotNil(t, ForLexer(lexers.Get(name)).machine(), name)
	}
	// Its rules have code that reads chroma's own state.
	assert.Nil(t, ForLexer(lexers.Get("haxe")).machine())
}

func TestNoLexer(t *testing.T) {
	assert.Nil(t, ForFile("file.unknown-extension", "", nil))
}

func TestTokeniseLine(t *testing.T) {
	lexer := ForFile("a.go", "", nil)
	tokens := lexer.TokeniseLine("return 1 // é\n")
	length := 0
	for _, token := range tokens {
		length += int(token.Len)
	}
	assert.Equal(t, len("return 1 // é"), length)
	assert.Equal(t, chroma.Keyword, tokens[0].Type())
	assert.Equal(t, chroma.CommentSingle, tokens[len(tokens)-1].Type())
	assert.Empty(t, lexer.TokeniseLine(""))
	assert.Empty(t, lexer.TokeniseLine("\n"))
}

func TestTokeniseStops(t *testing.T) {
	lexer := ForFile("a.go", "", nil)
	text := []rune(strings.Repeat("var a = b(1, \"c\")\n", 100000))

	stop := false
	calls := 0
	start := time.Now()
	complete := lexer.Tokenise(text, 100000, func() bool { calls++; return stop }, func(Batch) bool {
		stop = true
		return true
	})
	assert.False(t, complete)
	assert.Less(t, time.Since(start), time.Second)
	assert.Positive(t, calls)

	batches := 0
	assert.False(t, lexer.Tokenise(text, 100000, never, func(Batch) bool { batches++; return false }))
	assert.Equal(t, 1, batches)
}

// Only the lines asked for are tokenised, and they are given in more than one batch when it takes a while.
func TestTokeniseBatches(t *testing.T) {
	lexer := ForFile("a.go", "", nil)
	text := []rune(strings.Repeat("var a = b(1, \"c\")\n", 40000))
	next, batches := 0, 0
	assert.True(t, lexer.Tokenise(text, 30000, never, func(b Batch) bool {
		assert.Equal(t, next, b.First)
		next += len(b.Lines)
		batches++
		return true
	}))
	assert.Equal(t, 30000, next)
	assert.Greater(t, batches, 1)
}
