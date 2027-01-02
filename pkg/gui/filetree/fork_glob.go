package filetree

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type globPattern struct {
	exclude  bool
	basename bool
	re       *regexp.Regexp
}

// Glob is a compiled collection of file filter patterns.
type Glob struct {
	input    string
	patterns []globPattern
	positive bool
}

// CompileGlob compiles whitespace-separated patterns, with double quotes for spaces.
func CompileGlob(input string) (*Glob, error) {
	var tokens []string
	var b strings.Builder
	quoted := false
	started := false
	for _, r := range input {
		switch {
		case r == '"':
			quoted = !quoted
			started = true
		case unicode.IsSpace(r) && !quoted:
			if started {
				tokens = append(tokens, b.String())
				b.Reset()
				started = false
			}
		default:
			b.WriteRune(r)
			started = true
		}
	}
	if quoted {
		return nil, fmt.Errorf("a quote is not closed")
	}
	if started {
		tokens = append(tokens, b.String())
	}
	if len(tokens) == 0 {
		return nil, nil
	}
	g := &Glob{input: input}
	for _, token := range tokens {
		p := globPattern{}
		if strings.HasPrefix(token, "!") {
			p.exclude = true
			token = token[1:]
		} else {
			g.positive = true
		}
		if token == "" {
			return nil, fmt.Errorf("a pattern is empty")
		}
		p.basename = !strings.Contains(token, "/")
		rawParts := strings.Split(token, "/")
		parts := make([]string, 0, len(rawParts))
		for _, part := range rawParts {
			if part == "**" && len(parts) > 0 && parts[len(parts)-1] == "**" {
				continue
			}
			parts = append(parts, part)
		}
		var re strings.Builder
		re.WriteString("(?s)^")
		for i, part := range parts {
			if part == "" {
				return nil, fmt.Errorf("a part of the path is empty")
			}
			if part == "**" {
				if i > 0 && parts[i-1] != "**" {
					re.WriteByte('/')
				}
				if i == len(parts)-1 {
					re.WriteString(".*")
				} else {
					re.WriteString("(?:[^/]+/)*")
				}
				continue
			}
			if i > 0 && parts[i-1] != "**" {
				re.WriteByte('/')
			}
			for j := 0; j < len(part); j++ {
				switch part[j] {
				case '*':
					re.WriteString("[^/]*")
				case '?':
					re.WriteString("[^/]")
				case '[':
					end := strings.IndexByte(part[j+1:], ']')
					if end < 0 {
						return nil, fmt.Errorf("a character class is not closed")
					}
					end += j + 1
					cls := part[j+1 : end]
					if cls == "" {
						return nil, fmt.Errorf("a character class is empty")
					}
					if cls[0] == '!' {
						cls = cls[1:]
						if len(cls) == 0 {
							return nil, fmt.Errorf("a character class is empty")
						}
						cls = "^/" + strings.ReplaceAll(cls, `\`, `\\`)
					} else {
						cls = strings.ReplaceAll(cls, `\`, `\\`)
						if strings.HasPrefix(cls, "^") {
							cls = `\` + cls
						}
					}
					re.WriteString("[" + cls + "]")
					j = end
				default:
					r, size := utf8.DecodeRuneInString(part[j:])
					re.WriteString(regexp.QuoteMeta(string(r)))
					j += size - 1
				}
			}
		}
		re.WriteString("$")
		compiled, err := regexp.Compile(re.String())
		if err != nil {
			return nil, fmt.Errorf("not a valid pattern: %s", token)
		}
		p.re = compiled
		g.patterns = append(g.patterns, p)
	}
	return g, nil
}

// Matches reports whether path passes the filter.
func (g *Glob) Matches(path string) bool {
	if g == nil {
		return true
	}
	matched := !g.positive
	for _, p := range g.patterns {
		target := path
		if p.basename {
			if i := strings.LastIndexByte(target, '/'); i >= 0 {
				target = target[i+1:]
			}
		}
		if p.re.MatchString(target) {
			if p.exclude {
				return false
			}
			matched = true
		}
	}
	return matched
}

// String returns the original filter text.
func (g *Glob) String() string {
	if g == nil {
		return ""
	}
	return g.input
}
