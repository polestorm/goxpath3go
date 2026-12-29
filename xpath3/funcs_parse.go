package xpath3

import (
	"strings"
)

// fn:parse-xml and fn:parse-xml-fragment (F&O 3.1, 14.7.1 and 14.7.2): the goxmlgo reader with its limits, without
// external entities and without validation.

// declAttr reads a pseudo-attribute of a declaration: whitespace, the name, an equals sign and the value in quotes.
// It returns the value, its position in s and the rest; ok=false when s does not start with such a pseudo-attribute.
func declAttr(s, name string, at int) (value string, start, end int, rest string, ok bool) {
	t := strings.TrimLeft(s, " \t\r\n")
	if len(t) == len(s) || !strings.HasPrefix(t, name) {
		return "", 0, 0, s, false
	}
	t = strings.TrimLeft(t[len(name):], " \t\r\n")
	if !strings.HasPrefix(t, "=") {
		return "", 0, 0, s, false
	}
	t = strings.TrimLeft(t[1:], " \t\r\n")
	if t == "" || t[0] != '"' && t[0] != '\'' {
		return "", 0, 0, s, false
	}
	i := strings.IndexByte(t[1:], t[0])
	if i < 0 {
		return "", 0, 0, s, false
	}
	start = at + len(s) - len(t) + 1
	return t[1 : 1+i], start, start + i, t[i+2:], true
}

// neutralEncoding replaces the encoding from the XML declaration with utf-8: a string has no encoding, and the reader
// gets it as UTF-8 (F&O 14.7.1, note). An invalid declaration is left to the reader.
func neutralEncoding(s string) string {
	if !strings.HasPrefix(s, "<?xml") || len(s) < 6 || !isXMLSpace(s[5]) {
		return s
	}
	end := strings.Index(s, "?>")
	if end < 0 {
		return s
	}
	decl := s[5:end]
	_, _, _, rest, ok := declAttr(decl, "version", 5)
	if !ok {
		return s
	}
	name, from, to, _, ok := declAttr(rest, "encoding", 5+len(decl)-len(rest))
	if !ok || !validEncodingName(name) {
		return s
	}
	return s[:from] + "utf-8" + s[to:]
}

// stripTextDecl removes the text declaration from the start of an entity (XML 1.0, production TextDecl); ok=false when
// the string starts with an invalid declaration.
func stripTextDecl(s string) (string, bool) {
	if !strings.HasPrefix(s, "<?xml") || len(s) < 6 || !isXMLSpace(s[5]) {
		return s, true
	}
	end := strings.Index(s, "?>")
	if end < 0 {
		return s, false
	}
	decl := s[5:end]
	if v, _, _, rest, ok := declAttr(decl, "version", 0); ok {
		if !strings.HasPrefix(v, "1.") || len(v) < 3 || strings.Trim(v[2:], "0123456789") != "" {
			return s, false
		}
		decl = rest
	}
	name, _, _, rest, ok := declAttr(decl, "encoding", 0)
	if !ok || !validEncodingName(name) || strings.Trim(rest, " \t\r\n") != "" {
		return s, false
	}
	return s[end+2:], true
}

func init() {
	parse := func(c *evalCtx, s *staticCtx, text string, fragment bool) (Sequence, error) {
		if err := c.step(len(text)/8 + 1); err != nil {
			return nil, err
		}
		what := "fn:parse-xml"
		if fragment {
			what = "fn:parse-xml-fragment"
			body, ok := stripTextDecl(text)
			if !ok {
				return nil, xerr("FODC0006", what+": the text declaration is not valid")
			}
			// We read the content of the entity as the content of one element; an end tag in the text that
			// would close this element too early leaves our end tag unmatched, that is, an error.
			text = "<w>" + body + "</w>"
		} else {
			text = neutralEncoding(text)
		}
		n, byMemory := c.nodeLimit()
		opts := ParseOptions{URI: s.baseURI, MaxNodes: n}
		d, err := readTokens(newStringReader(text), opts, fragment)
		if err != nil {
			e, _ := err.(*Error)
			if e != nil && e.Code != CodeDocument {
				// tree limit
				return nil, c.nodesByMemory(err, byMemory)
			}
			x := xerr("FODC0006", what+": "+err.Error())
			x.Err = err
			return nil, x
		}
		d.noURI = true
		return Sequence{d.root}, c.chargeDocument(d)
	}
	fn("parse-xml", "xs:string?", "document-node(element(*))?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		return parse(c, s, str(a[0]), false)
	})
	fn("parse-xml-fragment", "xs:string?", "document-node()?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		return parse(c, s, str(a[0]), true)
	})
}
