package xpath3

import (
	"strings"
)

// fn:parse-xml i fn:parse-xml-fragment (F&O 3.1, 14.7.1 i 14.7.2): czytnik goxmlgo z jego limitami, bez
// encji zewnętrznych i bez walidacji.

// declAttr czyta pseudoatrybut deklaracji: białe znaki, nazwę, znak równości i wartość w cudzysłowach.
// Zwraca wartość, jej położenie w s i resztę; ok=false, gdy na początku s nie ma takiego pseudoatrybutu.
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

// neutralEncoding zastępuje kodowanie z deklaracji XML przez utf-8: napis nie ma kodowania, a czytnik
// dostaje go jako UTF-8 (F&O 14.7.1, uwaga). Deklarację niepoprawną zostawia czytnikowi.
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

// stripTextDecl zdejmuje deklarację tekstu z początku encji (XML 1.0, produkcja TextDecl); ok=false, gdy
// napis zaczyna się od deklaracji niepoprawnej.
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
			// Zawartość encji czytamy jako zawartość jednego elementu; znacznik końcowy w tekście, który
			// zamknąłby ten element za wcześnie, zostawia nasz znacznik końcowy bez pary, czyli błąd.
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
				// limit drzewa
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
