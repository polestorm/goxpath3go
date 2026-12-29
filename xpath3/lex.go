package xpath3

import (
	"strings"
	"unicode/utf8"

	"github.com/polestorm/goxmlgo/xmlchars"
)

// Kinds of tokens.
type tokKind uint8

const (
	tEOF        tokKind = iota
	tName               // NCName or QName: prefix, local
	tURIName            // Q{uri}local: uri, local
	tPrefixWild         // prefix:*
	tLocalWild          // *:local
	tURIWild            // Q{uri}*
	tInteger
	tDecimal
	tDouble
	tString
	tSym // a character or an operator: text
)

type token struct {
	kind   tokKind
	pos    int
	text   string // symbol, the form of a number, the value of a string
	prefix string
	local  string
	uri    string
}

// is: the token is the symbol s.
func (t *token) is(s string) bool { return t.kind == tSym && t.text == s }

// isWord: the token is a name without a prefix equal to s (a keyword in the given place).
func (t *token) isWord(s string) bool { return t.kind == tName && t.prefix == "" && t.local == s }

func isNCNameStart(r rune) bool { return r != ':' && xmlchars.IsNameStart5(r) }
func isNCNameChar(r rune) bool  { return r != ':' && xmlchars.IsNameChar5(r) }

// ncNameEnd returns the end of an NCName that starts at s[i:] (i when there is no name there).
func ncNameEnd(s string, i int) int {
	r, w := utf8.DecodeRuneInString(s[i:])
	if w == 0 || !isNCNameStart(r) {
		return i
	}
	for i += w; i < len(s); i += w {
		r, w = utf8.DecodeRuneInString(s[i:])
		if !isNCNameChar(r) {
			break
		}
	}
	return i
}

var symbols3 = []string{}
var symbols2 = []string{"//", "||", "!=", "<=", "<<", ">=", ">>", ":=", "::", "=>", ".."}

// tokenize splits an expression into tokens (XPath 3.1, A.2).
func tokenize(src string) ([]token, *Error) {
	var out []token
	fail := func(pos int, msg string) ([]token, *Error) {
		e := xerr("XPST0003", msg)
		e.Expr, e.Offset = src, pos
		return nil, e
	}
	i := 0
	for {
		// whitespace and comments
		for i < len(src) {
			if isXMLSpace(src[i]) {
				i++
				continue
			}
			if strings.HasPrefix(src[i:], "(:") {
				start := i
				depth := 0
				for i < len(src) {
					switch {
					case strings.HasPrefix(src[i:], "(:"):
						depth++
						i += 2
					case strings.HasPrefix(src[i:], ":)"):
						depth--
						i += 2
					default:
						i++
					}
					if depth == 0 {
						break
					}
				}
				if depth != 0 {
					return fail(start, "comment is not closed")
				}
				continue
			}
			break
		}
		if i >= len(src) {
			out = append(out, token{kind: tEOF, pos: i})
			return out, nil
		}
		start := i
		c := src[i]
		switch {
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9':
			kind := tInteger
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
			if i < len(src) && src[i] == '.' {
				kind = tDecimal
				for i++; i < len(src) && src[i] >= '0' && src[i] <= '9'; i++ {
				}
			}
			if i < len(src) && (src[i] == 'e' || src[i] == 'E') {
				j := i + 1
				if j < len(src) && (src[j] == '+' || src[j] == '-') {
					j++
				}
				if j < len(src) && src[j] >= '0' && src[j] <= '9' {
					for ; j < len(src) && src[j] >= '0' && src[j] <= '9'; j++ {
					}
					kind = tDouble
					i = j
				}
			}
			// a number must be separated from a name that follows it (A.2.2)
			if r, _ := utf8.DecodeRuneInString(src[i:]); i < len(src) && (isNCNameStart(r) || r == '.') {
				return fail(i, "a numeric literal must be separated from what follows it")
			}
			out = append(out, token{kind: kind, pos: start, text: src[start:i]})
		case c == '"' || c == '\'':
			var b strings.Builder
			closed := false
			for i++; i < len(src); i++ {
				if src[i] == c {
					if i+1 < len(src) && src[i+1] == c {
						b.WriteByte(c)
						i++
						continue
					}
					closed = true
					i++
					break
				}
				b.WriteByte(src[i])
			}
			if !closed {
				return fail(start, "string literal is not closed")
			}
			out = append(out, token{kind: tString, pos: start, text: b.String()})
		case c == 'Q' && i+1 < len(src) && src[i+1] == '{':
			end := strings.IndexAny(src[i+2:], "{}")
			if end < 0 || src[i+2+end] != '}' {
				return fail(start, "braced URI literal is not closed")
			}
			uri := collapse(src[i+2 : i+2+end])
			i += end + 3
			if i < len(src) && src[i] == '*' {
				i++
				out = append(out, token{kind: tURIWild, pos: start, uri: uri})
				break
			}
			e := ncNameEnd(src, i)
			if e == i {
				return fail(i, "a local name is expected after the braced URI literal")
			}
			out = append(out, token{kind: tURIName, pos: start, uri: uri, local: src[i:e]})
			i = e
		case c == '*' && i+2 < len(src) && src[i+1] == ':' && src[i+2] != ':' && src[i+2] != '=' && ncNameEnd(src, i+2) > i+2:
			e := ncNameEnd(src, i+2)
			out = append(out, token{kind: tLocalWild, pos: start, local: src[i+2 : e]})
			i = e
		default:
			if e := ncNameEnd(src, i); e > i {
				t := token{kind: tName, pos: start, local: src[i:e]}
				i = e
				if i+1 < len(src) && src[i] == ':' {
					if src[i+1] == '*' {
						t = token{kind: tPrefixWild, pos: start, prefix: t.local}
						i += 2
					} else if e2 := ncNameEnd(src, i+1); e2 > i+1 {
						t.prefix, t.local = t.local, src[i+1:e2]
						i = e2
					}
				}
				out = append(out, t)
				break
			}
			sym := ""
			if i+1 < len(src) {
				two := src[i : i+2]
				for _, s := range symbols2 {
					if s == two {
						sym = s
						break
					}
				}
			}
			if sym == "" {
				if strings.IndexByte("()[]{},/|!=<>+-*?#:@$.", c) < 0 {
					return fail(i, "unexpected character")
				}
				sym = src[i : i+1]
			}
			i += len(sym)
			out = append(out, token{kind: tSym, pos: start, text: sym})
		}
	}
}
