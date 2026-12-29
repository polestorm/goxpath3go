package xpath3

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Text resources (F&O 3.1, 14.6.5–14.6.7 and 17.5.2): unparsed-text, unparsed-text-lines,
// unparsed-text-available, json-doc. The octets come from EvalOptions.Text; the package itself opens nothing.

// textResult: the result of reading a resource remembered for the evaluation (the same URI gives the same result).
type textResult struct {
	text string
	err  error
}

// xmlMediaType: a type for which the encoding follows from the XML rules (XML declaration).
func xmlMediaType(t string) bool {
	t, _, _ = strings.Cut(t, ";")
	t = strings.ToLower(strings.TrimSpace(t))
	if t == "text/xml" || t == "application/xml" {
		return true
	}
	return (strings.HasPrefix(t, "text/") || strings.HasPrefix(t, "application/")) && strings.HasSuffix(t, "+xml")
}

// validEncodingName: EncName from XML 1.0.
func validEncodingName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !letter && (i == 0 || !(c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-')) {
			return false
		}
	}
	return s != ""
}

// bomEncoding recognizes a byte order mark.
func bomEncoding(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return "utf-8"
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return "utf-16be"
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return "utf-16le"
	}
	return ""
}

// xmlDeclEncoding reads the encoding from the XML declaration at the start of the resource (XML 1.0, appendix F); empty when
// there is no declaration or no encoding pseudo-attribute.
func xmlDeclEncoding(data []byte) string {
	text := ""
	switch {
	case bytes.HasPrefix(data, []byte{0, '<', 0, '?'}):
		text = decodeUTF16(data[:min(len(data), 400)&^1], true)
	case bytes.HasPrefix(data, []byte{'<', 0, '?', 0}):
		text = decodeUTF16(data[:min(len(data), 400)&^1], false)
	default:
		text = string(data[:min(len(data), 200)])
	}
	text = strings.TrimPrefix(text, "\uFEFF")
	if !strings.HasPrefix(text, "<?xml") {
		return ""
	}
	end := strings.Index(text, "?>")
	if end < 0 {
		return ""
	}
	decl := text[:end]
	i := strings.Index(decl, "encoding")
	if i < 0 {
		return ""
	}
	rest := strings.TrimLeft(decl[i+len("encoding"):], " \t\r\n")
	if !strings.HasPrefix(rest, "=") {
		return ""
	}
	rest = strings.TrimLeft(rest[1:], " \t\r\n")
	if rest == "" || rest[0] != '"' && rest[0] != '\'' {
		return ""
	}
	if j := strings.IndexByte(rest[1:], rest[0]); j >= 0 {
		return rest[1 : 1+j]
	}
	return ""
}

func decodeUTF16(data []byte, bigEndian bool) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		if bigEndian {
			units[i] = uint16(data[2*i])<<8 | uint16(data[2*i+1])
		} else {
			units[i] = uint16(data[2*i+1])<<8 | uint16(data[2*i])
		}
	}
	return string(utf16.Decode(units))
}

// decodeText turns octets into a string in the given encoding; ok=false when the octets cannot be read that way,
// known=false when we do not know the encoding.
func decodeText(data []byte, encoding string) (text string, known, ok bool) {
	switch strings.ToLower(encoding) {
	case "utf-8", "utf8":
		if !utf8.Valid(data) {
			return "", true, false
		}
		text = string(data)
	case "utf-16", "utf-16be", "utf-16le":
		bigEndian := !strings.EqualFold(encoding, "utf-16le")
		if strings.EqualFold(encoding, "utf-16") && bomEncoding(data) == "utf-16le" {
			bigEndian = false
		}
		if len(data)%2 != 0 {
			return "", true, false
		}
		text = decodeUTF16(data, bigEndian)
		// a lone surrogate is an encoding error (the decoder would give a replacement character for it)
		for i := 0; i+1 < len(data); i += 2 {
			hi := data[i]
			if !bigEndian {
				hi = data[i+1]
			}
			if hi >= 0xD8 && hi <= 0xDF {
				// a surrogate pair must be complete: high, then low
				if hi >= 0xDC || i+3 >= len(data) {
					return "", true, false
				}
				next := data[i+2]
				if !bigEndian {
					next = data[i+3]
				}
				if next < 0xDC || next > 0xDF {
					return "", true, false
				}
				i += 2
			}
		}
	case "iso-8859-1", "latin1", "iso_8859-1":
		var b strings.Builder
		b.Grow(len(data))
		for _, c := range data {
			b.WriteRune(rune(c))
		}
		text = b.String()
	case "us-ascii", "ascii":
		for _, c := range data {
			if c >= 0x80 {
				return "", true, false
			}
		}
		text = string(data)
	default:
		return "", false, false
	}
	return strings.TrimPrefix(text, "\uFEFF"), true, true
}

// loadText reads a text resource; encoding is the argument of the function ("" when absent), anyChar allows characters
// outside XML (json-doc).
func loadText(c *evalCtx, s *staticCtx, what, href, encoding string, hasEncoding, anyChar bool) (string, error) {
	if !validURIRef(href) || strings.Contains(href, "#") {
		return "", xerr("FOUT1170", what+": "+strconv.Quote(href)+" is not a URI without a fragment identifier")
	}
	uri := href
	if !isAbsoluteURI(href) {
		if s.baseURI == "" {
			return "", xerr("FOUT1170", what+": the URI "+strconv.Quote(href)+" is relative and there is no static base URI")
		}
		uri = resolveURI(href, s.baseURI)
	}
	if err := c.step(1); err != nil {
		return "", err
	}
	key := uri + "\x00" + encoding
	if hasEncoding {
		key += "\x00e"
	}
	if anyChar {
		key += "\x00j"
	}
	if r, ok := c.d.texts[key]; ok {
		return r.text, r.err
	}
	text, err := readText(c, what, uri, encoding, hasEncoding, anyChar)
	if e, isErr := err.(*Error); err == nil || isErr && e.Space == NamespaceErrors {
		if c.d.texts == nil {
			c.d.texts = map[string]textResult{}
		}
		c.d.texts[key] = textResult{text, err}
	}
	return text, err
}

func readText(c *evalCtx, what, uri, encoding string, hasEncoding, anyChar bool) (string, error) {
	if hasEncoding && !validEncodingName(encoding) {
		return "", xerr("FOUT1190", what+": "+strconv.Quote(encoding)+" is not the name of an encoding")
	}
	if c.d.opts.Text == nil {
		return "", xerr("FOUT1170", what+": there is no resource "+strconv.Quote(uri))
	}
	res, err := c.d.opts.Text(uri)
	if err != nil {
		e := xerr("FOUT1170", what+": cannot get the resource "+strconv.Quote(uri)+": "+err.Error())
		e.Err = err
		return "", e
	}
	if res == nil {
		return "", xerr("FOUT1170", what+": there is no resource "+strconv.Quote(uri))
	}
	if err := c.checkString(len(res.Data)); err != nil {
		return "", err
	}
	if err := c.step(len(res.Data)/16 + 1); err != nil {
		return "", err
	}
	// the order from F&O 14.6.5: external information, XML rules, the argument, the byte order mark, UTF-8
	enc, inferred := res.Encoding, false
	if enc == "" && xmlMediaType(res.MediaType) {
		if enc = bomEncoding(res.Data); enc == "" {
			enc = xmlDeclEncoding(res.Data)
		}
		if enc == "" {
			enc = "utf-8"
		}
	}
	if enc == "" && hasEncoding {
		enc = encoding
	}
	if enc == "" {
		enc = bomEncoding(res.Data)
	}
	if enc == "" {
		enc, inferred = "utf-8", true
	}
	text, known, ok := decodeText(res.Data, enc)
	switch {
	case !known:
		return "", xerr("FOUT1190", what+": the encoding "+strconv.Quote(enc)+" is not supported")
	case !ok && inferred && !hasEncoding:
		return "", xerr("FOUT1200", what+": the resource "+strconv.Quote(uri)+" is not UTF-8 and its encoding is not known")
	case !ok:
		return "", xerr("FOUT1190", what+": the resource "+strconv.Quote(uri)+" cannot be decoded as "+enc)
	}
	if !anyChar {
		for _, r := range text {
			if !isXMLChar(r) {
				return "", xerr("FOUT1190", what+": the resource "+strconv.Quote(uri)+" has a character that is not allowed in XML (U+"+strings.ToUpper(strconv.FormatInt(int64(r), 16))+")")
			}
		}
	}
	return text, nil
}

// textLines splits a text into lines (F&O 14.6.6): a line ends with CR LF, CR or LF, and a last empty
// line is dropped.
func textLines(text string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			lines = append(lines, text[start:i])
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
			start = i + 1
		case '\n':
			lines = append(lines, text[start:i])
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

func init() {
	args := func(a []Sequence) (href, encoding string, hasEncoding bool) {
		if len(a) > 1 {
			return str(a[0]), str(a[1]), true
		}
		return str(a[0]), "", false
	}
	unparsed := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		href, enc, has := args(a)
		text, err := loadText(c, s, "fn:unparsed-text", href, enc, has, false)
		if err != nil {
			return nil, err
		}
		return seqStr(text), nil
	}
	fn("unparsed-text", "xs:string?", "xs:string?", unparsed)
	fn("unparsed-text", "xs:string?, xs:string", "xs:string?", unparsed)

	lines := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		href, enc, has := args(a)
		text, err := loadText(c, s, "fn:unparsed-text-lines", href, enc, has, false)
		if err != nil {
			return nil, err
		}
		parts := textLines(text)
		if err := c.checkLen(len(parts)); err != nil {
			return nil, err
		}
		out := make(Sequence, len(parts))
		for i, p := range parts {
			out[i] = String(p)
		}
		return out, nil
	}
	fn("unparsed-text-lines", "xs:string?", "xs:string*", lines)
	fn("unparsed-text-lines", "xs:string?, xs:string", "xs:string*", lines)

	available := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return seqBool(false), nil
		}
		href, enc, has := args(a)
		_, err := loadText(c, s, "fn:unparsed-text-available", href, enc, has, false)
		if e, ok := err.(*Error); err != nil && (!ok || e.Space != NamespaceErrors) {
			// a limit or a cancellation is not the answer "unavailable"
			return nil, err
		}
		return seqBool(err == nil), nil
	}
	fn("unparsed-text-available", "xs:string?", "xs:boolean", available)
	fn("unparsed-text-available", "xs:string?, xs:string", "xs:boolean", available)

	jsonDoc := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		o, err := readJSONOptions(c, a, false)
		if err != nil || len(a[0]) == 0 {
			return nil, err
		}
		text, err := loadText(c, s, "fn:json-doc", str(a[0]), "", false, true)
		if err != nil {
			return nil, err
		}
		// a character outside XML becomes a JSON escape (F&O 17.5.2), so it goes to the fallback function
		if strings.IndexFunc(text, func(r rune) bool { return !isXMLChar(r) }) >= 0 {
			var b strings.Builder
			for _, r := range text {
				if isXMLChar(r) {
					b.WriteRune(r)
				} else {
					b.WriteString(jsonEscape(r))
				}
			}
			text = b.String()
		}
		v := &jsonValues{c: c}
		if err := readJSON(c, text, o, v); err != nil {
			return nil, err
		}
		return v.result, nil
	}
	fn("json-doc", "xs:string?", "item()?", jsonDoc)
	fn("json-doc", "xs:string?, map(*)", "item()?", jsonDoc)
}
