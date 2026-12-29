package xpath3

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// JSON (F&O 3.1, 17.4 and 17.5): reading JSON text (RFC 7159) into maps and arrays or into an XML tree, and writing
// an XML tree as JSON.

// maxJSONDepth: parse-json reads this many levels of nesting of arrays and objects (json-to-xml bounds the tree).
const maxJSONDepth = DefaultMaxTreeDepth

// jsonOptions are the options of parse-json and json-to-xml.
type jsonOptions struct {
	liberal    bool
	duplicates string // reject, use-first, use-last, retain
	escape     bool
	fallback   Item
}

// Option types: an option value goes through the conversion rules for function arguments (a wrong type is XPTY0004).
var (
	optBooleanType  = &mustSeqTypes("xs:boolean")[0]
	optStringType   = &mustSeqTypes("xs:string")[0]
	optFallbackType = &mustSeqTypes("function(xs:string) as xs:string")[0]
)

// option reads an option from an options map (F&O 1.5) and converts it to type t.
func option(c *evalCtx, m *Map, name string, t *seqType) (Sequence, bool, error) {
	v, ok := m.Get(String(name))
	if !ok {
		return nil, false, nil
	}
	v, err := convert(c, v, t, func() string { return "the option " + name })
	return v, err == nil, err
}

// optionBool reads a boolean option.
func optionBool(c *evalCtx, m *Map, name string, def bool) (bool, error) {
	v, ok, err := option(c, m, name, optBooleanType)
	if !ok {
		return def, err
	}
	return v[0].(Atomic).Bool(), nil
}

// optionString reads a string option; allowed are the permitted values, another one gives the error code.
func optionString(c *evalCtx, m *Map, name, def, code string, allowed ...string) (string, error) {
	v, ok, err := option(c, m, name, optStringType)
	if !ok {
		return def, err
	}
	got := v[0].(Atomic).s
	for _, s := range allowed {
		if got == s {
			return s, nil
		}
	}
	return "", xerr(code, "the option "+name+" has the value "+strconv.Quote(got)+", which is not one of "+strings.Join(allowed, ", "))
}

// readJSONOptions reads the options shared by parse-json and json-to-xml; toXML selects the set of duplicates values.
func readJSONOptions(c *evalCtx, a []Sequence, toXML bool) (*jsonOptions, error) {
	o := &jsonOptions{duplicates: "use-first"}
	if toXML {
		o.duplicates = "retain"
	}
	if len(a) < 2 {
		return o, nil
	}
	m := a[1][0].(*Map)
	var err error
	if o.liberal, err = optionBool(c, m, "liberal", false); err != nil {
		return nil, err
	}
	_, hasEscape := m.Get(String("escape"))
	if o.escape, err = optionBool(c, m, "escape", false); err != nil {
		return nil, err
	}
	if toXML {
		var validate bool
		if validate, err = optionBool(c, m, "validate", false); err != nil {
			return nil, err
		}
		if validate {
			return nil, xerr("FOJS0004", "fn:json-to-xml: the option validate is true and there is no schema validation")
		}
		o.duplicates, err = optionString(c, m, "duplicates", "retain", "FOJS0005", "reject", "use-first", "retain")
	} else {
		o.duplicates, err = optionString(c, m, "duplicates", "use-first", "FOJS0005", "reject", "use-first", "use-last")
	}
	if err != nil {
		return nil, err
	}
	f, ok, err := option(c, m, "fallback", optFallbackType)
	if err != nil {
		return nil, err
	}
	if ok {
		if hasEscape && o.escape {
			return nil, xerr("FOJS0005", "the option fallback is not allowed when the option escape is true")
		}
		o.fallback = f[0]
	}
	return o, nil
}

// jsonSink receives the events of reading JSON.
type jsonSink interface {
	begin(object bool) error
	end(object bool) error
	key(k string) error
	// scalar: kind is 's' (string), 'n' (number, the lexical form from the input), 't', 'f' or 'z' (null)
	scalar(kind byte, s string) error
}

// jsonDiscard skips a value (a repeated key with use-first).
type jsonDiscard struct{}

func (jsonDiscard) begin(bool) error          { return nil }
func (jsonDiscard) end(bool) error            { return nil }
func (jsonDiscard) key(string) error          { return nil }
func (jsonDiscard) scalar(byte, string) error { return nil }

type jsonReader struct {
	c     *evalCtx
	s     string
	i     int
	o     *jsonOptions
	depth int
}

func (p *jsonReader) fail(msg string) error {
	return xerr("FOJS0001", "invalid JSON at offset "+strconv.Itoa(p.i)+": "+msg)
}

func (p *jsonReader) space() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

// readJSON reads the whole JSON text and passes it to sink.
func readJSON(c *evalCtx, s string, o *jsonOptions, sink jsonSink) error {
	if err := c.step(len(s)/8 + 1); err != nil {
		return err
	}
	p := &jsonReader{c: c, s: strings.TrimPrefix(s, "\uFEFF"), o: o}
	if err := p.value(sink); err != nil {
		return err
	}
	p.space()
	if p.i < len(p.s) {
		return p.fail("unexpected text after the value")
	}
	return nil
}

func (p *jsonReader) value(sink jsonSink) error {
	p.space()
	if p.i >= len(p.s) {
		return p.fail("a value is missing")
	}
	switch ch := p.s[p.i]; {
	case ch == '{' || ch == '[':
		if p.depth >= maxJSONDepth {
			return ownErr(CodeLimitTreeDepth, "JSON is nested deeper than "+strconv.Itoa(maxJSONDepth))
		}
		p.depth++
		var err error
		if ch == '{' {
			err = p.object(sink)
		} else {
			err = p.array(sink)
		}
		p.depth--
		return err
	case ch == '"':
		s, err := p.str()
		if err != nil {
			return err
		}
		return sink.scalar('s', s)
	case ch == '-' || ch >= '0' && ch <= '9':
		start := p.i
		if err := p.number(); err != nil {
			return err
		}
		return sink.scalar('n', p.s[start:p.i])
	case strings.HasPrefix(p.s[p.i:], "true"):
		p.i += 4
		return sink.scalar('t', "true")
	case strings.HasPrefix(p.s[p.i:], "false"):
		p.i += 5
		return sink.scalar('f', "false")
	case strings.HasPrefix(p.s[p.i:], "null"):
		p.i += 4
		return sink.scalar('z', "")
	}
	return p.fail("a value is expected")
}

func (p *jsonReader) digits() bool {
	start := p.i
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	return p.i > start
}

// number checks the lexical form of a number: -? (0 | [1-9][0-9]*) (. [0-9]+)? ([eE] [+-]? [0-9]+)?
func (p *jsonReader) number() error {
	if p.s[p.i] == '-' {
		p.i++
	}
	start := p.i
	if !p.digits() {
		return p.fail("a digit is expected")
	}
	if p.s[start] == '0' && p.i-start > 1 {
		p.i = start
		return p.fail("a number has a leading zero")
	}
	if p.i < len(p.s) && p.s[p.i] == '.' {
		p.i++
		if !p.digits() {
			return p.fail("a digit is expected after the decimal point")
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		p.i++
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			p.i++
		}
		if !p.digits() {
			return p.fail("a digit is expected in the exponent")
		}
	}
	return nil
}

func (p *jsonReader) array(sink jsonSink) error {
	p.i++
	if err := sink.begin(false); err != nil {
		return err
	}
	p.space()
	if p.i < len(p.s) && p.s[p.i] == ']' {
		p.i++
		return sink.end(false)
	}
	for {
		if err := p.value(sink); err != nil {
			return err
		}
		p.space()
		if p.i >= len(p.s) {
			return p.fail("an array is not closed")
		}
		switch p.s[p.i] {
		case ',':
			p.i++
		case ']':
			p.i++
			return sink.end(false)
		default:
			return p.fail("a comma or ] is expected")
		}
	}
}

func (p *jsonReader) object(sink jsonSink) error {
	p.i++
	if err := sink.begin(true); err != nil {
		return err
	}
	p.space()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return sink.end(true)
	}
	seen := map[string]struct{}{}
	for {
		p.space()
		if p.i >= len(p.s) || p.s[p.i] != '"' {
			return p.fail("a key in quotation marks is expected")
		}
		k, err := p.str()
		if err != nil {
			return err
		}
		p.space()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			return p.fail("a colon is expected")
		}
		p.i++
		to := sink
		if _, dup := seen[k]; dup {
			switch p.o.duplicates {
			case "reject":
				return xerr("FOJS0003", "the key "+strconv.Quote(k)+" is repeated in a JSON object")
			case "use-first":
				to = jsonDiscard{}
			}
		}
		seen[k] = struct{}{}
		if err := to.key(k); err != nil {
			return err
		}
		if err := p.value(to); err != nil {
			return err
		}
		p.space()
		if p.i >= len(p.s) {
			return p.fail("an object is not closed")
		}
		switch p.s[p.i] {
		case ',':
			p.i++
		case '}':
			p.i++
			return sink.end(true)
		default:
			return p.fail("a comma or } is expected")
		}
	}
}

// jsonSpecial: a character that the escape option writes as an escape.
func jsonSpecial(r rune) bool {
	return r <= 0x1F || r >= 0x7F && r <= 0x9F || r == '\\' || !isXMLChar(r)
}

const upperHex = "0123456789ABCDEF"

// jsonEscape gives the JSON escape of a character: a two-character one when there is one, otherwise \uHHHH.
func jsonEscape(r rune) string {
	switch r {
	case '\b':
		return `\b`
	case '\f':
		return `\f`
	case '\n':
		return `\n`
	case '\r':
		return `\r`
	case '\t':
		return `\t`
	case '\\':
		return `\\`
	}
	return string([]byte{'\\', 'u', upperHex[r>>12&15], upperHex[r>>8&15], upperHex[r>>4&15], upperHex[r&15]})
}

func hex4(s string) (rune, bool) {
	if len(s) < 4 {
		return 0, false
	}
	var v rune
	for i := 0; i < 4; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			v = v<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			v = v<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			v = v<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	return v, true
}

// str reads a JSON string from the quotation mark and returns it after expanding escapes according to the options.
func (p *jsonReader) str() (string, error) {
	p.i++
	start := p.i
	// fast path: without escapes and special characters
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '"' {
			p.i++
			return p.s[start : p.i-1], nil
		}
		if c == '\\' || c < 0x20 || c >= 0x7F {
			break
		}
		p.i++
	}
	var b strings.Builder
	b.WriteString(p.s[start:p.i])
	emit := func(r rune, written string) error {
		if p.o.escape {
			if jsonSpecial(r) {
				b.WriteString(jsonEscape(r))
			} else {
				b.WriteRune(r)
			}
			return nil
		}
		if isXMLChar(r) {
			b.WriteRune(r)
			return nil
		}
		if p.o.fallback == nil {
			b.WriteRune(0xFFFD)
			return nil
		}
		if written == "" {
			written = jsonEscape(r)
		}
		v, err := callItem(p.c, p.o.fallback, []Sequence{seqStr(written)})
		if err != nil {
			return err
		}
		b.WriteString(str(v))
		return nil
	}
	for {
		if p.i >= len(p.s) {
			return "", p.fail("a string is not closed")
		}
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return b.String(), nil
		case c == '\\':
			if p.i+1 >= len(p.s) {
				return "", p.fail("a string is not closed")
			}
			at := p.i
			e := p.s[p.i+1]
			p.i += 2
			var r rune
			switch e {
			case '"', '\\', '/':
				r = rune(e)
			case 'b':
				r = '\b'
			case 'f':
				r = '\f'
			case 'n':
				r = '\n'
			case 'r':
				r = '\r'
			case 't':
				r = '\t'
			case 'u':
				v, ok := hex4(p.s[p.i:])
				if !ok {
					p.i = at
					return "", p.fail(`\u is not followed by four hexadecimal digits`)
				}
				p.i += 4
				r = v
				if v >= 0xD800 && v <= 0xDBFF && strings.HasPrefix(p.s[p.i:], `\u`) {
					if lo, ok := hex4(p.s[p.i+2:]); ok && lo >= 0xDC00 && lo <= 0xDFFF {
						r = 0x10000 + (v-0xD800)<<10 + (lo - 0xDC00)
						p.i += 6
					}
				}
			default:
				p.i = at
				return "", p.fail("an invalid escape sequence")
			}
			written := ""
			if p.i-at <= 6 {
				written = p.s[at:p.i]
			}
			if err := emit(r, written); err != nil {
				return "", err
			}
		case c < 0x20:
			return "", p.fail("a control character in a string")
		default:
			r, n := utf8.DecodeRuneInString(p.s[p.i:])
			p.i += n
			if err := emit(r, ""); err != nil {
				return "", err
			}
		}
	}
}

// jsonValues builds an XDM value: maps, arrays, strings, xs:double numbers, booleans (parse-json).
type jsonValues struct {
	c      *evalCtx
	stack  []jsonFrame
	result Sequence
}

type jsonFrame struct {
	m       *Map
	members []Sequence
	key     string
}

func (v *jsonValues) put(val Sequence) error {
	if err := v.c.chargeResult(val); err != nil {
		return err
	}
	if len(v.stack) == 0 {
		v.result = val
		return nil
	}
	f := &v.stack[len(v.stack)-1]
	if f.m != nil {
		f.m.set(String(f.key), val)
		return v.c.chargeMem(memEntry + int64(len(f.key)))
	}
	if err := v.c.chargeMem(memMember); err != nil {
		return err
	}
	f.members = append(f.members, val)
	return v.c.checkLen(len(f.members))
}

func (v *jsonValues) begin(object bool) error {
	if err := v.c.chargeMem(memValue); err != nil {
		return err
	}
	f := jsonFrame{}
	if object {
		f.m = newMap(4)
	}
	v.stack = append(v.stack, f)
	return nil
}

func (v *jsonValues) end(object bool) error {
	f := v.stack[len(v.stack)-1]
	v.stack = v.stack[:len(v.stack)-1]
	if object {
		return v.put(Sequence{f.m})
	}
	return v.put(Sequence{NewArray(f.members)})
}

func (v *jsonValues) key(k string) error {
	v.stack[len(v.stack)-1].key = k
	return nil
}

func (v *jsonValues) scalar(kind byte, s string) error {
	switch kind {
	case 's':
		return v.put(seqStr(s))
	case 'n':
		f, _ := parseDouble(s, 64)
		return v.put(Sequence{Double(f)})
	case 't', 'f':
		return v.put(seqBool(kind == 't'))
	}
	return v.put(nil)
}

// jsonTree builds the XML representation (F&O 17.4.2) for json-to-xml.
type jsonTree struct {
	b      *Builder
	escape bool
	name   string
	hasKey bool
	opened bool
}

func (t *jsonTree) open(local string) error {
	var decls []Binding
	if !t.opened {
		decls = []Binding{{Prefix: "", URI: NamespaceFn}}
		t.opened = true
	}
	if err := t.b.StartElement(NamespaceFn, local, "", decls); err != nil {
		return err
	}
	if t.hasKey {
		t.hasKey = false
		if t.escape && strings.Contains(t.name, `\`) {
			if err := t.b.Attribute("", "escaped-key", "", "true"); err != nil {
				return err
			}
		}
		return t.b.Attribute("", "key", "", t.name)
	}
	return nil
}

func (t *jsonTree) begin(object bool) error {
	if object {
		return t.open("map")
	}
	return t.open("array")
}

func (t *jsonTree) end(bool) error { return t.b.EndElement() }

func (t *jsonTree) key(k string) error {
	t.name, t.hasKey = k, true
	return nil
}

func (t *jsonTree) scalar(kind byte, s string) error {
	local := "null"
	switch kind {
	case 's':
		local = "string"
	case 'n':
		local = "number"
	case 't', 'f':
		local = "boolean"
	}
	if err := t.open(local); err != nil {
		return err
	}
	if kind == 's' && t.escape && strings.Contains(s, `\`) {
		if err := t.b.Attribute("", "escaped", "", "true"); err != nil {
			return err
		}
	}
	if s != "" {
		if err := t.b.Text(s); err != nil {
			return err
		}
	}
	return t.b.EndElement()
}

// jsonWriter writes an XML tree as JSON (fn:xml-to-json).
type jsonWriter struct {
	c *evalCtx
	b strings.Builder
}

func invalidJSONTree(msg string) error {
	return xerr("FOJS0006", "fn:xml-to-json: "+msg)
}

// xsBoolean reads the lexical form of xs:boolean with white space at the edges.
func xsBoolean(s string) (value, ok bool) {
	switch collapse(s) {
	case "true", "1":
		return true, true
	case "false", "0":
		return false, true
	}
	return false, false
}

// element writes element n; where: 't' the root (key allowed), 'm' a child of a map (key required),
// 'a' a child of an array (key not allowed).
func (w *jsonWriter) element(n *Node, where byte) error {
	if err := w.c.step(1); err != nil {
		return err
	}
	if n.space != NamespaceFn {
		return invalidJSONTree("the element " + n.QName() + " is not in the namespace " + NamespaceFn)
	}
	var key string
	var hasKey, escapedKey, escaped bool
	for _, a := range n.attrs {
		switch {
		case a.space == "" && a.local == "key" && where != 'a':
			key, hasKey = a.value, true
		case a.space == "" && a.local == "escaped-key" && where != 'a':
			v, ok := xsBoolean(a.value)
			if !ok {
				return invalidJSONTree("the attribute escaped-key is not an xs:boolean")
			}
			escapedKey = v
		case a.space == "" && a.local == "escaped" && n.local == "string":
			v, ok := xsBoolean(a.value)
			if !ok {
				return invalidJSONTree("the attribute escaped is not an xs:boolean")
			}
			escaped = v
		case a.space == "" || a.space == NamespaceFn:
			return invalidJSONTree("the attribute " + a.QName() + " is not allowed on the element " + n.local)
		}
	}
	if where == 'm' {
		if !hasKey {
			return invalidJSONTree("a child of a map has no key attribute")
		}
		if err := w.str(key, escapedKey); err != nil {
			return err
		}
		w.b.WriteByte(':')
	}
	switch n.local {
	case "map", "array":
		isMap := n.local == "map"
		open, shut, child := byte('['), byte(']'), byte('a')
		if isMap {
			open, shut, child = '{', '}', 'm'
		}
		w.b.WriteByte(open)
		var keys map[string]struct{}
		first := true
		for _, ch := range n.children {
			switch ch.kind {
			case KindComment, KindProcInst:
				continue
			case KindText:
				if strings.Trim(ch.value, " \t\n\r") != "" {
					return invalidJSONTree("text in the element " + n.local)
				}
				continue
			}
			if isMap {
				k, ok := ch.Attr("", "key")
				if ok {
					if e, _ := ch.Attr("", "escaped-key"); e != "" {
						if v, _ := xsBoolean(e); v {
							norm, err := jsonUnescape(k)
							if err != nil {
								return err
							}
							k = norm
						}
					}
					if keys == nil {
						keys = map[string]struct{}{}
					}
					if _, dup := keys[k]; dup {
						return invalidJSONTree("a map has two children with the key " + strconv.Quote(k))
					}
					keys[k] = struct{}{}
				}
			}
			if !first {
				w.b.WriteByte(',')
			}
			first = false
			if err := w.element(ch, child); err != nil {
				return err
			}
		}
		w.b.WriteByte(shut)
	case "null":
		for _, ch := range n.children {
			if ch.kind != KindComment && ch.kind != KindProcInst {
				return invalidJSONTree("the element null has content")
			}
		}
		w.b.WriteString("null")
	case "string", "number", "boolean":
		for _, ch := range n.children {
			if ch.kind == KindElement {
				return invalidJSONTree("the element " + n.local + " has a child element")
			}
		}
		text := n.StringValue()
		switch n.local {
		case "string":
			if err := w.str(text, escaped); err != nil {
				return err
			}
		case "boolean":
			v, ok := xsBoolean(text)
			if !ok {
				return invalidJSONTree("the content of the element boolean is not an xs:boolean")
			}
			w.b.WriteString(strconv.FormatBool(v))
		default:
			f, ok := parseDouble(collapse(text), 64)
			if !ok || math.IsInf(f, 0) || math.IsNaN(f) {
				return invalidJSONTree("the content of the element number is not a finite xs:double")
			}
			w.b.WriteString(formatDouble(f, 64))
		}
	default:
		return invalidJSONTree("the element " + n.local + " is not known")
	}
	return w.c.checkString(w.b.Len())
}

func badJSONEscape(s string) error {
	return xerr("FOJS0007", "fn:xml-to-json: an invalid escape sequence in "+strconv.Quote(s))
}

// escapeLen checks a JSON escape at the start of s (after the backslash) and gives its length.
func escapeLen(s string) (int, bool) {
	if len(s) < 2 {
		return 0, false
	}
	switch s[1] {
	case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		return 2, true
	case 'u':
		if _, ok := hex4(s[2:]); ok {
			return 6, true
		}
	}
	return 0, false
}

// jsonUnescape expands JSON escapes in a key (the normalized key, F&O 17.5.4); a lone surrogate stays
// as \uHHHH in upper case.
func jsonUnescape(s string) (string, error) {
	if !strings.Contains(s, `\`) {
		return s, nil
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			i++
			continue
		}
		n, ok := escapeLen(s[i:])
		if !ok {
			return "", badJSONEscape(s)
		}
		switch s[i+1] {
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'u':
			r, _ := hex4(s[i+2:])
			if r >= 0xD800 && r <= 0xDBFF && strings.HasPrefix(s[i+6:], `\u`) {
				if lo, ok := hex4(s[i+8:]); ok && lo >= 0xDC00 && lo <= 0xDFFF {
					r = 0x10000 + (r-0xD800)<<10 + (lo - 0xDC00)
					n = 12
				}
			}
			if r >= 0xD800 && r <= 0xDFFF {
				b.WriteString(jsonEscape(r))
			} else {
				b.WriteRune(r)
			}
		default:
			b.WriteByte(s[i+1])
		}
		i += n
	}
	return b.String(), nil
}

// str writes a string in quotation marks; escaped: the string already has JSON escapes.
func (w *jsonWriter) str(s string, escaped bool) error {
	w.b.WriteByte('"')
	for i := 0; i < len(s); {
		c := s[i]
		if c == '\\' {
			if !escaped {
				w.b.WriteString(`\\`)
				i++
				continue
			}
			n, ok := escapeLen(s[i:])
			if !ok {
				return badJSONEscape(s)
			}
			w.b.WriteString(s[i : i+n])
			i += n
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		i += n
		switch {
		case r == '"':
			w.b.WriteString(`\"`)
		case r == '/':
			// The rule for a string without escapes does not list the slash, but the recommendation's errata (bug
			// 29665) and QT3 require it to be preceded by a backslash in both forms (ADR 0005).
			w.b.WriteString(`\/`)
		case r <= 0x1F || r >= 0x7F && r <= 0x9F:
			w.b.WriteString(jsonEscape(r))
		default:
			w.b.WriteRune(r)
		}
	}
	w.b.WriteByte('"')
	return nil
}

func init() {
	parseJSON := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		o, err := readJSONOptions(c, a, false)
		if err != nil || len(a[0]) == 0 {
			return nil, err
		}
		v := &jsonValues{c: c}
		if err := readJSON(c, str(a[0]), o, v); err != nil {
			return nil, err
		}
		return v.result, nil
	}
	fn("parse-json", "xs:string?", "item()?", parseJSON)
	fn("parse-json", "xs:string?, map(*)", "item()?", parseJSON)

	jsonToXML := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		o, err := readJSONOptions(c, a, true)
		if err != nil || len(a[0]) == 0 {
			return nil, err
		}
		n, byMemory := c.nodeLimit()
		t := &jsonTree{b: NewBuilder(BuildOptions{URI: s.baseURI, MaxNodes: n}), escape: o.escape}
		if err := readJSON(c, str(a[0]), o, t); err != nil {
			return nil, c.nodesByMemory(err, byMemory)
		}
		d, err := t.b.Document()
		if err != nil {
			return nil, c.nodesByMemory(err, byMemory)
		}
		d.noURI = true
		return Sequence{d.Root()}, c.chargeDocument(d)
	}
	fn("json-to-xml", "xs:string?", "document-node()?", jsonToXML)
	fn("json-to-xml", "xs:string?, map(*)", "document-node()?", jsonToXML)

	xmlToJSON := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a) > 1 {
			if _, err := optionBool(c, a[1][0].(*Map), "indent", false); err != nil {
				return nil, err
			}
		}
		if len(a[0]) == 0 {
			return nil, nil
		}
		n := a[0][0].(*Node)
		if n.kind == KindDocument {
			var el *Node
			for _, ch := range n.children {
				switch ch.kind {
				case KindElement:
					if el != nil {
						return nil, invalidJSONTree("the document has more than one element")
					}
					el = ch
				case KindText:
					return nil, invalidJSONTree("the document has a text node child")
				}
			}
			if el == nil {
				return nil, invalidJSONTree("the document has no element")
			}
			n = el
		}
		if n.kind != KindElement {
			return nil, invalidJSONTree("the node is neither a document nor an element")
		}
		w := &jsonWriter{c: c}
		if err := w.element(n, 't'); err != nil {
			return nil, err
		}
		return seqStr(w.b.String()), nil
	}
	fn("xml-to-json", "node()?", "xs:string?", xmlToJSON)
	fn("xml-to-json", "node()?, map(*)", "xs:string?", xmlToJSON)
}
