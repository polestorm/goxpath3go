package xpath3

import (
	"strconv"
	"strings"
)

// Functions with regular expressions (F&O 3.1, 5.6): matches, replace, tokenize, analyze-string. The expression
// is compiled and matched by the engine chosen at compile time (regex_engine.go).

// maxCachedRegexes: this many compiled expressions are remembered by one evaluation.
const maxCachedRegexes = 256

// regex compiles an expression with flags or takes it from the memory of the evaluation.
func (c *evalCtx) regex(pattern, flags string) (compiledRegex, error) {
	key := flags + "\x00" + pattern
	if re, ok := c.d.regexes[key]; ok {
		return re, nil
	}
	// compilation is linear in the length of the pattern
	if err := c.step(len(pattern)/8 + 1); err != nil {
		return nil, err
	}
	re, err := compileRegex(pattern, flags)
	if err != nil {
		return nil, err
	}
	if c.d.regexes == nil || len(c.d.regexes) >= maxCachedRegexes {
		c.d.regexes = map[string]compiledRegex{}
	}
	c.d.regexes[key] = re
	return re, nil
}

// regexArgs: the expression from argument 1 and the flags from argument flagsAt (when present), with the cost of a pass over the input.
func regexArgs(c *evalCtx, a []Sequence, flagsAt int, input string, nonEmpty bool) (compiledRegex, error) {
	flags := ""
	if len(a) > flagsAt {
		flags = str(a[flagsAt])
	}
	re, err := c.regex(str(a[1]), flags)
	if err != nil {
		return nil, err
	}
	if nonEmpty {
		empty, err := re.MatchesEmpty()
		if err != nil {
			return nil, err
		}
		if empty {
			return nil, xerr("FORX0003", "the regular expression matches a zero-length string")
		}
	}
	if err := c.step(len(input)/4 + 1); err != nil {
		return nil, err
	}
	return re, nil
}

// replacement is a replacement string split into pieces: text or a group number (group ≥ 0).
type replacementPart struct {
	text  string
	group int
}

// parseReplacement splits the replacement string of fn:replace (F&O 5.6.4); groups is the number of groups of the expression.
func parseReplacement(s string, groups int) ([]replacementPart, *Error) {
	var parts []replacementPart
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			parts = append(parts, replacementPart{text: text.String(), group: -1})
			text.Reset()
		}
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\\':
			if i+1 >= len(s) || s[i+1] != '\\' && s[i+1] != '$' {
				return nil, xerr("FORX0004", "a backslash in the replacement string is followed by neither \\ nor $")
			}
			i++
			text.WriteByte(s[i])
		case '$':
			j := i + 1
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			if j == i+1 {
				return nil, xerr("FORX0004", "a $ in the replacement string is not followed by a digit")
			}
			// the longest number that is a group number; one digit is always a number
			end := i + 2
			n := int(s[i+1] - '0')
			for end < j {
				if m := n*10 + int(s[end]-'0'); m <= groups {
					n = m
					end++
					continue
				}
				break
			}
			flush()
			parts = append(parts, replacementPart{group: n})
			i = end - 1
		default:
			text.WriteByte(c)
		}
	}
	flush()
	return parts, nil
}

func init() {
	matches := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		input := str(a[0])
		re, err := regexArgs(c, a, 2, input, false)
		if err != nil {
			return nil, err
		}
		ok, err := re.MatchString(c, input)
		if err != nil {
			return nil, err
		}
		return seqBool(ok), nil
	}
	fn("matches", "xs:string?, xs:string", "xs:boolean", matches)
	fn("matches", "xs:string?, xs:string, xs:string", "xs:boolean", matches)

	replace := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		input := str(a[0])
		re, err := regexArgs(c, a, 3, input, true)
		if err != nil {
			return nil, err
		}
		var parts []replacementPart
		if len(a) > 3 && strings.Contains(str(a[3]), "q") {
			parts = []replacementPart{{text: str(a[2]), group: -1}}
		} else {
			var perr *Error
			if parts, perr = parseReplacement(str(a[2]), re.Groups()); perr != nil {
				return nil, perr
			}
		}
		var b strings.Builder
		last := 0
		found, err := re.FindAll(c, input)
		if err != nil {
			return nil, err
		}
		for _, m := range found {
			b.WriteString(input[last:m[0]])
			for _, p := range parts {
				switch {
				case p.group < 0:
					b.WriteString(p.text)
				case 2*p.group+1 < len(m) && m[2*p.group] >= 0:
					b.WriteString(input[m[2*p.group]:m[2*p.group+1]])
				}
			}
			last = m[1]
			if err := c.checkString(b.Len()); err != nil {
				return nil, err
			}
		}
		b.WriteString(input[last:])
		if err := c.checkString(b.Len()); err != nil {
			return nil, err
		}
		return seqStr(b.String()), nil
	}
	fn("replace", "xs:string?, xs:string, xs:string", "xs:string", replace)
	fn("replace", "xs:string?, xs:string, xs:string, xs:string", "xs:string", replace)

	tokenize := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		input := str(a[0])
		re, err := regexArgs(c, a, 2, input, true)
		if err != nil {
			return nil, err
		}
		if input == "" {
			return nil, nil
		}
		var out Sequence
		last := 0
		found, err := re.FindAll(c, input)
		if err != nil {
			return nil, err
		}
		for _, m := range found {
			out = append(out, String(input[last:m[0]]))
			last = m[1]
			if err := c.checkLen(len(out) + 1); err != nil {
				return nil, err
			}
		}
		return append(out, String(input[last:])), nil
	}
	fn("tokenize", "xs:string?, xs:string", "xs:string*", tokenize)
	fn("tokenize", "xs:string?, xs:string, xs:string", "xs:string*", tokenize)

	analyzeTree := func(c *evalCtx, s *staticCtx, a []Sequence, maxNodes int) (Sequence, error) {
		input := str(a[0])
		re, err := regexArgs(c, a, 2, input, true)
		if err != nil {
			return nil, err
		}
		b := NewBuilder(BuildOptions{MaxNodes: maxNodes})
		element := func(local string) error { return b.StartElement(NamespaceFn, local, "", nil) }
		if err := b.StartElement(NamespaceFn, "analyze-string-result", "", []Binding{{Prefix: "", URI: NamespaceFn}}); err != nil {
			return nil, err
		}
		nonMatch := func(text string) error {
			if text == "" {
				return nil
			}
			if err := element("non-match"); err != nil {
				return err
			}
			if err := b.Text(text); err != nil {
				return err
			}
			return b.EndElement()
		}
		last := 0
		found, err := re.FindAll(c, input)
		if err != nil {
			return nil, err
		}
		for _, m := range found {
			if err := c.step(len(m)); err != nil {
				return nil, err
			}
			if err := nonMatch(input[last:m[0]]); err != nil {
				return nil, err
			}
			if err := element("match"); err != nil {
				return nil, err
			}
			// Groups are nested as their parentheses are: open is the stack of numbers of open groups. A group that did not
			// take part, or whose remembered substring lies outside the enclosing group (a leftover from an
			// earlier repetition), has no element.
			pos := m[0]
			var open []int
			emitted := make([]bool, re.Groups()+1)
			closeTo := func(parent int) error {
				for len(open) > 0 && open[len(open)-1] != parent {
					end := m[2*open[len(open)-1]+1]
					open = open[:len(open)-1]
					if err := b.Text(input[pos:end]); err != nil {
						return err
					}
					pos = end
					if err := b.EndElement(); err != nil {
						return err
					}
				}
				return nil
			}
			for g := 1; g <= re.Groups(); g++ {
				start, end := m[2*g], m[2*g+1]
				parent := re.Parent(g)
				if start < 0 || parent != 0 && (!emitted[parent] || start < m[2*parent] || end > m[2*parent+1]) {
					continue
				}
				// after siblings are closed the position must not be ahead of the start of the group
				limit := pos
				for i := len(open) - 1; i >= 0 && open[i] != parent; i-- {
					limit = m[2*open[i]+1]
				}
				if start < limit {
					continue
				}
				if err := closeTo(parent); err != nil {
					return nil, err
				}
				if err := b.Text(input[pos:start]); err != nil {
					return nil, err
				}
				pos = start
				if err := element("group"); err != nil {
					return nil, err
				}
				if err := b.Attribute("", "nr", "", strconv.Itoa(g)); err != nil {
					return nil, err
				}
				open = append(open, g)
				emitted[g] = true
			}
			if err := closeTo(0); err != nil {
				return nil, err
			}
			if err := b.Text(input[pos:m[1]]); err != nil {
				return nil, err
			}
			if err := b.EndElement(); err != nil {
				return nil, err
			}
			last = m[1]
		}
		if err := nonMatch(input[last:]); err != nil {
			return nil, err
		}
		if err := b.EndElement(); err != nil {
			return nil, err
		}
		d, err := b.Document()
		if err != nil {
			return nil, err
		}
		return Sequence{d.Root().Child(0)}, c.chargeDocument(d)
	}
	analyze := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, byMemory := c.nodeLimit()
		out, err := analyzeTree(c, s, a, n)
		return out, c.nodesByMemory(err, byMemory)
	}
	fn("analyze-string", "xs:string?, xs:string", "element()", analyze)
	fn("analyze-string", "xs:string?, xs:string, xs:string", "element()", analyze)
}
