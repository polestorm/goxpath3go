package xpath3

import (
	"github.com/polestorm/goxpath3go/internal/xnorm"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Collations (F&O 5.3).
const (
	collationCodepoint = "http://www.w3.org/2005/xpath-functions/collation/codepoint"
	collationHTMLASCII = "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive"
	collationUCA       = "http://www.w3.org/2013/collation/UCA"
)

// collator compares strings by a collation; key gives a string that is equal for strings equal in the collation.
type collator struct {
	compare func(a, b string) int
	key     func(s string) string
	// substring: the collation allows searching for substrings (contains, starts-with, …)
	codepoint bool
}

var codepointCollator = &collator{compare: strings.Compare, key: func(s string) string { return s }, codepoint: true}

func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

var htmlASCIICollator = &collator{
	compare: func(a, b string) int { return strings.Compare(asciiLower(a), asciiLower(b)) },
	key:     asciiLower,
}

// findCollation returns the collation with the given URI. The UCA family is replaced by the codepoint collation
// unless the URI forbids the replacement (fallback=no): there is no real UCA (ADR 0001, point 4).
func findCollation(uri string) (*collator, *Error) {
	switch uri {
	case collationCodepoint:
		return codepointCollator, nil
	case collationHTMLASCII:
		return htmlASCIICollator, nil
	}
	if rest, ok := strings.CutPrefix(uri, collationUCA); ok && (rest == "" || rest[0] == '?') {
		coll := codepointCollator
		for _, param := range strings.Split(strings.TrimPrefix(rest, "?"), ";") {
			switch param {
			case "fallback=no":
				return nil, xerr("FOCH0002", "the Unicode Collation Algorithm is not supported and the collation forbids a fallback")
			case "strength=primary", "strength=1", "strength=secondary", "strength=2":
				coll = foldCollator
			}
		}
		return coll, nil
	}
	return nil, xerr("FOCH0002", "unknown collation "+strconv.Quote(uri))
}

// defaultCollator is the default collation of the static context (CompileOptions.DefaultCollation).
func defaultCollator(s *staticCtx) *collator {
	if s != nil && s.coll != nil {
		return s.coll
	}
	return codepointCollator
}

// collationArg returns the collation from argument number i (if the function was called with it) or the default.
func collationArg(s *staticCtx, a []Sequence, i int) (*collator, error) {
	if len(a) <= i {
		return defaultCollator(s), nil
	}
	uri := str(a[i])
	if !isAbsoluteURI(uri) && s != nil && s.baseURI != "" {
		uri = resolveURI(uri, s.baseURI)
	}
	coll, err := findCollation(uri)
	if err != nil {
		return nil, err
	}
	return coll, nil
}

// substringCollation: like collationArg, but the collation must allow searching for substrings.
func substringCollation(s *staticCtx, a []Sequence, i int) (*collator, error) {
	coll, err := collationArg(s, a, i)
	if err != nil {
		return nil, err
	}
	return coll, nil
}

// isXMLChar: a character allowed in XML 1.0.
func isXMLChar(r rune) bool {
	return r == 0x9 || r == 0xA || r == 0xD || r >= 0x20 && r <= 0xD7FF || r >= 0xE000 && r <= 0xFFFD || r >= 0x10000 && r <= 0x10FFFF
}

func normalizeSpace(s string) string { return collapse(s) }

// xmlFields splits a string into parts separated by XML white space (space, tab, end of line).
func xmlFields(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' })
}

// foldCollator compares case-insensitively: it replaces the UCA collation with strength primary or
// secondary (there is no real UCA; diacritics are still distinguished).
var foldCollator = &collator{
	compare: func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) },
	key:     strings.ToLower,
}

func init() {
	fn("codepoints-to-string", "xs:integer*", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var b strings.Builder
		for _, it := range a[0] {
			v := it.(Atomic)
			if v.big != nil || v.i < 0 || v.i > 0x10FFFF || !isXMLChar(rune(v.i)) {
				return nil, xerr("FOCH0001", "code point "+v.String()+" is not an XML character")
			}
			b.WriteRune(rune(v.i))
		}
		return seqStr(b.String()), c.checkString(b.Len())
	})
	fn("string-to-codepoints", "xs:string?", "xs:integer*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in := str(a[0])
		if in == "" {
			return nil, nil
		}
		// we check the length and memory of the result before building it
		n := utf8.RuneCountInString(in)
		if err := c.checkLen(n); err != nil {
			return nil, err
		}
		if err := c.checkMem(int64(n) * memItem); err != nil {
			return nil, err
		}
		out := make(Sequence, 0, n)
		for _, r := range in {
			out = append(out, Integer(int64(r)))
		}
		return out, nil
	})
	compare := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 2)
		if err != nil || len(a[0]) == 0 || len(a[1]) == 0 {
			return nil, err
		}
		return seqInt(coll.compare(str(a[0]), str(a[1]))), nil
	}
	fn("compare", "xs:string?, xs:string?", "xs:integer?", compare)
	fn("compare", "xs:string?, xs:string?, xs:string", "xs:integer?", compare)
	fn("codepoint-equal", "xs:string?, xs:string?", "xs:boolean?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 || len(a[1]) == 0 {
			return nil, nil
		}
		return seqBool(str(a[0]) == str(a[1])), nil
	})
	stringJoin := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		sep := ""
		if len(a) > 1 {
			sep = str(a[1])
		}
		var b strings.Builder
		for i, it := range a[0] {
			if i > 0 {
				b.WriteString(sep)
			}
			b.WriteString(it.(Atomic).String())
			if err := c.checkString(b.Len()); err != nil {
				return nil, err
			}
		}
		return seqStr(b.String()), nil
	}
	fn("string-join", "xs:anyAtomicType*", "xs:string", stringJoin)
	fn("string-join", "xs:anyAtomicType*, xs:string", "xs:string", stringJoin)
	substring := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in := str(a[0])
		start := roundHalf(a[1][0].(Atomic).f)
		end := 0.0
		bounded := len(a) > 2
		if bounded {
			end = start + roundHalf(a[2][0].(Atomic).f)
		}
		// the characters at positions p for which start <= p (and p < end)
		if start != start || bounded && end != end {
			return seqStr(""), nil
		}
		from, to := -1, len(in)
		pos := 0
		for i := range in {
			pos++
			p := float64(pos)
			if from < 0 && p >= start {
				from = i
			}
			if bounded && p >= end {
				to = i
				break
			}
		}
		if from < 0 || from >= to {
			return seqStr(""), nil
		}
		return seqStr(in[from:to]), nil
	}
	fn("substring", "xs:string?, xs:double", "xs:string", substring)
	fn("substring", "xs:string?, xs:double, xs:double", "xs:string", substring)
	contextString := func(c *evalCtx) (string, error) {
		it, err := c.contextItem()
		if err != nil {
			return "", err
		}
		v, xe := itemString(it)
		if xe != nil {
			return "", xe
		}
		return v, nil
	}
	fn("string-length", "", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		v, err := contextString(c)
		if err != nil {
			return nil, err
		}
		return seqInt(utf8.RuneCountInString(v)), nil
	}).focus = true
	fn("string-length", "xs:string?", "xs:integer", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqInt(utf8.RuneCountInString(str(a[0]))), nil
	})
	fn("normalize-space", "", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		v, err := contextString(c)
		if err != nil {
			return nil, err
		}
		return seqStr(normalizeSpace(v)), nil
	}).focus = true
	fn("normalize-space", "xs:string?", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return seqStr(normalizeSpace(str(a[0]))), nil
	})
	normalize := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in, form := str(a[0]), "NFC"
		if len(a) > 1 {
			form = strings.ToUpper(normalizeSpace(str(a[1])))
		}
		var f xnorm.Form
		switch form {
		case "":
			return seqStr(in), nil
		case "NFC":
			f = xnorm.NFC
		case "NFD":
			f = xnorm.NFD
		case "NFKC":
			f = xnorm.NFKC
		case "NFKD":
			f = xnorm.NFKD
		default:
			return nil, xerr("FOCH0003", "fn:normalize-unicode: the normalization form "+strconv.Quote(form)+" is not supported")
		}
		if err := c.step(len(in)/4 + 1); err != nil {
			return nil, err
		}
		out := xnorm.String(in, f)
		if err := c.checkString(len(out)); err != nil {
			return nil, err
		}
		return seqStr(out), nil
	}
	fn("normalize-unicode", "xs:string?", "xs:string", normalize)
	fn("normalize-unicode", "xs:string?, xs:string", "xs:string", normalize)
	collationKey := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 1)
		if err != nil {
			return nil, err
		}
		// the collation key is a string whose UTF-8 bytes sort the same way as the strings in this collation
		return Sequence{Atomic{typ: TypeBase64Binary, s: coll.key(str(a[0]))}}, nil
	}
	fn("collation-key", "xs:string", "xs:base64Binary", collationKey)
	fn("collation-key", "xs:string, xs:string", "xs:base64Binary", collationKey)
	fn("upper-case", "xs:string?", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in := str(a[0])
		if strings.ContainsRune(in, 'ß') {
			// the only full mapping we have here; the rest of SpecialCasing waits for our own Unicode tables
			in = strings.ReplaceAll(in, "ß", "SS")
		}
		return seqStr(strings.ToUpper(in)), nil
	})
	fn("lower-case", "xs:string?", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		in := str(a[0])
		if strings.ContainsRune(in, 'İ') {
			in = strings.ReplaceAll(in, "İ", "i\u0307")
		}
		return seqStr(strings.ToLower(in)), nil
	})
	fn("translate", "xs:string?, xs:string, xs:string", "xs:string", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		from, to := []rune(str(a[1])), []rune(str(a[2]))
		return seqStr(strings.Map(func(r rune) rune {
			for i, f := range from {
				if f == r {
					if i < len(to) {
						return to[i]
					}
					return -1
				}
			}
			return r
		}, str(a[0]))), nil
	})
	// Functions that search for substrings: the html-ascii collation compares after lowercasing ASCII letters.
	sub := func(f func(in, pat string, fold bool, at, n int) Sequence) implFunc {
		return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			coll, err := substringCollation(s, a, 2)
			if err != nil {
				return nil, err
			}
			in, pat := str(a[0]), str(a[1])
			if coll == foldCollator {
				// the result of substring-before and substring-after is taken from the string after the letter conversion:
				// the lengths may differ from the original only for a few characters outside ASCII
				if li, lp := strings.ToLower(in), strings.ToLower(pat); len(li) == len(in) {
					i := strings.Index(li, lp)
					return f(in, pat, false, i, len(lp)), nil
				}
			}
			return f(in, pat, coll == htmlASCIICollator, -2, 0), nil
		}
	}
	index := func(in, pat string, fold bool, at int) int {
		if at != -2 {
			return at
		}
		if fold {
			return strings.Index(asciiLower(in), asciiLower(pat))
		}
		return strings.Index(in, pat)
	}
	contains := sub(func(in, pat string, fold bool, at, n int) Sequence { return seqBool(index(in, pat, fold, at) >= 0) })
	startsWith := sub(func(in, pat string, fold bool, at, n int) Sequence {
		if at != -2 {
			in, pat = strings.ToLower(in), strings.ToLower(pat)
		} else if fold {
			in, pat = asciiLower(in), asciiLower(pat)
		}
		return seqBool(strings.HasPrefix(in, pat))
	})
	endsWith := sub(func(in, pat string, fold bool, at, n int) Sequence {
		if at != -2 {
			in, pat = strings.ToLower(in), strings.ToLower(pat)
		} else if fold {
			in, pat = asciiLower(in), asciiLower(pat)
		}
		return seqBool(strings.HasSuffix(in, pat))
	})
	before := sub(func(in, pat string, fold bool, at, n int) Sequence {
		i := index(in, pat, fold, at)
		if i < 0 {
			return seqStr("")
		}
		return seqStr(in[:i])
	})
	after := sub(func(in, pat string, fold bool, at, n int) Sequence {
		i := index(in, pat, fold, at)
		if i < 0 {
			return seqStr("")
		}
		if at == -2 {
			n = len(pat)
		}
		return seqStr(in[i+n:])
	})
	for name, f := range map[string]implFunc{"contains": contains, "starts-with": startsWith, "ends-with": endsWith} {
		fn(name, "xs:string?, xs:string?", "xs:boolean", f)
		fn(name, "xs:string?, xs:string?, xs:string", "xs:boolean", f)
	}
	for name, f := range map[string]implFunc{"substring-before": before, "substring-after": after} {
		fn(name, "xs:string?, xs:string?", "xs:string", f)
		fn(name, "xs:string?, xs:string?, xs:string", "xs:string", f)
	}
	fn("tokenize", "xs:string?", "xs:string*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		fields := xmlFields(str(a[0]))
		out := make(Sequence, len(fields))
		for i, f := range fields {
			out[i] = String(f)
		}
		return out, nil
	})
	containsToken := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		coll, err := collationArg(s, a, 2)
		if err != nil {
			return nil, err
		}
		token := collapse(str(a[1]))
		if token == "" {
			return seqBool(false), nil
		}
		for _, it := range a[0] {
			for _, f := range xmlFields(it.(Atomic).s) {
				if coll.compare(f, token) == 0 {
					return seqBool(true), nil
				}
			}
		}
		return seqBool(false), nil
	}
	fn("contains-token", "xs:string*, xs:string", "xs:boolean", containsToken)
	fn("contains-token", "xs:string*, xs:string, xs:string", "xs:boolean", containsToken)

	// Addresses (F&O 6).
	escape := func(keep func(c byte) bool) implFunc {
		return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			in := str(a[0])
			var b strings.Builder
			for i := 0; i < len(in); i++ {
				if ch := in[i]; keep(ch) {
					b.WriteByte(ch)
				} else {
					b.WriteByte('%')
					b.WriteByte("0123456789ABCDEF"[ch>>4])
					b.WriteByte("0123456789ABCDEF"[ch&15])
				}
			}
			return seqStr(b.String()), c.checkString(b.Len())
		}
	}
	unreserved := func(c byte) bool {
		return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~'
	}
	fn("encode-for-uri", "xs:string?", "xs:string", escape(unreserved))
	fn("iri-to-uri", "xs:string?", "xs:string", escape(func(c byte) bool {
		return c > 0x20 && c < 0x7F && strings.IndexByte("<>\"{}|\\^`", c) < 0
	}))
	fn("escape-html-uri", "xs:string?", "xs:string", escape(func(c byte) bool { return c >= 0x20 && c < 0x7F }))

	// Names (F&O 10).
	fn("QName", "xs:string?, xs:string", "xs:QName", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		uri, lex := str(a[0]), str(a[1])
		prefix, local, found := strings.Cut(lex, ":")
		if !found {
			prefix, local = "", prefix
		}
		if !isNCName(local) || found && !isNCName(prefix) {
			return nil, xerr("FOCA0002", strconv.Quote(lex)+" is not a QName")
		}
		if uri == "" && prefix != "" {
			return nil, xerr("FOCA0002", "a QName in no namespace cannot have a prefix")
		}
		return Sequence{QName(uri, local, prefix)}, nil
	})
	fn("resolve-QName", "xs:string?, element()", "xs:QName?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		el := a[1][0].(*Node)
		v, err := parseLexical(str(a[0]), TypeQName, a[0][0].(Atomic), func(prefix string) (string, bool) {
			uri, ok := el.LookupNamespace(prefix)
			return uri, ok || prefix == ""
		})
		if err != nil {
			if err.Code == "FORG0001" {
				err.Code = "FOCA0002"
			}
			return nil, err
		}
		return Sequence{v}, nil
	})
	fn("prefix-from-QName", "xs:QName?", "xs:NCName?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 || a[0][0].(Atomic).qname().prefix == "" {
			return nil, nil
		}
		return Sequence{Atomic{typ: TypeNCName, s: a[0][0].(Atomic).qname().prefix}}, nil
	})
	fn("local-name-from-QName", "xs:QName?", "xs:NCName?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		return Sequence{Atomic{typ: TypeNCName, s: a[0][0].(Atomic).qname().local}}, nil
	})
	fn("namespace-uri-from-QName", "xs:QName?", "xs:anyURI?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		return Sequence{Atomic{typ: TypeAnyURI, s: a[0][0].(Atomic).qname().space}}, nil
	})
	fn("namespace-uri-for-prefix", "xs:string?, element()", "xs:anyURI?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		uri, ok := a[1][0].(*Node).LookupNamespace(str(a[0]))
		if !ok {
			return nil, nil
		}
		return Sequence{Atomic{typ: TypeAnyURI, s: uri}}, nil
	})
	fn("in-scope-prefixes", "element()", "xs:string*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var out Sequence
		for _, b := range a[0][0].(*Node).InScopeNamespaces() {
			out = append(out, String(b.Prefix))
		}
		return out, nil
	})

	// Nodes (F&O 13 and 14.5).
	nodeString := func(f func(n *Node) string) (implFunc, implFunc) {
		return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
				n, err := c.contextNode()
				if err != nil {
					return nil, err
				}
				return seqStr(f(n)), nil
			}, func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
				if len(a[0]) == 0 {
					return seqStr(""), nil
				}
				return seqStr(f(a[0][0].(*Node))), nil
			}
	}
	name0, name1 := nodeString(func(n *Node) string {
		switch n.kind {
		case KindElement, KindAttribute:
			return n.QName()
		case KindProcInst, KindNamespace:
			return n.local
		}
		return ""
	})
	fn("name", "", "xs:string", name0).focus = true
	fn("name", "node()?", "xs:string", name1)
	local0, local1 := nodeString(func(n *Node) string { return n.local })
	fn("local-name", "", "xs:string", local0).focus = true
	fn("local-name", "node()?", "xs:string", local1)
	uriOf := func(f implFunc) implFunc {
		return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			v, err := f(c, s, a)
			if err != nil {
				return nil, err
			}
			return Sequence{Atomic{typ: TypeAnyURI, s: v[0].(Atomic).s}}, nil
		}
	}
	ns0, ns1 := nodeString(func(n *Node) string { return n.space })
	fn("namespace-uri", "", "xs:anyURI", uriOf(ns0)).focus = true
	fn("namespace-uri", "node()?", "xs:anyURI", uriOf(ns1))
	root := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil || !ok {
			return nil, err
		}
		return Sequence{n.doc.root}, nil
	}
	fn("root", "", "node()", root).focus = true
	fn("root", "node()?", "node()?", root)
	hasChildren := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil {
			return nil, err
		}
		return seqBool(ok && len(n.children) > 0), nil
	}
	fn("has-children", "", "xs:boolean", hasChildren).focus = true
	fn("has-children", "node()?", "xs:boolean", hasChildren)
	lang := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		var n *Node
		if len(a) > 1 {
			n = a[1][0].(*Node)
		} else {
			var err error
			if n, err = c.contextNode(); err != nil {
				return nil, err
			}
		}
		want := strings.ToLower(str(a[0]))
		for ; n != nil; n = n.parent {
			if v, ok := n.Attr(NamespaceXML, "lang"); ok {
				v = strings.ToLower(v)
				return seqBool(v == want || strings.HasPrefix(v, want+"-")), nil
			}
		}
		return seqBool(false), nil
	}
	fn("lang", "xs:string?", "xs:boolean", lang).focus = true
	fn("lang", "xs:string?, node()", "xs:boolean", lang)
	path := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil || !ok {
			return nil, err
		}
		return seqStr(nodePath(n)), nil
	}
	fn("path", "", "xs:string?", path).focus = true
	fn("path", "node()?", "xs:string?", path)
	generateID := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		n, ok, err := focusNode(c, a)
		if err != nil {
			return nil, err
		}
		if !ok {
			return seqStr(""), nil
		}
		id := "d" + strconv.FormatUint(n.doc.id, 10) + "n" + strconv.Itoa(n.order)
		if n.kind == KindNamespace {
			id += "s"
			for _, r := range n.local {
				id += strconv.FormatInt(int64(r), 16) + "x"
			}
		}
		return seqStr(id), nil
	}
	fn("generate-id", "", "xs:string", generateID).focus = true
	fn("generate-id", "node()?", "xs:string", generateID)
	// innermost and outermost: nodes without a descendant (ancestor) in the same sequence
	filterNodes := func(keep func(n *Node, in map[*Node]bool) bool) implFunc {
		return func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			nodes := make([]*Node, len(a[0]))
			for i, it := range a[0] {
				nodes[i] = it.(*Node)
			}
			nodes = SortUnique(nodes)
			in := make(map[*Node]bool, len(nodes))
			for _, n := range nodes {
				in[n] = true
			}
			var out []*Node
			for _, n := range nodes {
				if keep(n, in) {
					out = append(out, n)
				}
			}
			return nodeSeq(out), c.step(len(nodes))
		}
	}
	fn("outermost", "node()*", "node()*", filterNodes(func(n *Node, in map[*Node]bool) bool {
		for p := n.parent; p != nil; p = p.parent {
			if in[p] {
				return false
			}
		}
		return true
	}))
	fn("innermost", "node()*", "node()*", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		// a node is dropped when it is an ancestor of another node of the sequence
		anc := map[*Node]bool{}
		nodes := make([]*Node, len(a[0]))
		for i, it := range a[0] {
			n := it.(*Node)
			nodes[i] = n
			for p := n.parent; p != nil && !anc[p]; p = p.parent {
				anc[p] = true
			}
		}
		var out []*Node
		for _, n := range SortUnique(nodes) {
			if !anc[n] {
				out = append(out, n)
			}
		}
		return nodeSeq(out), c.step(len(nodes))
	})
}

// nodePath: fn:path (F&O 14.5.6).
func nodePath(n *Node) string {
	if n.kind == KindDocument {
		return "/"
	}
	var steps []string
	for ; n.parent != nil; n = n.parent {
		pos := 1
		same := func(s *Node) bool {
			if s.kind != n.kind {
				return false
			}
			switch n.kind {
			case KindElement:
				return s.local == n.local && s.space == n.space
			case KindProcInst:
				return s.local == n.local
			}
			return true
		}
		if n.index > 0 {
			for _, s := range n.parent.children[:n.index] {
				if same(s) {
					pos++
				}
			}
		}
		idx := "[" + strconv.Itoa(pos) + "]"
		var step string
		switch n.kind {
		case KindElement:
			step = "Q{" + n.space + "}" + n.local + idx
		case KindAttribute:
			step = "@" + n.local
			if n.space != "" {
				step = "@Q{" + n.space + "}" + n.local
			}
		case KindText:
			step = "text()" + idx
		case KindComment:
			step = "comment()" + idx
		case KindProcInst:
			step = "processing-instruction(" + n.local + ")" + idx
		case KindNamespace:
			step = "namespace::" + n.local
			if n.local == "" {
				step = `namespace::*[Q{http://www.w3.org/2005/xpath-functions}local-name()=""]`
			}
		}
		steps = append(steps, step)
	}
	var b strings.Builder
	if n.kind != KindDocument {
		b.WriteString("Q{http://www.w3.org/2005/xpath-functions}root()")
	}
	for i := len(steps) - 1; i >= 0; i-- {
		b.WriteByte('/')
		b.WriteString(steps[i])
	}
	return b.String()
}

var _ = unicode.MaxRune
