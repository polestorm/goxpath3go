// Package xregex translates XPath 3.1 regular expressions (F&O 3.1, 5.6.1: the XML Schema syntax with anchors,
// lazy quantifiers and capturing groups) into the RE2 syntax of the regexp package and matches strings with them
// in linear time.
//
// Character classes are computed explicitly as sets of ranges (class subtraction, complements relative to XML
// characters, Unicode categories and blocks, case variants with flag i), so only classes made of ranges, groups,
// quantifiers and anchors reach RE2. RE2 does not backtrack, so there are no back-references: an expression
// with \1 is valid, but this engine does not support it (CodeBackReference).
//
// The translator and the range sets come from goxsdgo (internal/regex); see docs/provenance.md.
package xregex

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/polestorm/goxmlgo/xmlchars"
)

// Error codes of expression compilation.
const (
	// CodeSyntax: the expression is not a valid XPath regular expression (FORX0002).
	CodeSyntax = "syntax"
	// CodeTooLarge: a valid expression that RE2 does not accept because of its size after expanding quantifiers.
	CodeTooLarge = "too-large"
	// CodeBackReference: a valid expression with a back-reference, which this engine does not support.
	CodeBackReference = "back-reference"
)

// maxRepeat is the largest quantifier {n,m} that regexp/syntax from the standard library accepts.
const maxRepeat = 1000

// maxExpansion limits the length of the RE2 expression after expanding large quantifiers (1 MiB of text).
const maxExpansion = 1 << 20

// maxProgram limits the estimated size of the RE2 program (the number of instructions after expanding quantifiers).
// The text length is not enough: the text X{1000} is short, but the program has 1000 copies of X (goxsdgo, KI-15).
const maxProgram = 1 << 20

// Error is an expression compilation error.
type Error struct {
	Code    string
	Offset  int // byte offset in the pattern (after removing white space for flag x)
	Message string
}

func (e *Error) Error() string { return e.Message }

// Flags are the flags of F&O 5.6.2.
type Flags struct {
	DotAll          bool // s
	MultiLine       bool // m
	CaseInsensitive bool // i
	Extended        bool // x
	Literal         bool // q
}

// ParseFlags reads a flags string; false when it contains a character that is not a flag (FORX0001).
func ParseFlags(s string) (Flags, bool) {
	var f Flags
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 's':
			f.DotAll = true
		case 'm':
			f.MultiLine = true
		case 'i':
			f.CaseInsensitive = true
		case 'x':
			f.Extended = true
		case 'q':
			f.Literal = true
		default:
			return f, false
		}
	}
	return f, true
}

// Regexp is a compiled expression.
type Regexp struct {
	re      *regexp.Regexp
	parents []int
	empty   bool
}

// Compile compiles an XPath expression with flags.
func Compile(pattern string, flags Flags) (*Regexp, *Error) {
	re2, parents, err := translate(pattern, flags)
	if err != nil {
		return nil, err
	}
	tree, perr := syntax.Parse(re2, syntax.Perl)
	if perr != nil {
		return nil, &Error{Code: CodeTooLarge, Message: perr.Error()}
	}
	if programSize(tree) > maxProgram {
		return nil, &Error{Code: CodeTooLarge, Message: "the regular expression is too large after expanding quantifiers"}
	}
	re, cerr := regexp.Compile(re2)
	if cerr != nil {
		return nil, &Error{Code: CodeTooLarge, Message: cerr.Error()}
	}
	return &Regexp{re: re, parents: parents, empty: re.MatchString("")}, nil
}

// programSize gives an upper estimate of the RE2 instruction count for tree re: a quantifier {n,m} is m copies of
// the subtree (n+1 with no upper bound), concatenation and alternation are a sum. The result saturates above maxProgram.
func programSize(re *syntax.Regexp) int {
	add := func(a, b int) int { return min(a+b, maxProgram+1) }
	mul := func(a, n int) int {
		if n != 0 && a > (maxProgram+1)/n {
			return maxProgram + 1
		}
		return min(a*n, maxProgram+1)
	}
	switch re.Op {
	case syntax.OpLiteral:
		return max(len(re.Rune), 1)
	case syntax.OpCapture, syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		return add(programSize(re.Sub[0]), 2)
	case syntax.OpRepeat:
		n := re.Max
		if n == -1 {
			n = re.Min + 1
		}
		return add(mul(programSize(re.Sub[0]), n), n)
	case syntax.OpConcat, syntax.OpAlternate:
		s := len(re.Sub)
		for _, sub := range re.Sub {
			s = add(s, programSize(sub))
		}
		return s
	}
	return 1
}

// MatchString reports whether some part of s matches the expression.
func (r *Regexp) MatchString(s string) bool { return r.re.MatchString(s) }

// MatchesEmpty reports whether the expression matches the empty string (FORX0003 in replace, tokenize, analyze-string).
func (r *Regexp) MatchesEmpty() bool { return r.empty }

// Groups returns the number of capturing groups.
func (r *Regexp) Groups() int { return len(r.parents) }

// Parent returns the number of the capturing group that directly contains group n (from 1); 0 when there is none.
func (r *Regexp) Parent(n int) int { return r.parents[n-1] }

// FindAll returns the successive non-overlapping matches in s: for each, pairs of byte indexes of the whole
// match and of the groups (−1 when a group did not take part).
func (r *Regexp) FindAll(s string) [][]int { return r.re.FindAllStringSubmatchIndex(s, -1) }

// Translate returns an RE2 expression equivalent to the XPath expression.
func Translate(pattern string, flags Flags) (string, *Error) {
	re2, _, err := translate(pattern, flags)
	return re2, err
}

// translate also returns, for each capturing group, the number of its parent group (0 when there is none).
func translate(pattern string, flags Flags) (string, []int, *Error) {
	if !utf8.ValidString(pattern) {
		return "", nil, &Error{Code: CodeSyntax, Message: "the regular expression is not valid UTF-8"}
	}
	var b strings.Builder
	if flags.Literal {
		for _, c := range pattern {
			writeSet(&b, charSet(c, flags.CaseInsensitive))
		}
		return b.String(), nil, nil
	}
	if flags.Extended {
		pattern = stripSpace(pattern)
	}
	p := &parser{src: pattern, flags: flags}
	if _, err := p.regExp(&b); err != nil {
		return "", nil, err
	}
	if p.pos < len(p.src) {
		return "", nil, p.fail("unexpected %q", p.peek())
	}
	if b.Len() > maxExpansion {
		return "", nil, &Error{Code: CodeTooLarge, Message: "the regular expression is too large after expanding quantifiers"}
	}
	return b.String(), p.parents, nil
}

// stripSpace removes white space outside character class expressions (flag x).
func stripSpace(s string) string {
	var b strings.Builder
	depth := 0
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if depth == 0 && (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
			continue
		}
		b.WriteByte(c)
		switch {
		case escaped:
			escaped = false
		case c == '\\':
			escaped = true
		case c == '[':
			depth++
		case c == ']' && depth > 0:
			depth--
		}
	}
	return b.String()
}

type parser struct {
	src   string
	pos   int
	depth int
	flags Flags
	// groups: the number of capturing groups opened so far; closed[n]: group n is already closed
	groups int
	closed []bool
	// parents[n-1]: the parent group of group n; open: the stack of open capturing groups
	parents []int
	open    []int
}

func (p *parser) fail(format string, args ...any) *Error {
	return &Error{Code: CodeSyntax, Offset: p.pos, Message: fmt.Sprintf(format, args...)}
}

func (p *parser) eof() bool { return p.pos >= len(p.src) }

func (p *parser) peek() rune {
	c, _ := p.decode(p.pos)
	return c
}

func (p *parser) peekAt(n int) rune {
	pos := p.pos
	for ; n > 0 && pos < len(p.src); n-- {
		_, w := p.decode(pos)
		pos += w
	}
	c, _ := p.decode(pos)
	return c
}

func (p *parser) next() rune {
	c, w := p.decode(p.pos)
	p.pos += w
	return c
}

// decode reads the character at position pos; returns -1 at the end.
func (p *parser) decode(pos int) (rune, int) {
	if pos >= len(p.src) {
		return -1, 0
	}
	return utf8.DecodeRuneInString(p.src[pos:])
}

// regExp ::= branch ( '|' branch )*. Returns the largest product of quantifiers nested in the expression
// (regexp/syntax rejects a product greater than 1000).
func (p *parser) regExp(b *strings.Builder) (int, *Error) {
	prod, err := p.branch(b)
	if err != nil {
		return 0, err
	}
	for !p.eof() && p.peek() == '|' {
		p.next()
		b.WriteByte('|')
		q, err := p.branch(b)
		if err != nil {
			return 0, err
		}
		prod = max(prod, q)
	}
	return prod, nil
}

// branch ::= piece*
func (p *parser) branch(b *strings.Builder) (int, *Error) {
	prod := 1
	for !p.eof() {
		c := p.peek()
		if c == '|' || c == ')' {
			break
		}
		q, err := p.piece(b)
		if err != nil {
			return 0, err
		}
		prod = max(prod, q)
	}
	return prod, nil
}

// piece ::= atom quantifier?; quantifier ::= ( [?*+] | '{' quantity '}' ) '?'?
func (p *parser) piece(b *strings.Builder) (int, *Error) {
	var atom strings.Builder
	groupsBefore := p.groups
	prod, err := p.atom(&atom)
	if err != nil {
		return 0, err
	}
	x := atom.String()
	if p.eof() {
		b.WriteString(x)
		return prod, nil
	}
	lazy := func() string {
		if !p.eof() && p.peek() == '?' {
			p.next()
			return "?"
		}
		return ""
	}
	switch p.peek() {
	case '?', '*', '+':
		q := string(p.next())
		b.WriteString("(?:" + x + ")" + q + lazy())
		return prod, nil
	case '{':
		start := p.pos
		min, max, err := p.quantity()
		if err != nil {
			return 0, err
		}
		count := min
		if max > min {
			count = max
		}
		// expanding by copies would duplicate capturing groups, so we do not do it with groups
		captures := p.groups > groupsBefore && count*prod > maxRepeat
		if captures || !repeatFits(len(x), prod, min, max) || b.Len() > maxExpansion {
			return 0, &Error{Code: CodeTooLarge, Offset: start, Message: "a quantifier of the regular expression is too large"}
		}
		return emitRepeat(b, x, prod, min, max, lazy()), nil
	}
	b.WriteString(x)
	return prod, nil
}

// quantity reads '{' quantity '}': {n}, {n,} or {n,m} with n <= m. max == -1 means no upper bound.
func (p *parser) quantity() (int, int, *Error) {
	p.next() // '{'
	num := func() (int, *Error) {
		start := p.pos
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
			p.next()
		}
		if start == p.pos {
			return 0, p.fail("a quantifier needs a number")
		}
		v, err := strconv.Atoi(p.src[start:p.pos])
		if err != nil || v > 1<<30 {
			return 0, &Error{Code: CodeTooLarge, Offset: start, Message: "a quantifier of the regular expression is too large"}
		}
		return v, nil
	}
	n, err := num()
	if err != nil {
		return 0, 0, err
	}
	m := n
	if !p.eof() && p.peek() == ',' {
		p.next()
		if !p.eof() && p.peek() == '}' {
			m = -1
		} else if m, err = num(); err != nil {
			return 0, 0, err
		}
	}
	if p.eof() || p.next() != '}' {
		return 0, 0, p.fail("a quantifier is not closed")
	}
	if m != -1 && m < n {
		return 0, 0, p.fail("the quantifier {%d,%d} has its maximum below its minimum", n, m)
	}
	return n, m, nil
}

// repeatFits reports whether the expansion of X{n,m} by emitRepeat fits in maxExpansion.
func repeatFits(size, inner, n, m int) bool {
	count := max(n, m)
	if count == 0 || count*inner <= maxRepeat {
		return true
	}
	var copies int
	switch {
	case inner == 1 && m == -1:
		copies = (n+maxRepeat-1)/maxRepeat + 1
	case inner == 1:
		copies = (n+maxRepeat-1)/maxRepeat + (m-n+maxRepeat-1)/maxRepeat
	case m == -1:
		copies = n + 1
	default:
		copies = m
	}
	return copies <= maxExpansion/(size+8)
}

// emitRepeat writes X{n,m} in the syntax RE2 accepts; lazy is "?" for a lazy quantifier. Quantifiers up to 1000
// pass through directly. Larger ones are split: X{0,2500} ≡ X{0,1000}X{0,1000}X{0,500}. When X itself contains a
// quantifier and the product would exceed 1000, the outer quantifier is expanded into a concatenation of copies of X.
func emitRepeat(b *strings.Builder, x string, inner, n, m int, lazy string) int {
	g := "(?:" + x + ")"
	count := n
	if m > n {
		count = m
	}
	if count == 0 {
		// X{0} and X{0,0}: only the empty string.
		b.WriteString("(?:)")
		return 1
	}
	if count*inner <= maxRepeat {
		switch {
		case m == -1:
			fmt.Fprintf(b, "%s{%d,}%s", g, n, lazy)
		case m == n:
			fmt.Fprintf(b, "%s{%d}%s", g, n, lazy)
		default:
			fmt.Fprintf(b, "%s{%d,%d}%s", g, n, m, lazy)
		}
		return count * inner
	}
	if inner == 1 {
		limit := maxRepeat
		for left := n; left > 0; left -= limit {
			fmt.Fprintf(b, "%s{%d}", g, min(left, limit))
		}
		if m == -1 {
			b.WriteString(g + "*" + lazy)
			return limit
		}
		for left := m - n; left > 0; left -= limit {
			fmt.Fprintf(b, "%s{0,%d}%s", g, min(left, limit), lazy)
		}
		return limit
	}
	for i := 0; i < n; i++ {
		b.WriteString(g)
	}
	if m == -1 {
		b.WriteString(g + "*" + lazy)
		return inner
	}
	for i := n; i < m; i++ {
		b.WriteString(g + "?" + lazy)
	}
	return inner
}

// atom ::= Char | charClass | '(' '?:'? regExp ')' | backReference
func (p *parser) atom(b *strings.Builder) (int, *Error) {
	c := p.peek()
	switch c {
	case '(':
		p.next()
		p.depth++
		if p.depth > maxRepeat {
			return 0, &Error{Code: CodeTooLarge, Offset: p.pos, Message: "the groups of the regular expression are nested too deeply"}
		}
		number := 0
		if strings.HasPrefix(p.src[p.pos:], "?:") {
			p.pos += 2
			b.WriteString("(?:")
		} else {
			if p.peek() == '?' {
				return 0, p.fail("unexpected ? after (")
			}
			p.groups++
			number = p.groups
			p.closed = append(p.closed, false)
			parent := 0
			if len(p.open) > 0 {
				parent = p.open[len(p.open)-1]
			}
			p.parents = append(p.parents, parent)
			p.open = append(p.open, number)
			b.WriteString("(")
		}
		prod, err := p.regExp(b)
		if err != nil {
			return 0, err
		}
		if p.eof() || p.next() != ')' {
			return 0, p.fail("a group is not closed")
		}
		if number > 0 {
			p.closed[number-1] = true
			p.open = p.open[:len(p.open)-1]
		}
		p.depth--
		b.WriteString(")")
		return prod, nil
	case '[':
		p.next()
		set, err := p.charClassExpr()
		if err != nil {
			return 0, err
		}
		writeSet(b, set)
		return 1, nil
	case '.':
		p.next()
		if p.flags.DotAll {
			writeSet(b, xmlChars)
		} else {
			writeSet(b, rangeSet{{'\n', '\n'}, {'\r', '\r'}}.complement())
		}
		return 1, nil
	case '^':
		p.next()
		if p.flags.MultiLine {
			b.WriteString(`(?m:^)`)
		} else {
			b.WriteString(`\A`)
		}
		return 1, nil
	case '$':
		p.next()
		if p.flags.MultiLine {
			b.WriteString(`(?m:$)`)
		} else {
			b.WriteString(`\z`)
		}
		return 1, nil
	case '\\':
		if d := p.peekAt(1); d >= '1' && d <= '9' {
			return 0, p.backReference()
		}
		set, single, err := p.escape()
		if err != nil {
			return 0, err
		}
		if single >= 0 {
			set = charSet(single, p.flags.CaseInsensitive)
		}
		writeSet(b, set)
		return 1, nil
	case '?', '*', '+', ')', '{', '}', ']', '|':
		return 0, p.fail("unexpected %q", c)
	}
	p.next()
	if !xmlChars.contains(c) {
		return 0, p.fail("the character %U is not an XML character", c)
	}
	writeSet(b, charSet(c, p.flags.CaseInsensitive))
	return 1, nil
}

// backReference reads \N and checks it (F&O 5.6.1.4); the result is always an error: syntax or unsupported.
func (p *parser) backReference() *Error {
	start := p.pos
	p.next() // '\'
	n := int(p.next() - '0')
	// further digits belong to the reference as long as a group with that number is already open
	for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
		if m := n*10 + int(p.peek()-'0'); m <= p.groups {
			n = m
			p.next()
			continue
		}
		break
	}
	if n > p.groups || !p.closed[n-1] {
		p.pos = start
		return p.fail("the back-reference \\%d refers to a group that is not there or not closed yet", n)
	}
	return &Error{Code: CodeBackReference, Offset: start, Message: "back-references are not supported by this regular expression engine"}
}

// escape reads charClassEsc after '\'. For a single character (SingleCharEsc) it returns it in single, for
// classes it returns the set and single == -1.
func (p *parser) escape() (rangeSet, rune, *Error) {
	p.next() // '\'
	if p.eof() {
		return nil, 0, p.fail("a backslash ends the regular expression")
	}
	c := p.next()
	switch c {
	case 'n':
		return nil, '\n', nil
	case 'r':
		return nil, '\r', nil
	case 't':
		return nil, '\t', nil
	case '\\', '|', '.', '?', '*', '+', '(', ')', '{', '}', '-', '[', ']', '^', '$':
		return nil, c, nil
	case 's':
		return spaceSet, -1, nil
	case 'S':
		return spaceSet.complement(), -1, nil
	case 'i':
		return nameStart(), -1, nil
	case 'I':
		return nameStart().complement(), -1, nil
	case 'c':
		return nameChar(), -1, nil
	case 'C':
		return nameChar().complement(), -1, nil
	case 'd':
		return category("Nd"), -1, nil
	case 'D':
		return category("Nd").complement(), -1, nil
	case 'w':
		return wordSet(), -1, nil
	case 'W':
		return wordSet().complement(), -1, nil
	case 'p', 'P':
		if p.eof() || p.next() != '{' {
			return nil, 0, p.fail(`\%c needs {`, c)
		}
		end := strings.IndexByte(p.src[p.pos:], '}')
		if end < 0 {
			return nil, 0, p.fail(`\%c{ is not closed`, c)
		}
		name := p.src[p.pos : p.pos+end]
		set, ok := property(name)
		if !ok {
			return nil, 0, p.fail("unknown character property %q", name)
		}
		p.pos += end + 1
		if c == 'P' {
			set = set.complement()
		}
		return set, -1, nil
	}
	p.pos--
	return nil, 0, p.fail("unknown escape \\%c", c)
}

// charClassExpr ::= '[' charGroup ']'; '[' already read.
// charGroup ::= posCharGroup | negCharGroup | charClassSub
//
// With flag i, characters and ranges (chars) get case variants, classes from escapes do not (F&O 5.6.2).
func (p *parser) charClassExpr() (rangeSet, *Error) {
	negative := false
	if p.peek() == '^' {
		p.next()
		negative = true
	}
	var chars, classes rangeSet
	finish := func() rangeSet {
		chars = chars.normalize().intersect(xmlChars)
		if p.flags.CaseInsensitive {
			chars = caseClosure(chars)
		}
		set := chars.union(classes)
		if negative {
			set = set.complement()
		}
		return set
	}
	first := true
	for {
		if p.eof() {
			return nil, p.fail("a character class is not closed")
		}
		c := p.peek()
		if c == ']' {
			if first {
				return nil, p.fail("an empty character class")
			}
			p.next()
			break
		}
		if c == '-' {
			switch next := p.peekAt(1); {
			case next == '[' && !first:
				// charClassSub: group '-' charClassExpr ']'
				p.next()
				p.next()
				sub, err := p.charClassExpr()
				if err != nil {
					return nil, err
				}
				if p.eof() || p.next() != ']' {
					return nil, p.fail("a character class subtraction must end the class")
				}
				return finish().subtract(sub), nil
			case first || next == ']' || (next == '-' && p.peekAt(2) == '['):
				// '-' is an ordinary character only at the start or at the end of a group (also just before a subtraction)
				p.next()
				chars = append(chars, struct{ lo, hi rune }{'-', '-'})
				first = false
				continue
			default:
				// '-' after a range or after a class cannot start a range, so it is a character (XSD 1.1)
				p.next()
				chars = append(chars, struct{ lo, hi rune }{'-', '-'})
				continue
			}
		}
		var lo rune
		switch {
		case c == '\\':
			esc, single, err := p.escape()
			if err != nil {
				return nil, err
			}
			if single < 0 {
				classes = classes.union(esc)
				first = false
				continue
			}
			lo = single
		case c == '[':
			return nil, p.fail("an unescaped [ inside a character class")
		default:
			p.next()
			if !xmlChars.contains(c) {
				return nil, p.fail("the character %U is not an XML character", c)
			}
			lo = c
		}
		hi := lo
		// seRange ::= charOrEsc '-' charOrEsc, unless '-' ends the group or starts a subtraction.
		if p.peek() == '-' && p.peekAt(1) != ']' && p.peekAt(1) != '[' && p.peekAt(1) != -1 {
			p.next()
			e := p.peek()
			switch e {
			case '\\':
				_, single, err := p.escape()
				if err != nil {
					return nil, err
				}
				if single < 0 {
					return nil, p.fail("the end of a range must be a single character")
				}
				hi = single
			default:
				p.next()
				if !xmlChars.contains(e) {
					return nil, p.fail("the character %U is not an XML character", e)
				}
				hi = e
			}
			if hi < lo {
				return nil, p.fail("the range %q-%q is reversed", lo, hi)
			}
		}
		chars = append(chars, struct{ lo, hi rune }{lo, hi})
		first = false
	}
	return finish(), nil
}

var spaceSet = rangeSet{{'\t', '\n'}, {'\r', '\r'}, {' ', ' '}}

// charSet is the set of one character, with flag i together with its case variants.
func charSet(c rune, fold bool) rangeSet {
	s := rangeSet{{c, c}}
	if fold {
		for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
			s = append(s, struct{ lo, hi rune }{f, f})
		}
		s = s.normalize()
	}
	return s
}

var (
	foldOnce sync.Once
	foldable []rune // ascending: characters that have another case variant
)

// caseClosure adds to the set the case variants of its characters (F&O 5.6.2, flag i). The variants are the
// characters in the same orbit of simple case folding (unicode.SimpleFold).
func caseClosure(s rangeSet) rangeSet {
	foldOnce.Do(func() {
		for c := rune(0); c <= unicode.MaxRune; c++ {
			if unicode.SimpleFold(c) != c {
				foldable = append(foldable, c)
			}
		}
	})
	out := append(rangeSet(nil), s...)
	for _, r := range s {
		i := sort.Search(len(foldable), func(i int) bool { return foldable[i] >= r.lo })
		for ; i < len(foldable) && foldable[i] <= r.hi; i++ {
			c := foldable[i]
			for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
				out = append(out, struct{ lo, hi rune }{f, f})
			}
		}
	}
	return out.normalize()
}

var (
	namesOnce             sync.Once
	nameStart5, nameChar5 rangeSet
)

func names() {
	namesOnce.Do(func() {
		nameStart5 = fromRanges(xmlchars.NameStart5)
		nameChar5 = nameStart5.union(fromRanges(xmlchars.NameCharExtra5))
	})
}

// nameStart is \i, nameChar is \c: name characters according to XML 1.0 Fifth Edition (productions [4] and [4a]).
func nameStart() rangeSet { names(); return nameStart5 }
func nameChar() rangeSet  { names(); return nameChar5 }

func fromRanges(rs [][2]rune) rangeSet {
	s := make(rangeSet, len(rs))
	for i, r := range rs {
		s[i].lo, s[i].hi = r[0], r[1]
	}
	return s.normalize()
}

func wordSet() rangeSet {
	// \w ≡ [#x0000-#x10FFFF]-[\p{P}\p{Z}\p{C}]
	return xmlChars.subtract(category("P").union(category("Z")).union(category("C")))
}

// category returns the set of characters of a Unicode general category according to the tables of Go's standard
// library. "C" and "Cn" we compute ourselves: older Go versions do not have unassigned characters (Cn) in the tables.
func category(name string) rangeSet {
	categoryOnce.Do(func() {
		categoryCache = map[string]rangeSet{}
		for n := range categoryNames {
			categoryCache[n] = computeCategory(n)
		}
	})
	return categoryCache[name]
}

var (
	categoryOnce  sync.Once
	categoryCache map[string]rangeSet
)

func computeCategory(name string) rangeSet {
	switch name {
	case "Cn":
		var assigned rangeSet
		for n, t := range unicode.Categories {
			if len(n) == 2 && n != "Cn" {
				assigned = assigned.union(fromTable(t))
			}
		}
		return assigned.complement()
	case "C":
		return fromTable(unicode.Cc).union(fromTable(unicode.Cf)).union(fromTable(unicode.Co)).union(computeCategory("Cn")).intersect(xmlChars)
	}
	t, ok := unicode.Categories[name]
	if !ok {
		return nil
	}
	return fromTable(t).intersect(xmlChars)
}

// categoryNames are the IsCategory values of XML Schema Part 2, appendix F.
var categoryNames = map[string]bool{
	"L": true, "Lu": true, "Ll": true, "Lt": true, "Lm": true, "Lo": true,
	"M": true, "Mn": true, "Mc": true, "Me": true,
	"N": true, "Nd": true, "Nl": true, "No": true,
	"P": true, "Pc": true, "Pd": true, "Ps": true, "Pe": true, "Pi": true, "Pf": true, "Po": true,
	"Z": true, "Zs": true, "Zl": true, "Zp": true,
	"S": true, "Sm": true, "Sc": true, "Sk": true, "So": true,
	"C": true, "Cc": true, "Cf": true, "Co": true, "Cn": true,
}

func property(name string) (rangeSet, bool) {
	if categoryNames[name] {
		return category(name), true
	}
	if block, ok := strings.CutPrefix(name, "Is"); ok {
		// surrogate blocks are empty, because their characters do not occur in XPath strings
		set, ok := unicodeBlocks[block]
		return set.intersect(xmlChars), ok
	}
	return nil, false
}

// writeSet writes the set as an RE2 class with explicit ranges. An empty set matches nothing.
func writeSet(b *strings.Builder, s rangeSet) {
	if len(s) == 0 {
		b.WriteString(`[^\x00-\x{10FFFF}]`)
		return
	}
	b.WriteByte('[')
	for _, r := range s {
		fmt.Fprintf(b, `\x{%X}`, r.lo)
		if r.hi != r.lo {
			fmt.Fprintf(b, `-\x{%X}`, r.hi)
		}
	}
	b.WriteByte(']')
}
