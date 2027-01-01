package xpath3

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/polestorm/goxpath3go/internal/xnorm"
)

// Serialization (XSLT and XQuery Serialization 3.1) to the extent of fn:serialize: the methods xml, xhtml, html,
// text, json and adaptive (xhtml and html in serialize_html.go).
// The result is a string, so there is no last phase (encoding into octets).

// NamespaceOutput is the namespace of the serialization parameters.
const NamespaceOutput = "http://www.w3.org/2010/xslt-xquery-serialization"

// serParams are the serialization parameters after checking.
type serParams struct {
	method         string
	version        string
	encoding       string
	indent         bool
	omitDecl       bool
	standalone     string // "", "yes", "no"
	doctypePublic  string
	doctypeSystem  string
	cdata          map[Name]bool
	suppress       map[Name]bool
	undeclare      bool
	itemSep        string
	hasItemSep     bool
	charMap        map[rune]string
	normalize      bool
	normForm       xnorm.Form
	allowDup       bool
	jsonNodeMethod string
	// maxChar: the largest character that can be written in the encoding; 0 when every one can (UTF-8, UTF-16)
	maxChar rune
	// parameters of the html and xhtml methods
	htmlVersion        float64
	htmlVersionSet     bool
	versionSet         bool
	escapeURI          bool
	includeContentType bool
	mediaType          string
}

func defaultSerParams() *serParams {
	return &serParams{method: "xml", version: "1.0", encoding: "UTF-8", omitDecl: true, jsonNodeMethod: "xml",
		htmlVersion: 5, escapeURI: true, includeContentType: true}
}

func serErr(code, msg string) *Error { return xerr(code, "fn:serialize: "+msg) }

// setMethod checks the method name; node: the method for nodes in JSON.
func (p *serParams) setMethod(name, value string, node bool) error {
	switch value {
	case "xml", "text", "html", "xhtml":
	case "json", "adaptive":
		if node {
			return serErr("SEPM0016", "the "+name+" "+strconv.Quote(value)+" cannot serialize a node inside JSON")
		}
	default:
		return serErr("SEPM0016", "unknown output method "+strconv.Quote(value))
	}
	if node {
		p.jsonNodeMethod = value
	} else {
		p.method = value
	}
	return nil
}

func (p *serParams) setNormalization(value string) error {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "NONE", "":
		p.normalize = false
		return nil
	case "NFC":
		p.normForm = xnorm.NFC
	case "NFD":
		p.normForm = xnorm.NFD
	case "NFKC":
		p.normForm = xnorm.NFKC
	case "NFKD":
		p.normForm = xnorm.NFKD
	default:
		return serErr("SESU0011", "the normalization form "+strconv.Quote(value)+" is not supported")
	}
	p.normalize = true
	return nil
}

// setVersion records the version; whether the method supports it is checked by checkVersion (depends on the method).
func (p *serParams) setVersion(value string) error {
	p.version, p.versionSet = value, true
	return nil
}

// checkVersion: in the xml and xhtml methods version is the XML version; in the html method it is the HTML
// version when there is no html-version (Serialization 7.4.1).
func (p *serParams) checkVersion() error {
	switch p.method {
	case "xml", "xhtml":
		if p.version != "1.0" && p.version != "1.1" {
			return serErr("SESU0013", "the version "+strconv.Quote(p.version)+" of XML is not supported")
		}
	case "html":
		if !p.htmlVersionSet && p.versionSet {
			f, ok := parseDouble(strings.TrimSpace(p.version), 64)
			if !ok {
				return serErr("SESU0013", "the version "+strconv.Quote(p.version)+" of HTML is not supported")
			}
			p.htmlVersion, p.htmlVersionSet = f, true
		}
	}
	if (p.method == "html" || p.method == "xhtml") && (p.htmlVersion < 1 || p.htmlVersion > 5) {
		return serErr("SESU0013", "the version "+strconv.FormatFloat(p.htmlVersion, 'f', -1, 64)+" of HTML is not supported")
	}
	return nil
}

func (p *serParams) setEncoding(value string) error {
	switch strings.ToLower(value) {
	case "utf-8", "utf8", "utf-16", "utf-16le", "utf-16be":
		p.maxChar = 0
	case "us-ascii", "ascii":
		p.maxChar = 0x7F
	case "iso-8859-1", "latin1":
		p.maxChar = 0xFF
	default:
		return serErr("SESU0007", "the encoding "+strconv.Quote(value)+" is not supported")
	}
	p.encoding = value
	return nil
}

func (p *serParams) mapChar(char, to string) error {
	r := []rune(char)
	if len(r) != 1 {
		return serErr("SEPM0016", "a key of a character map must be one character, it is "+strconv.Quote(char))
	}
	if p.charMap == nil {
		p.charMap = map[rune]string{}
	}
	p.charMap[r[0]] = to
	return nil
}

// Types of parameters given in a map (F&O 14.7.3).
var (
	serBoolType    = &mustSeqTypes("xs:boolean?")[0]
	serStringType  = &mustSeqTypes("xs:string?")[0]
	serQNamesType  = &mustSeqTypes("xs:QName*")[0]
	serDecimalType = &mustSeqTypes("xs:decimal?")[0]
	serMapType     = &mustSeqTypes("map(xs:string, xs:string)?")[0]
)

// serParamsFromMap reads the parameters from a map (option conventions; a wrong type is XPTY0004).
func serParamsFromMap(c *evalCtx, m *Map) (*serParams, error) {
	p := defaultSerParams()
	get := func(name string, t *seqType) (Sequence, error) {
		v, ok, err := option(c, m, name, t)
		if err != nil || !ok {
			return nil, err
		}
		return v, nil
	}
	boolean := func(name string, set func(bool)) error {
		v, err := get(name, serBoolType)
		if err == nil && len(v) == 1 {
			set(v[0].(Atomic).Bool())
		}
		return err
	}
	text := func(name string, set func(string) error) error {
		v, err := get(name, serStringType)
		if err == nil && len(v) == 1 {
			err = set(v[0].(Atomic).s)
		}
		return err
	}
	names := func(name string, set func(map[Name]bool)) error {
		v, err := get(name, serQNamesType)
		if err != nil {
			return err
		}
		out := map[Name]bool{}
		for _, it := range v {
			q := it.(Atomic).qname()
			out[Name{q.space, q.local}] = true
		}
		set(out)
		return nil
	}
	method := func(name string, node bool) error {
		v, ok := m.Get(String(name))
		if !ok || len(v) == 0 {
			return nil
		}
		v, xe := atomize(v)
		if xe != nil {
			return xe
		}
		if len(v) == 1 {
			a := v[0].(Atomic)
			switch {
			case a.typ.isStringLike():
				return p.setMethod(name, a.s, node)
			case a.typ.primitive() == TypeQName:
				return serErr("SEPM0016", "the output method "+a.String()+" is not supported")
			}
		}
		return xerr("XPTY0004", "fn:serialize: the parameter "+name+" must be an xs:string or an xs:QName, it is "+describe(v))
	}
	steps := []error{
		method("method", false),
		method("json-node-output-method", true),
		boolean("indent", func(b bool) { p.indent = b }),
		boolean("omit-xml-declaration", func(b bool) { p.omitDecl = b }),
		boolean("undeclare-prefixes", func(b bool) { p.undeclare = b }),
		boolean("allow-duplicate-names", func(b bool) { p.allowDup = b }),
		boolean("byte-order-mark", func(bool) {}),
		boolean("escape-uri-attributes", func(b bool) { p.escapeURI = b }),
		boolean("include-content-type", func(b bool) { p.includeContentType = b }),
		boolean("standalone", func(b bool) {
			p.standalone = "no"
			if b {
				p.standalone = "yes"
			}
		}),
		text("doctype-public", func(s string) error { p.doctypePublic = s; return nil }),
		text("doctype-system", func(s string) error { p.doctypeSystem = s; return nil }),
		text("media-type", func(s string) error { p.mediaType = s; return nil }),
		text("encoding", p.setEncoding),
		text("version", p.setVersion),
		text("normalization-form", p.setNormalization),
		text("item-separator", func(s string) error { p.itemSep, p.hasItemSep = s, true; return nil }),
		names("cdata-section-elements", func(n map[Name]bool) { p.cdata = n }),
		names("suppress-indentation", func(n map[Name]bool) { p.suppress = n }),
	}
	for _, err := range steps {
		if err != nil {
			return nil, err
		}
	}
	hv, err := get("html-version", serDecimalType)
	if err != nil {
		return nil, err
	}
	if len(hv) == 1 {
		p.htmlVersion, p.htmlVersionSet = hv[0].(Atomic).Float64(), true
	}
	v, err := get("use-character-maps", serMapType)
	if err != nil {
		return nil, err
	}
	if len(v) == 1 {
		cm := v[0].(*Map)
		for _, e := range cm.entries {
			if err := p.mapChar(e.key.s, str(e.value)); err != nil {
				return nil, err
			}
		}
	}
	return p, nil
}

// yesNo reads the boolean value of a parameter written in an element.
func yesNo(s string) (value, ok bool) {
	switch strings.Trim(s, " \t\r\n") {
	case "yes", "true", "1":
		return true, true
	case "no", "false", "0":
		return false, true
	}
	return false, false
}

// elementQNames reads a list of names (QName or Q{uri}local) from the value of a parameter in element el.
func elementQNames(el *Node, value string) (map[Name]bool, bool) {
	out := map[Name]bool{}
	for _, tok := range xmlFields(value) {
		if rest, ok := strings.CutPrefix(tok, "Q{"); ok {
			space, local, ok := strings.Cut(rest, "}")
			if !ok || !isNCName(local) {
				return nil, false
			}
			out[Name{strings.TrimSpace(space), local}] = true
			continue
		}
		prefix, local, hasPrefix := strings.Cut(tok, ":")
		if !hasPrefix {
			prefix, local = "", tok
		}
		if !isNCName(local) || hasPrefix && !isNCName(prefix) {
			return nil, false
		}
		space, ok := el.LookupNamespace(prefix)
		if !ok && hasPrefix {
			return nil, false
		}
		out[Name{space, local}] = true
	}
	return out, true
}

// serParamsFromElement reads the parameters from an output:serialization-parameters element (Serialization 3.1, 3.1).
func serParamsFromElement(root *Node) (*serParams, error) {
	p := defaultSerParams()
	bad := func(msg string) error { return serErr("SEPM0017", msg) }
	// onlyAttrs: of the attributes without a namespace, the element has only the listed ones (the parameter schema)
	onlyAttrs := func(el *Node, allowed ...string) error {
		for _, a := range el.attrs {
			if a.space == "" && !slices.Contains(allowed, a.local) {
				return bad("the attribute " + a.local + " is not allowed on the element " + el.local)
			}
		}
		return nil
	}
	if err := onlyAttrs(root); err != nil {
		return nil, err
	}
	seen := map[Name]bool{}
	for _, el := range root.children {
		if el.kind != KindElement {
			if el.kind == KindText && strings.Trim(el.value, " \t\r\n") != "" {
				return nil, bad("text in the element serialization-parameters")
			}
			continue
		}
		if el.space == "" {
			return nil, bad("the element " + el.local + " is in no namespace")
		}
		if seen[Name{el.space, el.local}] {
			return nil, serErr("SEPM0019", "the parameter "+el.local+" is given more than once")
		}
		seen[Name{el.space, el.local}] = true
		if el.space != NamespaceOutput {
			continue
		}
		if el.local == "use-character-maps" {
			if err := onlyAttrs(el); err != nil {
				return nil, err
			}
			chars := map[string]bool{}
			for _, cm := range el.children {
				if cm.kind != KindElement {
					continue
				}
				char, ok1 := cm.Attr("", "character")
				to, ok2 := cm.Attr("", "map-string")
				if cm.space != NamespaceOutput || cm.local != "character-map" || !ok1 || !ok2 || len([]rune(char)) != 1 || onlyAttrs(cm, "character", "map-string") != nil {
					return nil, bad("use-character-maps must hold character-map elements with the attributes character (one character) and map-string")
				}
				if chars[char] {
					return nil, serErr("SEPM0018", "the character "+strconv.Quote(char)+" is mapped more than once")
				}
				chars[char] = true
				if err := p.mapChar(char, to); err != nil {
					return nil, err
				}
			}
			continue
		}
		value, ok := el.Attr("", "value")
		if !ok {
			return nil, bad("the parameter " + el.local + " has no value attribute")
		}
		if err := onlyAttrs(el, "value"); err != nil {
			return nil, err
		}
		boolean := func(set func(bool)) error {
			b, ok := yesNo(value)
			if !ok {
				return bad("the value " + strconv.Quote(value) + " of the parameter " + el.local + " is not yes or no")
			}
			set(b)
			return nil
		}
		names := func(set func(map[Name]bool)) error {
			n, ok := elementQNames(el, value)
			if !ok {
				return bad("the value " + strconv.Quote(value) + " of the parameter " + el.local + " is not a list of names")
			}
			set(n)
			return nil
		}
		var err error
		switch el.local {
		case "method":
			err = p.setMethod("method", strings.TrimSpace(value), false)
		case "json-node-output-method":
			err = p.setMethod("json-node-output-method", strings.TrimSpace(value), true)
		case "indent":
			err = boolean(func(b bool) { p.indent = b })
		case "omit-xml-declaration":
			err = boolean(func(b bool) { p.omitDecl = b })
		case "undeclare-prefixes":
			err = boolean(func(b bool) { p.undeclare = b })
		case "allow-duplicate-names":
			err = boolean(func(b bool) { p.allowDup = b })
		case "byte-order-mark":
			err = boolean(func(bool) {})
		case "escape-uri-attributes":
			err = boolean(func(b bool) { p.escapeURI = b })
		case "include-content-type":
			err = boolean(func(b bool) { p.includeContentType = b })
		case "standalone":
			if strings.Trim(value, " \t\r\n") == "omit" {
				p.standalone = ""
				break
			}
			err = boolean(func(b bool) {
				p.standalone = "no"
				if b {
					p.standalone = "yes"
				}
			})
		case "doctype-public":
			p.doctypePublic = value
		case "doctype-system":
			p.doctypeSystem = value
		case "media-type":
			p.mediaType = value
		case "html-version":
			f, ok := parseDouble(strings.TrimSpace(value), 64)
			if !ok {
				err = bad("the value of html-version is not a number")
			}
			p.htmlVersion = f
		case "encoding":
			err = p.setEncoding(strings.TrimSpace(value))
		case "version":
			err = p.setVersion(strings.TrimSpace(value))
		case "normalization-form":
			err = p.setNormalization(value)
		case "item-separator":
			p.itemSep, p.hasItemSep = value, true
		case "cdata-section-elements":
			err = names(func(n map[Name]bool) { p.cdata = n })
		case "suppress-indentation":
			err = names(func(n map[Name]bool) { p.suppress = n })
		default:
			err = bad("unknown serialization parameter " + el.local)
		}
		if err != nil {
			return nil, err
		}
	}
	return p, nil
}

// serializer writes the result.
type serializer struct {
	c *evalCtx
	p *serParams
	b strings.Builder
	// state of the html and xhtml methods: nesting in script or style, the default namespace written in the result
	raw       int
	defaultNS string
	// noMap: a URI attribute that is %-escaped, to which character maps do not apply (Serialization 3.1, 11)
	noMap bool
	// hidden: namespaces whose declaration an unprefixed HTML5 element left out (Serialization 3.1, 7.1); a
	// descendant that uses the prefix declares it again, so the output stays namespace-well-formed
	hidden map[string]string
}

// serItem is an item of the normalized sequence: a node or text (n == nil).
type serItem struct {
	n    *Node
	text string
}

func (w *serializer) check() error {
	return w.c.checkString(w.b.Len())
}

// normalized performs sequence normalization (Serialization 3.1, 2): the result is the children of a document node.
func (w *serializer) normalized(seq Sequence) ([]serItem, error) {
	var flat Sequence
	var flatten func(s Sequence) error
	flatten = func(s Sequence) error {
		for _, it := range s {
			if a, ok := it.(*Array); ok {
				for _, m := range a.members {
					if err := flatten(m); err != nil {
						return err
					}
				}
				continue
			}
			flat = append(flat, it)
		}
		return w.c.checkLen(len(flat))
	}
	if err := flatten(seq); err != nil {
		return nil, err
	}
	var out []serItem
	addText := func(s string) {
		if s == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].n == nil {
			out[n-1].text += s
			return
		}
		out = append(out, serItem{text: s})
	}
	prevAtomic := false
	for i, it := range flat {
		if i > 0 && w.p.hasItemSep {
			addText(w.p.itemSep)
		}
		switch v := it.(type) {
		case Atomic:
			if prevAtomic && !w.p.hasItemSep {
				addText(" ")
			}
			addText(v.String())
			prevAtomic = true
			continue
		case *Node:
			switch v.kind {
			case KindAttribute, KindNamespace:
				return nil, serErr("SENR0001", "an attribute or namespace node cannot be serialized")
			case KindDocument:
				for _, ch := range v.children {
					if ch.kind == KindText {
						addText(ch.value)
					} else {
						out = append(out, serItem{n: ch})
					}
				}
			case KindText:
				addText(v.value)
			default:
				out = append(out, serItem{n: v})
			}
		default:
			return nil, serErr("SENR0001", "a function, including a map, cannot be serialized by the method "+w.p.method)
		}
		prevAtomic = false
	}
	return out, nil
}

// chars writes text: characters from the character map unchanged, the others after Unicode normalization by escape.
func (w *serializer) chars(s string, escape func(string) error) error {
	plain := func(t string) error {
		if t == "" {
			return nil
		}
		if w.p.normalize {
			t = xnorm.String(t, w.p.normForm)
		}
		return escape(t)
	}
	if len(w.p.charMap) == 0 || w.noMap {
		return plain(s)
	}
	start := 0
	for i, r := range s {
		to, ok := w.p.charMap[r]
		if !ok {
			continue
		}
		if err := plain(s[start:i]); err != nil {
			return err
		}
		w.b.WriteString(to)
		start = i + len(string(r))
	}
	return plain(s[start:])
}

// quoteLiteral encloses a public or system identifier in quotation marks, or in apostrophes when it contains a
// quotation mark (XML 1.0, production SystemLiteral; Serialization 3.1 does not allow both in doctype-system).
func quoteLiteral(s string) string {
	if strings.ContainsRune(s, '"') {
		return "'" + s + "'"
	}
	return `"` + s + `"`
}

// cdataText writes text as CDATA sections. "]]>" is split between two sections, and a character that the encoding
// lacks closes the section and is written as a character reference (Serialization 3.1, 5.1.5).
func (w *serializer) cdataText(s string) {
	s = strings.ReplaceAll(s, "]]>", "]]]]><![CDATA[>")
	open := false
	for _, r := range s {
		if w.p.maxChar != 0 && r > w.p.maxChar {
			if open {
				w.b.WriteString("]]>")
				open = false
			}
			w.charRef(r)
			continue
		}
		if !open {
			w.b.WriteString("<![CDATA[")
			open = true
		}
		w.b.WriteRune(r)
	}
	if open {
		w.b.WriteString("]]>")
	}
}

func (w *serializer) charRef(r rune) {
	w.b.WriteString("&#x" + strings.ToUpper(strconv.FormatInt(int64(r), 16)) + ";")
}

// xmlText writes text or an attribute value with XML escapes (Serialization 3.1, 5).
func (w *serializer) xmlText(s string, attr bool) error {
	return w.chars(s, func(t string) error {
		for _, r := range t {
			switch {
			case r == '&':
				w.b.WriteString("&amp;")
			case r == '<':
				w.b.WriteString("&lt;")
			case r == '>':
				w.b.WriteString("&gt;")
			case r == '"' && attr:
				w.b.WriteString("&quot;")
			case r == '\r', r == 0x85, r == 0x2028, attr && (r == '\n' || r == '\t'), r >= 0x7F && r <= 0x9F,
				w.p.maxChar != 0 && r > w.p.maxChar:
				w.charRef(r)
			case r < 0x20 && r != '\n' && r != '\t':
				if w.p.version == "1.0" {
					return serErr("SERE0006", "the character U+"+strings.ToUpper(strconv.FormatInt(int64(r), 16))+" is not allowed in XML 1.0")
				}
				w.charRef(r)
			default:
				w.b.WriteRune(r)
			}
		}
		return nil
	})
}

func (w *serializer) newline(level int) {
	w.b.WriteByte('\n')
	for i := 0; i < level; i++ {
		w.b.WriteString("  ")
	}
}

// declareHidden declares on n the namespaces left out above it that n or its attributes use with the same URI,
// and forgets those that n declares itself; the returned function puts them back for the rest of the tree.
func (w *serializer) declareHidden(n *Node, elemPrefix bool) (func(), error) {
	if len(w.hidden) == 0 {
		return func() {}, nil
	}
	var back [][2]string
	forget := func(p string) {
		back = append(back, [2]string{p, w.hidden[p]})
		delete(w.hidden, p)
	}
	for _, d := range n.decls {
		if _, ok := w.hidden[d.Prefix]; ok {
			forget(d.Prefix)
		}
	}
	use := func(prefix, space string) error {
		if uri, ok := w.hidden[prefix]; ok && prefix != "" && uri == space {
			forget(prefix)
			return w.declare(prefix, uri)
		}
		return nil
	}
	restore := func() {
		for _, b := range back {
			w.hidden[b[0]] = b[1]
		}
	}
	if elemPrefix {
		if err := use(n.prefix, n.space); err != nil {
			return restore, err
		}
	}
	for _, a := range n.attrs {
		if err := use(a.prefix, a.space); err != nil {
			return restore, err
		}
	}
	return restore, nil
}

func (w *serializer) declare(prefix, uri string) error {
	if prefix == "" {
		w.b.WriteString(` xmlns="`)
	} else {
		w.b.WriteString(" xmlns:" + prefix + `="`)
	}
	if err := w.xmlText(uri, true); err != nil {
		return err
	}
	w.b.WriteByte('"')
	return nil
}

// node writes a node with the xml method; top: a node without a parent in the result (declares all namespaces in
// scope); indent: white space may be added; level: the indentation depth.
func (w *serializer) node(n *Node, top, indent bool, level int) error {
	if err := w.c.step(1); err != nil {
		return err
	}
	switch n.kind {
	case KindDocument:
		for _, ch := range n.children {
			if err := w.node(ch, top, indent, level); err != nil {
				return err
			}
		}
	case KindText:
		if w.p.method == "html" {
			return w.htmlText(n.value, false)
		}
		return w.xmlText(n.value, false)
	case KindComment:
		w.b.WriteString("<!--" + n.value + "-->")
	case KindProcInst:
		w.b.WriteString("<?" + n.local)
		if n.value != "" {
			w.b.WriteString(" " + n.value)
		}
		if w.p.method == "html" {
			if strings.Contains(n.value, ">") {
				return serErr("SERE0015", "a processing instruction with > cannot be written in HTML")
			}
			w.b.WriteByte('>')
			break
		}
		w.b.WriteString("?>")
	case KindElement:
		if w.p.method == "html" || w.p.method == "xhtml" {
			return w.markup(n, top, indent, level)
		}
		return w.element(n, top, indent, level)
	}
	return nil
}

func (w *serializer) element(n *Node, top, indent bool, level int) error {
	name := n.QName()
	w.b.WriteString("<" + name)
	decls := n.decls
	if top {
		decls = n.InScopeNamespaces()
	}
	for _, d := range decls {
		switch {
		case d.Prefix == "xml":
			continue
		case d.URI == "" && d.Prefix != "" && !w.p.undeclare:
			// undeclaring a prefix is written only by XML 1.1 on request (undeclare-prefixes)
			continue
		case d.URI == "" && top:
			continue
		}
		if err := w.declare(d.Prefix, d.URI); err != nil {
			return err
		}
	}
	restore, err := w.declareHidden(n, true)
	defer restore()
	if err != nil {
		return err
	}
	for _, a := range n.attrs {
		w.b.WriteString(" " + a.QName() + `="`)
		if err := w.xmlText(a.value, true); err != nil {
			return err
		}
		w.b.WriteByte('"')
	}
	if len(n.children) == 0 {
		w.b.WriteString("/>")
		return nil
	}
	w.b.WriteByte('>')
	if indent {
		if v, ok := n.Attr(NamespaceXML, "space"); ok {
			indent = v != "preserve"
		}
		if w.p.suppress[Name{n.space, n.local}] {
			indent = false
		}
	}
	// white space may be added only where the element has element children and no text other than white space
	inner := indent
	if inner {
		hasElement := false
		for _, ch := range n.children {
			switch {
			case ch.kind == KindElement:
				hasElement = true
			case ch.kind == KindText && strings.Trim(ch.value, " \t\r\n") != "":
				inner = false
			}
		}
		inner = inner && hasElement
	}
	cdata := w.p.cdata[Name{n.space, n.local}]
	for _, ch := range n.children {
		if ch.kind == KindText {
			if inner {
				continue
			}
			if cdata {
				w.cdataText(ch.value)
				continue
			}
		}
		if inner {
			w.newline(level + 1)
		}
		if err := w.node(ch, false, indent, level+1); err != nil {
			return err
		}
	}
	if inner {
		w.newline(level)
	}
	w.b.WriteString("</" + name + ">")
	return w.check()
}

// xml writes a sequence with the xml method.
func (w *serializer) xml(seq Sequence) error {
	items, err := w.normalized(seq)
	if err != nil {
		return err
	}
	p := w.p
	elements, texts := 0, 0
	for _, it := range items {
		switch {
		case it.n == nil:
			texts++
		case it.n.kind == KindElement:
			elements++
		}
	}
	document := elements == 1 && texts == 0
	html := p.method == "html"
	if err := p.checkVersion(); err != nil {
		return err
	}
	if p.mediaType == "" {
		p.mediaType = "text/html"
	}
	if !html {
		switch {
		case !document && (p.doctypeSystem != "" || p.standalone != ""):
			return serErr("SEPM0004", "doctype-system or standalone is given and the result is not a document with one element")
		case p.omitDecl && (p.standalone != "" || p.version != "1.0" && p.doctypeSystem != ""):
			return serErr("SEPM0009", "omit-xml-declaration is yes and the declaration is needed (standalone, or a version other than 1.0 with doctype-system)")
		case p.undeclare && p.version == "1.0":
			return serErr("SEPM0010", "undeclare-prefixes is yes and the version is 1.0")
		}
		if !p.omitDecl {
			w.xmlDecl()
		}
	}
	// the document type declaration: from the parameters, and in HTML5 also a bare <!DOCTYPE html> before html
	doctype := p.doctypeSystem != "" || html && p.doctypePublic != ""
	html5 := (html || p.method == "xhtml") && p.htmlVersion >= 5 && p.doctypeSystem == "" && (!html || p.doctypePublic == "")
	blank := true // before the first element there is only white space
	first := true
	for i, it := range items {
		if it.n == nil {
			if strings.Trim(it.text, " \t\r\n") != "" {
				blank = false
			}
			var err error
			if html {
				err = w.htmlText(it.text, false)
			} else {
				err = w.xmlText(it.text, false)
			}
			if err != nil {
				return err
			}
			continue
		}
		if it.n.kind == KindElement && first {
			first = false
			name := it.n.QName()
			switch {
			case doctype:
				if html {
					name = "html"
				}
				w.b.WriteString("<!DOCTYPE " + name)
				switch {
				case p.doctypePublic != "" && p.doctypeSystem != "":
					w.b.WriteString(" PUBLIC " + quoteLiteral(p.doctypePublic) + " " + quoteLiteral(p.doctypeSystem) + ">")
				case p.doctypePublic != "" && html:
					w.b.WriteString(" PUBLIC " + quoteLiteral(p.doctypePublic) + ">")
				default:
					w.b.WriteString(" SYSTEM " + quoteLiteral(p.doctypeSystem) + ">")
				}
			case html5 && blank && strings.EqualFold(it.n.local, "html") && w.isHTMLElement(it.n):
				w.b.WriteString("<!DOCTYPE " + it.n.local + ">")
				doctype = true
			}
			if doctype && p.indent {
				w.b.WriteByte('\n')
			}
		}
		if p.indent && document && i > 0 {
			w.b.WriteByte('\n')
		}
		if err := w.node(it.n, true, p.indent, 0); err != nil {
			return err
		}
	}
	return w.check()
}

// text writes a sequence with the text method: the string value of the result without escapes.
func (w *serializer) text(seq Sequence) error {
	items, err := w.normalized(seq)
	if err != nil {
		return err
	}
	raw := func(s string) error {
		return w.chars(s, func(t string) error { w.b.WriteString(t); return nil })
	}
	for _, it := range items {
		switch {
		case it.n == nil:
			err = raw(it.text)
		case it.n.kind == KindElement:
			err = raw(it.n.StringValue())
		}
		if err != nil {
			return err
		}
	}
	return w.check()
}

// jsonString writes a JSON string (Serialization 3.1, 9): character map, normalization, escapes.
func (w *serializer) jsonString(s string) error {
	w.b.WriteByte('"')
	err := w.chars(s, func(t string) error {
		for _, r := range t {
			switch {
			case r == '"':
				w.b.WriteString(`\"`)
			case r == '/':
				w.b.WriteString(`\/`)
			case r == '\\' || r <= 0x1F || r >= 0x7F && r <= 0x9F:
				w.b.WriteString(jsonEscape(r))
			case w.p.maxChar != 0 && r > w.p.maxChar:
				// a character outside the encoding: an escape, for characters outside the BMP a surrogate pair
				if r >= 0x10000 {
					r -= 0x10000
					w.b.WriteString(jsonEscape(0xD800+r>>10) + jsonEscape(0xDC00+r&0x3FF))
				} else {
					w.b.WriteString(jsonEscape(r))
				}
			default:
				w.b.WriteRune(r)
			}
		}
		return nil
	})
	w.b.WriteByte('"')
	return err
}

func (w *serializer) jsonBreak(level int) {
	if w.p.indent {
		w.newline(level)
	}
}

// json writes a value with the json method.
func (w *serializer) json(v Sequence, level int) error {
	if err := w.c.step(1); err != nil {
		return err
	}
	if level > maxJSONDepth {
		return ownErr(CodeLimitTreeDepth, "the value serialized as JSON is nested deeper than "+strconv.Itoa(maxJSONDepth))
	}
	switch len(v) {
	case 0:
		w.b.WriteString("null")
		return nil
	case 1:
	default:
		return serErr("SERE0023", "a sequence of "+strconv.Itoa(len(v))+" items cannot be serialized as JSON")
	}
	switch it := v[0].(type) {
	case Atomic:
		switch p := it.typ.primitive(); {
		case p == TypeBoolean:
			w.b.WriteString(strconv.FormatBool(it.Bool()))
		case p == TypeDouble || p == TypeFloat:
			if math.IsInf(it.f, 0) || math.IsNaN(it.f) {
				return serErr("SERE0020", "the number "+it.String()+" cannot be written in JSON")
			}
			w.b.WriteString(it.String())
		case p == TypeDecimal:
			w.b.WriteString(it.String())
		default:
			return w.jsonString(it.String())
		}
	case *Node:
		sub := &serializer{c: w.c, p: defaultSerParams()}
		sub.p.method = w.p.jsonNodeMethod
		if err := sub.run(Sequence{it}); err != nil {
			return err
		}
		return w.jsonString(sub.b.String())
	case *Array:
		w.b.WriteByte('[')
		for i, m := range it.members {
			if i > 0 {
				w.b.WriteByte(',')
			}
			w.jsonBreak(level + 1)
			if err := w.json(m, level+1); err != nil {
				return err
			}
		}
		if len(it.members) > 0 {
			w.jsonBreak(level)
		}
		w.b.WriteByte(']')
	case *Map:
		w.b.WriteByte('{')
		seen := map[string]bool{}
		for i, e := range it.entries {
			key := e.key.String()
			if seen[key] && !w.p.allowDup {
				return serErr("SERE0022", "two keys of a map have the string value "+strconv.Quote(key))
			}
			seen[key] = true
			if i > 0 {
				w.b.WriteByte(',')
			}
			w.jsonBreak(level + 1)
			if err := w.jsonString(key); err != nil {
				return err
			}
			w.b.WriteByte(':')
			if w.p.indent {
				w.b.WriteByte(' ')
			}
			if err := w.json(e.value, level+1); err != nil {
				return err
			}
		}
		if len(it.entries) > 0 {
			w.jsonBreak(level)
		}
		w.b.WriteByte('}')
	default:
		return serErr("SERE0021", "a function cannot be serialized as JSON")
	}
	return w.check()
}

// adaptiveDouble: format-number(?, '0.0##########################e0') with the names INF and NaN.
var adaptiveFormat, _ = DecimalFormat{Infinity: "INF", NaN: "NaN"}.withDefaults()

// adaptiveAtomic writes an atomic value with the adaptive method.
func (w *serializer) adaptiveAtomic(a Atomic) error {
	quoted := func(s string) error {
		w.b.WriteByte('"')
		err := w.chars(strings.ReplaceAll(s, `"`, `""`), func(t string) error { w.b.WriteString(t); return nil })
		w.b.WriteByte('"')
		return err
	}
	switch p := a.typ.primitive(); {
	case p == TypeBoolean:
		w.b.WriteString(strconv.FormatBool(a.Bool()) + "()")
	case a.typ.isStringLike():
		return quoted(a.s)
	case p == TypeDecimal:
		w.b.WriteString(a.String())
	case p == TypeDouble:
		s, err := adaptiveFormat.formatNumber(a, false, "0.0##########################e0")
		if err != nil {
			return err
		}
		w.b.WriteString(s)
	case p == TypeQName || p == TypeNOTATION:
		q := a.qname()
		w.b.WriteString("Q{" + q.space + "}" + q.local)
	default:
		w.b.WriteString("xs:" + p.Local() + "(")
		if err := quoted(a.String()); err != nil {
			return err
		}
		w.b.WriteByte(')')
	}
	return nil
}

// xmlDecl writes the XML declaration from the parameters.
func (w *serializer) xmlDecl() {
	p := w.p
	w.b.WriteString(`<?xml version="` + p.version + `" encoding="` + p.encoding + `"`)
	if p.standalone != "" {
		w.b.WriteString(` standalone="` + p.standalone + `"`)
	}
	w.b.WriteString("?>")
	if p.indent {
		w.b.WriteByte('\n')
	}
}

// adaptiveItem writes an item with the adaptive method (Serialization 3.1, 10).
func (w *serializer) adaptiveItem(it Item, level int) error {
	if err := w.c.step(1); err != nil {
		return err
	}
	if level > maxJSONDepth {
		return ownErr(CodeLimitTreeDepth, "the value serialized is nested deeper than "+strconv.Itoa(maxJSONDepth))
	}
	members := func(v Sequence) error {
		if len(v) != 1 {
			w.b.WriteByte('(')
		}
		for i, x := range v {
			if i > 0 {
				w.b.WriteByte(',')
			}
			if err := w.adaptiveItem(x, level+1); err != nil {
				return err
			}
		}
		if len(v) != 1 {
			w.b.WriteByte(')')
		}
		return nil
	}
	switch v := it.(type) {
	case Atomic:
		return w.adaptiveAtomic(v)
	case *Node:
		switch v.kind {
		case KindAttribute:
			w.b.WriteString(v.QName() + `="`)
			if err := w.xmlText(v.value, true); err != nil {
				return err
			}
			w.b.WriteByte('"')
		case KindNamespace:
			if err := w.declare(v.local, v.value); err != nil {
				return err
			}
			// declare starts with a space, which has nothing to stand before here
			s := w.b.String()
			i := strings.LastIndex(s, " xmlns")
			w.b.Reset()
			w.b.WriteString(s[:i] + s[i+1:])
		default:
			// Serialization 3.1, 10.1.6: the declaration comes before every node given to the XML method
			if !w.p.omitDecl {
				w.xmlDecl()
			}
			return w.node(v, true, w.p.indent, 0)
		}
	case *Array:
		w.b.WriteByte('[')
		for i, m := range v.members {
			if i > 0 {
				w.b.WriteByte(',')
			}
			if err := members(m); err != nil {
				return err
			}
		}
		w.b.WriteByte(']')
	case *Map:
		w.b.WriteString("map{")
		for i, e := range v.entries {
			if i > 0 {
				w.b.WriteByte(',')
			}
			if err := w.adaptiveAtomic(e.key); err != nil {
				return err
			}
			w.b.WriteByte(':')
			if err := members(e.value); err != nil {
				return err
			}
		}
		w.b.WriteByte('}')
	case *Function:
		name := "(anonymous-function)"
		if v.name.Local != "" {
			switch v.name.Space {
			case NamespaceFn:
				name = "fn:" + v.name.Local
			case NamespaceMath:
				name = "math:" + v.name.Local
			case NamespaceMap:
				name = "map:" + v.name.Local
			case NamespaceArray:
				name = "array:" + v.name.Local
			case NamespaceXS:
				name = "xs:" + v.name.Local
			default:
				name = "Q{" + v.name.Space + "}" + v.name.Local
			}
		}
		w.b.WriteString(name + "#" + strconv.Itoa(len(v.params)))
	}
	return w.check()
}

// run serializes a sequence with the method from the parameters.
func (w *serializer) run(seq Sequence) error {
	switch w.p.method {
	case "text":
		return w.text(seq)
	case "json":
		return w.json(seq, 0)
	case "adaptive":
		sep := "\n"
		if w.p.hasItemSep {
			sep = w.p.itemSep
		}
		for i, it := range seq {
			if i > 0 {
				w.b.WriteString(sep)
			}
			if err := w.adaptiveItem(it, 0); err != nil {
				return err
			}
		}
		return nil
	}
	return w.xml(seq)
}

func init() {
	serialize := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		p := defaultSerParams()
		if len(a) > 1 && len(a[1]) == 1 {
			var err error
			switch v := a[1][0].(type) {
			case *Map:
				p, err = serParamsFromMap(c, v)
			case *Node:
				if v.kind != KindElement || v.space != NamespaceOutput || v.local != "serialization-parameters" {
					return nil, xerr("XPTY0004", "fn:serialize: the parameters must be an element output:serialization-parameters or a map, they are "+describe(a[1]))
				}
				p, err = serParamsFromElement(v)
			default:
				return nil, xerr("XPTY0004", "fn:serialize: the parameters must be an element output:serialization-parameters or a map, they are "+describe(a[1]))
			}
			if err != nil {
				return nil, err
			}
		}
		w := &serializer{c: c, p: p}
		if err := w.run(a[0]); err != nil {
			return nil, err
		}
		return seqStr(w.b.String()), nil
	}
	fn("serialize", "item()*", "xs:string", serialize)
	fn("serialize", "item()*, item()?", "xs:string", serialize)
}
