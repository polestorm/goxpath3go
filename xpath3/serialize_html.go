package xpath3

import (
	"strconv"
	"strings"

	"github.com/polestorm/goxpath3go/internal/xnorm"
)

// The html and xhtml methods (Serialization 3.1, chapters 6 and 7). Both write the same tree as the xml method; they differ
// in writing HTML elements: empty elements, boolean attributes, scripts and styles, the document type declaration,
// the meta element with the content type.

const (
	namespaceXHTML  = "http://www.w3.org/1999/xhtml"
	namespaceSVG    = "http://www.w3.org/2000/svg"
	namespaceMathML = "http://www.w3.org/1998/Math/MathML"
)

func nameSet(names string) map[string]bool {
	out := map[string]bool{}
	for _, n := range strings.Fields(names) {
		out[n] = true
	}
	return out
}

var (
	// htmlEmpty4: elements with an empty content model in HTML 4 and XHTML 1; htmlVoid5: HTML5 void elements.
	htmlEmpty4 = nameSet("area base basefont br col embed frame hr img input isindex link meta param")
	htmlVoid5  = nameSet("area base br col embed hr img input keygen link meta param source track wbr basefont frame isindex")
	// htmlInline: elements in text; whitespace must not be added next to them.
	htmlInline = nameSet("a abbr acronym applet b basefont bdi bdo big br button cite code data del dfn em embed font i iframe img input ins kbd label map mark meter object output progress q rp rt ruby s samp script select small span strike strong sub sup textarea time tt u var video audio wbr")
	// htmlPreformatted: elements in which whitespace is significant.
	htmlPreformatted = nameSet("pre script style textarea title")
	// htmlBoolean: boolean attributes (HTML 4 and HTML5).
	htmlBoolean = nameSet("allowfullscreen async autofocus autoplay checked compact controls declare default defer disabled formnovalidate hidden inert ismap itemscope loop multiple muted nohref noresize noshade novalidate nowrap open readonly required reversed scoped seamless selected typemustmatch")
	// htmlURIAttrs: attributes whose value is a URI.
	htmlURIAttrs = nameSet("action archive background cite classid codebase data datasrc formaction href icon longdesc manifest poster profile src usemap")
	// html5Elements: the names of HTML5 elements (recognizing elements without a namespace in the xhtml method).
	html5Elements = nameSet("a abbr address area article aside audio b base bdi bdo blockquote body br button canvas caption cite code col colgroup data datalist dd del details dfn dialog div dl dt em embed fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 head header hgroup hr html i iframe img input ins kbd keygen label legend li link main map mark menu menuitem meta meter nav noscript object ol optgroup option output p param picture pre progress q rp rt ruby s samp script section select small source span strong style sub summary sup table tbody td template textarea tfoot th thead time title tr track u ul var video wbr")
)

// isHTMLElement: the element is to be written as an HTML element.
func (w *serializer) isHTMLElement(n *Node) bool {
	v5 := w.p.htmlVersion >= 5
	if w.p.method == "html" {
		return n.space == "" || v5 && n.space == namespaceXHTML
	}
	return n.space == namespaceXHTML || v5 && n.space == "" && html5Elements[strings.ToLower(n.local)]
}

// escapeURIAttr writes characters outside ASCII as percent-encoded UTF-8 octets, after NFC normalization (F&O 6.4,
// fn:escape-html-uri).
func escapeURIAttr(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 || s[i] < 0x20 {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	s = xnorm.String(s, xnorm.NFC)
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 0x7F || c < 0x20 {
			b.WriteString("%" + string(upperHex[c>>4]) + string(upperHex[c&15]))
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// htmlText writes text or an attribute value with the html method.
func (w *serializer) htmlText(s string, attr bool) error {
	return w.chars(s, func(t string) error {
		for i, r := range t {
			switch {
			case r == '&':
				if attr && strings.HasPrefix(t[i+1:], "{") {
					w.b.WriteByte('&')
				} else {
					w.b.WriteString("&amp;")
				}
			case r == '<' && !attr:
				w.b.WriteString("&lt;")
			case r == '>':
				w.b.WriteString("&gt;")
			case r == '"' && attr:
				w.b.WriteString("&quot;")
			case r == 0xA0:
				w.b.WriteString("&nbsp;")
			case r >= 0x7F && r <= 0x9F, r < 0x20 && r != '\n' && r != '\t' && r != '\r':
				if w.p.htmlVersion < 5 {
					return serErr("SERE0014", "the character U+"+strings.ToUpper(strconv.FormatInt(int64(r), 16))+" is not allowed in HTML before version 5")
				}
				w.charRef(r)
			case r == '\r', w.p.maxChar != 0 && r > w.p.maxChar:
				w.charRef(r)
			default:
				w.b.WriteRune(r)
			}
		}
		return nil
	})
}

// isContentTypeMeta: a meta element with http-equiv="Content-Type".
func (w *serializer) isContentTypeMeta(n *Node) bool {
	if n.kind != KindElement || !strings.EqualFold(n.local, "meta") || !w.isHTMLElement(n) {
		return false
	}
	v, ok := n.Attr("", "http-equiv")
	if !ok {
		for _, a := range n.attrs {
			if a.space == "" && strings.EqualFold(a.local, "http-equiv") {
				v, ok = a.value, true
			}
		}
	}
	return ok && strings.EqualFold(strings.Trim(v, " \t\r\n"), "Content-Type")
}

// markup writes an element with the html or xhtml method.
func (w *serializer) markup(n *Node, top, indent bool, level int) error {
	html := w.p.method == "html"
	isHTML := w.isHTMLElement(n)
	v5 := w.p.htmlVersion >= 5
	foreign := n.space == namespaceSVG || n.space == namespaceMathML
	if html && !isHTML && !(v5 && foreign && n.prefix != "") {
		// an XML island: an element outside HTML goes by the rules of the xml method; in HTML5 an SVG or MathML
		// element with a prefix loses it below (Serialization 3.1, 7.1)
		return w.element(n, top, indent, level)
	}
	lname := strings.ToLower(n.local)
	name := n.QName()
	// prefix normalization (HTML5): XHTML, SVG and MathML elements without a prefix, with the default namespace
	normalized := v5 && n.prefix != "" && (n.space == namespaceXHTML || n.space == namespaceSVG || n.space == namespaceMathML)
	if normalized {
		name = n.local
	}
	w.b.WriteString("<" + name)
	savedNS := w.defaultNS
	defer func() { w.defaultNS = savedNS }()
	decls := n.decls
	if top {
		decls = n.InScopeNamespaces()
	}
	restore, err := w.declareHidden(n, !normalized)
	defer restore()
	if err != nil {
		return err
	}
	for _, d := range decls {
		switch {
		case d.Prefix == "xml", d.URI == "" && (d.Prefix != "" || top):
			continue
		case normalized && d.Prefix == "":
			continue
		case normalized && d.Prefix == n.prefix:
			used := false
			for _, a := range n.attrs {
				used = used || a.prefix == d.Prefix
			}
			if !used {
				// descendants that use the prefix declare it (declareHidden)
				if w.hidden == nil {
					w.hidden = map[string]string{}
				}
				old, had := w.hidden[d.Prefix]
				w.hidden[d.Prefix] = d.URI
				defer func() {
					if had {
						w.hidden[d.Prefix] = old
					} else {
						delete(w.hidden, d.Prefix)
					}
				}()
				continue
			}
		}
		if d.Prefix == "" {
			w.defaultNS = d.URI
		}
		if err := w.declare(d.Prefix, d.URI); err != nil {
			return err
		}
	}
	if normalized && w.defaultNS != n.space {
		w.defaultNS = n.space
		if err := w.declare("", n.space); err != nil {
			return err
		}
	}
	for _, a := range n.attrs {
		w.b.WriteString(" " + a.QName())
		plain := isHTML && a.space == ""
		aname := strings.ToLower(a.local)
		if html && plain && htmlBoolean[aname] && strings.EqualFold(a.value, a.local) {
			continue
		}
		value := a.value
		w.noMap = plain && w.p.escapeURI && htmlURIAttrs[aname]
		if w.noMap {
			value = escapeURIAttr(value)
		}
		w.b.WriteString(`="`)
		var err error
		switch {
		case html && w.raw > 0:
			w.b.WriteString(value)
		case html:
			err = w.htmlText(value, true)
		default:
			err = w.xmlText(value, true)
		}
		w.noMap = false
		if err != nil {
			return err
		}
		w.b.WriteByte('"')
	}
	void := isHTML && (v5 && htmlVoid5[lname] || !v5 && htmlEmpty4[lname])
	meta := isHTML && lname == "head" && w.p.includeContentType
	if len(n.children) == 0 && !meta {
		switch {
		case html && void:
			w.b.WriteByte('>')
		case !html && void:
			// the space is required before 5.0 and allowed in 5.0, where the example is also <br /> (Serialization 3.1, 6)
			w.b.WriteString(" />")
		case !isHTML:
			w.b.WriteString("/>")
		default:
			w.b.WriteString("></" + name + ">")
		}
		return nil
	}
	w.b.WriteByte('>')
	if indent {
		if v, ok := n.Attr(NamespaceXML, "space"); ok {
			indent = v != "preserve"
		}
		if w.p.suppress[Name{n.space, n.local}] || isHTML && htmlPreformatted[lname] {
			indent = false
		}
	}
	inner := indent
	if inner {
		hasElement := false
		for _, ch := range n.children {
			switch {
			case ch.kind == KindElement:
				hasElement = true
				if w.isHTMLElement(ch) && htmlInline[strings.ToLower(ch.local)] {
					inner = false
				}
			case ch.kind == KindText && strings.Trim(ch.value, " \t\r\n") != "":
				inner = false
			}
		}
		inner = inner && (hasElement || meta)
	}
	if meta {
		if inner {
			w.newline(level + 1)
		}
		prefix := ""
		if n.prefix != "" && !normalized {
			prefix = n.prefix + ":"
		}
		w.b.WriteString("<" + prefix + `meta http-equiv="Content-Type" content="` + w.p.mediaType + "; charset=" + w.p.encoding + `"`)
		if html {
			w.b.WriteByte('>')
		} else {
			w.b.WriteString(" />")
		}
	}
	if html && isHTML && (lname == "script" || lname == "style") {
		w.raw++
		defer func() { w.raw-- }()
	}
	cdata := !html && w.p.cdata[Name{n.space, n.local}]
	for _, ch := range n.children {
		if meta && w.isContentTypeMeta(ch) {
			continue
		}
		if ch.kind == KindText {
			switch {
			case inner:
			case html && w.raw > 0:
				w.b.WriteString(ch.value)
			case html:
				if err := w.htmlText(ch.value, false); err != nil {
					return err
				}
			case cdata:
				w.b.WriteString("<![CDATA[" + strings.ReplaceAll(ch.value, "]]>", "]]]]><![CDATA[>") + "]]>")
			default:
				if err := w.xmlText(ch.value, false); err != nil {
					return err
				}
			}
			continue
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
