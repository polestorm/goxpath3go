// Command qt3run runs the XPath 3.1 test cases of the W3C QT3 test suite
// (fetched by tools/qt3fetch into testdata/qt3/suite) against goxpath3go and
// reports, for every test case, whether the result satisfies the assertions
// of the suite.
//
//	qt3run [-root testdata/qt3] [-set regexp] [-case regexp] [-out file.tsv] [-v]
//	qt3run -summary file.tsv                        write the counts of every test set
//	qt3run -known testdata/qt3/known.tsv -check     fail when the outcomes differ from the known ones
//	qt3run -known testdata/qt3/known.tsv -update    rewrite the list of known failures
//
// Every test case gets one of these outcomes:
//
//	pass     the result satisfies the assertions of the test case
//	fail     the result, or the error, is not what the test case expects
//	skip     the test case does not apply: it is not for XPath 3.1, or it
//	         requires a feature outside the scope of goxpath3go (ADR 0001)
//
// The summary on standard output counts the outcomes for each directory of
// the suite; -out writes one line for each test case.
//
// The file of known failures has one line for each test case that fails:
// test set, test case and a reason, separated by tabs. With -check the run
// fails when a test case fails that is not in the file, or when a test case
// of the file passes or no longer runs, so the file always says exactly what
// does not work.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/polestorm/goxpath3go/xpath3"
)

// fotsURI is the base URI of the files of the suite.
const fotsURI = "http://www.w3.org/fots/"

type dependency struct {
	Type      string `xml:"type,attr"`
	Value     string `xml:"value,attr"`
	Satisfied string `xml:"satisfied,attr"`
}

type source struct {
	Role string `xml:"role,attr"`
	File string `xml:"file,attr"`
	URI  string `xml:"uri,attr"`
}

type param struct {
	Name     string `xml:"name,attr"`
	Select   string `xml:"select,attr"`
	As       string `xml:"as,attr"`
	Declared string `xml:"declared,attr"`
}

type environment struct {
	Name       string   `xml:"name,attr"`
	Ref        string   `xml:"ref,attr"`
	Sources    []source `xml:"source"`
	Params     []param  `xml:"param"`
	Namespaces []struct {
		Prefix string `xml:"prefix,attr"`
		URI    string `xml:"uri,attr"`
	} `xml:"namespace"`
	BaseURI []struct {
		URI string `xml:"uri,attr"`
	} `xml:"static-base-uri"`
	Schemas     []struct{} `xml:"schema"`
	Collections []struct{} `xml:"collection"`
	Resources   []struct {
		File      string `xml:"file,attr"`
		URI       string `xml:"uri,attr"`
		MediaType string `xml:"media-type,attr"`
		Encoding  string `xml:"encoding,attr"`
	} `xml:"resource"`
	Formats []struct {
		Attrs []xml.Attr `xml:",any,attr"`
	} `xml:"decimal-format"`
	Collations  []struct{} `xml:"collation"`
	ContextItem []struct {
		Select string `xml:"select,attr"`
	} `xml:"context-item"`
	// dir: the directory of the file the environment is defined in (file paths are relative to it)
	dir string
}

// assertion is one node of the tree under <result>.
type assertion struct {
	XMLName  xml.Name
	Code     string      `xml:"code,attr"`
	File     string      `xml:"file,attr"`
	Norm     string      `xml:"normalize-space,attr"`
	Text     string      `xml:",chardata"`
	Children []assertion `xml:",any"`
}

type testCase struct {
	Name         string        `xml:"name,attr"`
	Dependencies []dependency  `xml:"dependency"`
	Environment  []environment `xml:"environment"`
	Test         struct {
		File string `xml:"file,attr"`
		Text string `xml:",chardata"`
	} `xml:"test"`
	Result struct {
		Assertions []assertion `xml:",any"`
	} `xml:"result"`
}

type testSet struct {
	Name         string        `xml:"name,attr"`
	Dependencies []dependency  `xml:"dependency"`
	Environments []environment `xml:"environment"`
	Cases        []testCase    `xml:"test-case"`
}

type catalog struct {
	Environments []environment `xml:"environment"`
	Sets         []struct {
		Name string `xml:"name,attr"`
		File string `xml:"file,attr"`
	} `xml:"test-set"`
}

func unmarshal(data []byte, v any) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.CharsetReader = func(label string, r io.Reader) (io.Reader, error) {
		switch strings.ToLower(label) {
		case "us-ascii", "ascii":
			return r, nil
		case "iso-8859-1", "latin1":
			b, err := io.ReadAll(r)
			if err != nil {
				return nil, err
			}
			out := make([]rune, len(b))
			for i, c := range b {
				out[i] = rune(c)
			}
			return strings.NewReader(string(out)), nil
		}
		return nil, fmt.Errorf("encoding %q is not supported", label)
	}
	return d.Decode(v)
}

// Features of the suite that goxpath3go has; a test case that requires any other feature is skipped.
var supported = map[string]bool{
	"higherOrderFunctions":            true,
	"namespace-axis":                  true,
	"simple-uca-fallback":             true,
	"non_unicode_codepoint_collation": true,
	"arbitraryPrecisionDecimal":       true,
	"serialization":                   true,
}

// applies reports whether the dependencies allow the test case to run; reason says why not.
// xpath20: a run in XPath 2.0 mode (-xpath20): test cases for XP20 and XP20+, the test expression compiled
// with CompileOptions.Language equal to LanguageXPath20. The assertion expressions stay in XPath 3.1.
var xpath20 bool

func applies(set, tc []dependency) (ok bool, reason string) {
	var specs []string
	for _, d := range tc {
		if d.Type == "spec" {
			specs = append(specs, d.Value)
		}
	}
	if specs == nil {
		for _, d := range set {
			if d.Type == "spec" {
				specs = append(specs, d.Value)
			}
		}
	}
	if len(specs) > 0 {
		found := false
		for _, v := range specs {
			for _, f := range strings.Fields(v) {
				switch f {
				case "XP20+":
					found = true
				case "XP30+", "XP31+", "XP31":
					found = found || !xpath20
				case "XP20":
					found = found || xpath20
				}
			}
		}
		if !found {
			return false, "spec " + strings.Join(specs, " ")
		}
	}
	for _, d := range append(append([]dependency{}, set...), tc...) {
		want := d.Satisfied != "false"
		switch d.Type {
		case "spec":
		case "feature":
			for _, v := range strings.Fields(d.Value) {
				if supported[v] != want {
					return false, "feature " + v + "=" + strconv.FormatBool(want)
				}
			}
		case "xml-version":
			if (strings.Contains(d.Value, "1.0")) != want {
				return false, "xml-version " + d.Value
			}
		case "xsd-version":
			if (d.Value == "1.1") != want {
				return false, "xsd-version " + d.Value
			}
		case "language", "default-language":
			if (d.Value == "en") != want {
				return false, d.Type + " " + d.Value
			}
		case "format-integer-sequence":
			// The numbering sequences of goxpath3go: decimal digits of any family, letters, roman numerals, words.
			if (d.Value == "\u0661") != want {
				return false, d.Type + " " + d.Value
			}
		case "unicode-normalization-form":
			// NFC, NFD, NFKC and NFKD; not the fully normalized form.
			if (d.Value != "FULLY-NORMALIZED") != want {
				return false, d.Type + " " + d.Value
			}
		case "limits", "calendar", "unicode-version":
			if want {
				return false, d.Type + " " + d.Value
			}
		default:
			return false, d.Type + " " + d.Value
		}
	}
	return true, ""
}

type runner struct {
	root    string
	globals map[string]*environment
	docs    map[string]*xpath3.Document
	byURI   map[string]*xpath3.Document
	seq     int
	timeout time.Duration
}

func (r *runner) file(p string) string {
	return filepath.Join(r.root, "suite", filepath.FromSlash(p))
}

func (r *runner) doc(file, uri string) (*xpath3.Document, error) {
	if d, ok := r.docs[file]; ok {
		return d, nil
	}
	f, err := os.Open(r.file(file))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if uri == "" {
		uri = fotsURI + file
	}
	r.seq++
	d, err := xpath3.Parse(bufio.NewReader(f), xpath3.ParseOptions{URI: uri, Sequence: r.seq})
	if err != nil {
		return nil, err
	}
	r.docs[file] = d
	r.byURI[uri] = d
	return d, nil
}

var resultVar = xpath3.Name{Local: "result"}

// prepared is an environment made ready for one test case.
type prepared struct {
	compile xpath3.CompileOptions
	eval    xpath3.EvalOptions
	item    xpath3.Item
}

var errSkip = errors.New("skip")

func (r *runner) prepare(env *environment, dir string) (*prepared, string, error) {
	p := &prepared{}
	// Without a static base URI in the environment, relative URIs are relative to the directory of the test set.
	p.compile.BaseURI = fotsURI + dir + "/"
	ns := xpath3.Namespaces{}
	p.compile.Namespaces = ns
	p.eval.Variables = map[xpath3.Name]xpath3.Sequence{}
	p.eval.Doc = func(uri string) (*xpath3.Document, error) {
		if d, ok := r.byURI[uri]; ok {
			return d, nil
		}
		// A document of the suite that no environment names: read it from the directory of the suite.
		if file, ok := strings.CutPrefix(uri, fotsURI); ok && !strings.Contains(file, "..") {
			if d, err := r.doc(file, uri); err == nil {
				return d, nil
			}
		}
		return nil, nil
	}
	resources := map[string]func() (*xpath3.TextResource, error){}
	p.eval.Text = func(uri string) (*xpath3.TextResource, error) {
		if get, ok := resources[uri]; ok {
			return get()
		}
		// A file of the suite that no environment names.
		if file, ok := strings.CutPrefix(uri, fotsURI); ok && !strings.Contains(file, "..") {
			if data, err := os.ReadFile(r.file(file)); err == nil {
				return &xpath3.TextResource{Data: data}, nil
			}
		}
		return nil, nil
	}
	if env == nil {
		return p, "", nil
	}
	switch {
	case len(env.Schemas) > 0:
		return nil, "environment with a schema", errSkip
	case len(env.Collections) > 0:
		return nil, "environment with a collection", errSkip
	case len(env.Collations) > 0:
		return nil, "environment with a collation", errSkip
	}
	for _, res := range env.Resources {
		file := r.file(path.Join(env.dir, res.File))
		uri := res.URI
		if !strings.Contains(uri, ":") {
			// A relative URI is relative to the file of the test set, which is the static base URI.
			uri = fotsURI + path.Join(env.dir, uri)
		}
		resources[uri] = func() (*xpath3.TextResource, error) {
			data, err := os.ReadFile(file)
			if err != nil {
				return nil, err
			}
			return &xpath3.TextResource{Data: data, Encoding: res.Encoding, MediaType: res.MediaType}, nil
		}
	}
	for _, f := range env.Formats {
		if p.compile.DecimalFormats == nil {
			p.compile.DecimalFormats = map[xpath3.Name]xpath3.DecimalFormat{}
		}
		name, format := decimalFormat(f.Attrs)
		p.compile.DecimalFormats[name] = format
	}
	for _, n := range env.Namespaces {
		if n.Prefix == "" {
			p.compile.DefaultElementNamespace = n.URI
		} else {
			ns[n.Prefix] = n.URI
		}
	}
	for _, b := range env.BaseURI {
		p.compile.BaseURI = b.URI
		if b.URI == "#UNDEFINED" {
			p.compile.BaseURI = ""
		}
	}
	for _, s := range env.Sources {
		d, err := r.doc(path.Join(env.dir, s.File), s.URI)
		if err != nil && s.Role == "" {
			// A document that is only available to fn:doc and cannot be read is not available: the test
			// case expects the error of fn:doc.
			continue
		}
		if err != nil {
			return nil, "source " + s.File + ": " + err.Error(), err
		}
		switch {
		case s.Role == ".":
			p.item = d.Root()
		case strings.HasPrefix(s.Role, "$"):
			name := xpath3.Name{Local: s.Role[1:]}
			p.compile.Variables = append(p.compile.Variables, name)
			p.eval.Variables[name] = xpath3.Sequence{d.Root()}
		}
	}
	for _, prm := range env.Params {
		name := xpath3.Name{Local: prm.Name}
		var v xpath3.Sequence
		if prm.Select != "" {
			e, err := xpath3.Compile(prm.Select, xpath3.CompileOptions{Namespaces: ns})
			if err != nil {
				return nil, "param " + prm.Name + ": " + err.Error(), err
			}
			if v, err = e.Evaluate(context.Background(), nil, xpath3.EvalOptions{}); err != nil {
				return nil, "param " + prm.Name + ": " + err.Error(), err
			}
		}
		p.compile.Variables = append(p.compile.Variables, name)
		p.eval.Variables[name] = v
	}
	for _, ci := range env.ContextItem {
		e, err := xpath3.Compile(ci.Select, xpath3.CompileOptions{Namespaces: ns})
		if err != nil {
			return nil, "context-item: " + err.Error(), err
		}
		v, err := e.Evaluate(context.Background(), nil, xpath3.EvalOptions{})
		if err != nil || len(v) != 1 {
			return nil, "context-item is not one item", errSkip
		}
		p.item = v[0]
	}
	return p, "", nil
}

// outcome of one test case.
type outcome struct {
	set, name, status, detail string
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = strings.ToValidUTF8(s[:300], "") + "…"
	}
	return s
}

func (r *runner) run(set *testSet, dir string, tc *testCase, local map[string]*environment) (status, detail string) {
	if ok, reason := applies(set.Dependencies, tc.Dependencies); !ok {
		return "skip", reason
	}
	var env *environment
	if len(tc.Environment) > 0 {
		env = &tc.Environment[0]
		if env.Ref != "" {
			if e, ok := local[env.Ref]; ok {
				env = e
			} else if e, ok := r.globals[env.Ref]; ok {
				env = e
			} else {
				return "fail", "unknown environment " + env.Ref
			}
		} else {
			env.dir = dir
		}
	}
	p, reason, err := r.prepare(env, dir)
	if err == errSkip {
		return "skip", reason
	}
	if err != nil {
		return "fail", "environment: " + reason
	}
	text := tc.Test.Text
	if tc.Test.File != "" {
		data, err := os.ReadFile(r.file(path.Join(dir, tc.Test.File)))
		if err != nil {
			return "fail", err.Error()
		}
		text = string(data)
	}
	var result xpath3.Sequence
	var runErr error
	compile := p.compile
	if xpath20 {
		compile.Language = xpath3.LanguageXPath20
	}
	e, err := xpath3.Compile(text, compile)
	if err != nil {
		runErr = err
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
		result, runErr = e.Evaluate(ctx, p.item, p.eval)
		cancel()
	}
	if len(tc.Result.Assertions) != 1 {
		return "fail", "the test case has no single assertion"
	}
	ok, why := r.check(&tc.Result.Assertions[0], result, runErr, p, dir)
	if ok {
		return "pass", ""
	}
	return "fail", oneLine(why)
}

func errCode(err error) string {
	var x *xpath3.Error
	if errors.As(err, &x) {
		// A limit of goxpath3go is what the suite calls XPDY0130 (an implementation-dependent limit).
		if strings.HasPrefix(x.Code, "xpath3-limit-") {
			return "XPDY0130"
		}
		return x.Code
	}
	return "?"
}

// evalWith evaluates an expression of an assertion with $result bound to the result of the test.
func (r *runner) evalWith(src string, result xpath3.Sequence, p *prepared) (xpath3.Sequence, error) {
	opts := xpath3.CompileOptions{Namespaces: p.compile.Namespaces, Variables: []xpath3.Name{resultVar}}
	e, err := xpath3.Compile(src, opts)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	return e.Evaluate(ctx, nil, xpath3.EvalOptions{Variables: map[xpath3.Name]xpath3.Sequence{resultVar: result}, Doc: p.eval.Doc})
}

func isTrue(v xpath3.Sequence) bool {
	if len(v) != 1 {
		return false
	}
	a, ok := v[0].(xpath3.Atomic)
	return ok && a.Type() == xpath3.TypeBoolean && a.Bool()
}

func (r *runner) check(a *assertion, result xpath3.Sequence, runErr error, p *prepared, dir string) (bool, string) {
	kind := a.XMLName.Local
	switch kind {
	case "any-of":
		var whys []string
		for i := range a.Children {
			ok, why := r.check(&a.Children[i], result, runErr, p, dir)
			if ok {
				return true, ""
			}
			whys = append(whys, why)
		}
		return false, "none of: " + strings.Join(whys, " | ")
	case "all-of":
		for i := range a.Children {
			if ok, why := r.check(&a.Children[i], result, runErr, p, dir); !ok {
				return false, why
			}
		}
		return true, ""
	case "not":
		if len(a.Children) == 1 {
			ok, _ := r.check(&a.Children[0], result, runErr, p, dir)
			return !ok, "not: the inner assertion holds"
		}
		return false, "bad not"
	case "error":
		if runErr == nil {
			return false, "expected error " + a.Code + ", got " + show(result)
		}
		if a.Code == "*" || errCode(runErr) == a.Code {
			return true, ""
		}
		// code written as Q{namespace}name: an error raised by fn:error with its own name
		if rest, ok := strings.CutPrefix(a.Code, "Q{"); ok {
			var x *xpath3.Error
			if space, local, ok := strings.Cut(rest, "}"); ok && errors.As(runErr, &x) && x.Space == space && x.Code == local {
				return true, ""
			}
		}
		return false, "expected error " + a.Code + ", got " + runErr.Error()
	}
	if runErr != nil {
		return false, "error " + runErr.Error()
	}
	text := a.Text
	xp := func(src string) (bool, string) {
		v, err := r.evalWith(src, result, p)
		if err != nil {
			return false, kind + " " + text + ": " + err.Error() + "; result " + show(result)
		}
		if !isTrue(v) {
			return false, kind + " " + text + ": result " + show(result)
		}
		return true, ""
	}
	switch kind {
	case "assert-true", "assert-false":
		if len(result) == 1 {
			if b, ok := result[0].(xpath3.Atomic); ok && b.Type() == xpath3.TypeBoolean && b.Bool() == (kind == "assert-true") {
				return true, ""
			}
		}
		return false, kind + ": result " + show(result)
	case "assert-empty":
		return len(result) == 0, "assert-empty: result " + show(result)
	case "assert-count":
		n, _ := strconv.Atoi(strings.TrimSpace(text))
		return len(result) == n, "assert-count " + text + ": result has " + strconv.Itoa(len(result)) + " items"
	case "assert":
		v, err := r.evalWith(text, result, p)
		if err != nil {
			return false, "assert " + text + ": " + err.Error() + "; result " + show(result)
		}
		b, err := r.evalWith("boolean($result)", v, p)
		if err != nil || !isTrue(b) {
			return false, "assert " + text + ": result " + show(result)
		}
		return true, ""
	case "assert-eq":
		return xp("$result eq (" + text + ")")
	case "assert-deep-eq":
		return xp("deep-equal($result, (" + text + "))")
	case "assert-type":
		return xp("$result instance of " + text)
	case "assert-permutation":
		want, err := r.evalWith(text, nil, p)
		if err != nil {
			return false, "assert-permutation " + text + ": " + err.Error()
		}
		if len(want) != len(result) {
			return false, "assert-permutation " + text + ": result " + show(result)
		}
		used := make([]bool, len(want))
		for _, it := range result {
			found := false
			for j := range want {
				if used[j] {
					continue
				}
				v, err := r.evalWith("deep-equal($result[1], $result[2])", xpath3.Sequence{it, want[j]}, p)
				if err == nil && isTrue(v) {
					used[j], found = true, true
					break
				}
			}
			if !found {
				return false, "assert-permutation " + text + ": result " + show(result)
			}
		}
		return true, ""
	case "assert-string-value":
		v, err := r.evalWith(`string-join(for $r in $result return string($r), " ")`, result, p)
		if err != nil || len(v) != 1 {
			return false, "assert-string-value: the result has no string value: " + show(result)
		}
		got := v[0].(xpath3.Atomic).String()
		if a.Norm == "true" {
			got, text = strings.Join(strings.Fields(got), " "), strings.Join(strings.Fields(text), " ")
		}
		return got == text, "assert-string-value " + strconv.Quote(text) + ": got " + strconv.Quote(got)
	case "assert-xml":
		if a.File != "" {
			data, err := os.ReadFile(r.file(path.Join(dir, a.File)))
			if err != nil {
				return false, err.Error()
			}
			text = string(data)
		}
		got, err := serialize(result)
		if err != nil {
			return false, "assert-xml: " + err.Error()
		}
		// white space around the expected XML belongs to how the test is written, not to the result
		text = strings.TrimSpace(text)
		if got == text {
			return true, ""
		}
		gd, err1 := xpath3.Parse(strings.NewReader("<w>"+got+"</w>"), xpath3.ParseOptions{})
		wd, err2 := xpath3.Parse(strings.NewReader("<w>"+text+"</w>"), xpath3.ParseOptions{})
		if err1 == nil && err2 == nil {
			v, err := r.evalWith("deep-equal($result[1], $result[2])", xpath3.Sequence{gd.Root(), wd.Root()}, p)
			if err == nil && isTrue(v) {
				return true, ""
			}
		}
		return false, "assert-xml " + text + ": got " + got
	}
	return false, "assertion " + kind + " is not implemented"
}

// show describes a result in a failure message.
func show(s xpath3.Sequence) string {
	if len(s) == 0 {
		return "()"
	}
	parts := make([]string, 0, len(s))
	for i, it := range s {
		if i == 8 {
			parts = append(parts, "… ("+strconv.Itoa(len(s))+" items)")
			break
		}
		switch v := it.(type) {
		case xpath3.Atomic:
			parts = append(parts, v.Type().String()+"("+v.String()+")")
		case *xpath3.Node:
			x, _ := serialize(xpath3.Sequence{v})
			if v.Kind() == xpath3.KindAttribute {
				x = "@" + v.QName() + "=" + v.Value()
			}
			parts = append(parts, v.Kind().String()+" "+x)
		case *xpath3.Map:
			parts = append(parts, "map")
		case *xpath3.Array:
			parts = append(parts, "array")
		default:
			parts = append(parts, "function")
		}
	}
	return strings.Join(parts, ", ")
}

var textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#13;")
var attrEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;", "\n", "&#10;", "\t", "&#9;", "\r", "&#13;")

// serialize writes a sequence as XML text, enough to compare it with the expected XML of assert-xml.
func serialize(s xpath3.Sequence) (string, error) {
	var b strings.Builder
	prevAtomic := false
	for _, it := range s {
		switch v := it.(type) {
		case xpath3.Atomic:
			if prevAtomic {
				b.WriteByte(' ')
			}
			b.WriteString(textEscaper.Replace(v.String()))
			prevAtomic = true
			continue
		case *xpath3.Node:
			if v.Kind() == xpath3.KindAttribute || v.Kind() == xpath3.KindNamespace {
				return "", errors.New("an attribute or namespace node cannot be serialized")
			}
			writeNode(&b, v, true)
		default:
			return "", errors.New("a function, map or array cannot be serialized")
		}
		prevAtomic = false
	}
	return b.String(), nil
}

func writeNode(b *strings.Builder, n *xpath3.Node, top bool) {
	switch n.Kind() {
	case xpath3.KindDocument:
		for _, c := range n.Children() {
			writeNode(b, c, top)
		}
	case xpath3.KindElement:
		b.WriteString("<" + n.QName())
		decls := n.DeclaredNamespaces()
		if top {
			decls = decls[:0]
			for _, d := range n.InScopeNamespaces() {
				if d.Prefix != "xml" {
					decls = append(decls, d)
				}
			}
		}
		for _, d := range decls {
			if d.Prefix == "" {
				b.WriteString(` xmlns="` + attrEscaper.Replace(d.URI) + `"`)
			} else {
				b.WriteString(" xmlns:" + d.Prefix + `="` + attrEscaper.Replace(d.URI) + `"`)
			}
		}
		for _, a := range n.Attrs() {
			b.WriteString(" " + a.QName() + `="` + attrEscaper.Replace(a.Value()) + `"`)
		}
		if n.NumChildren() == 0 {
			b.WriteString("/>")
			return
		}
		b.WriteString(">")
		for _, c := range n.Children() {
			writeNode(b, c, false)
		}
		b.WriteString("</" + n.QName() + ">")
	case xpath3.KindText:
		b.WriteString(textEscaper.Replace(n.Value()))
	case xpath3.KindComment:
		b.WriteString("<!--" + n.Value() + "-->")
	case xpath3.KindProcInst:
		b.WriteString("<?" + n.Local() + " " + n.Value() + "?>")
	}
}

func main() {
	root := flag.String("root", "testdata/qt3", "directory with the suite in <root>/suite")
	setRE := flag.String("set", "", "run only the test sets whose file matches this regular expression")
	caseRE := flag.String("case", "", "run only the test cases whose name matches this regular expression")
	out := flag.String("out", "", "write one line for each test case to this file")
	verbose := flag.Bool("v", false, "print every failure")
	timeout := flag.Duration("timeout", 10*time.Second, "time limit of one evaluation")
	flag.StringVar(&summaryFile, "summary", "", "write the counts of every test set to this file")
	flag.StringVar(&knownFile, "known", "", "file with the known failures")
	flag.BoolVar(&checkKnown, "check", false, "fail when the outcomes differ from the known failures")
	flag.BoolVar(&xpath20, "xpath20", false, "run the test cases for XPath 2.0 in the XPath 2.0 mode")
	flag.BoolVar(&updateKnown, "update", false, "rewrite the file with the known failures")
	flag.Parse()
	if err := run(*root, *setRE, *caseRE, *out, *verbose, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, "qt3run:", err)
		os.Exit(1)
	}
}

func run(root, setRE, caseRE, out string, verbose bool, timeout time.Duration) error {
	r := &runner{root: root, globals: map[string]*environment{}, docs: map[string]*xpath3.Document{}, byURI: map[string]*xpath3.Document{}, timeout: timeout}
	data, err := os.ReadFile(r.file("catalog.xml"))
	if err != nil {
		return fmt.Errorf("%w (fetch the suite with tools/qt3fetch)", err)
	}
	var cat catalog
	if err := unmarshal(data, &cat); err != nil {
		return err
	}
	for i := range cat.Environments {
		r.globals[cat.Environments[i].Name] = &cat.Environments[i]
	}
	var sets, cases *regexp.Regexp
	if setRE != "" {
		if sets, err = regexp.Compile(setRE); err != nil {
			return err
		}
	}
	if caseRE != "" {
		if cases, err = regexp.Compile(caseRE); err != nil {
			return err
		}
	}
	var outcomes []outcome
	for _, s := range cat.Sets {
		if sets != nil && !sets.MatchString(s.File) {
			continue
		}
		data, err := os.ReadFile(r.file(s.File))
		if err != nil {
			return err
		}
		var ts testSet
		if err := unmarshal(data, &ts); err != nil {
			return fmt.Errorf("%s: %w", s.File, err)
		}
		dir := path.Dir(s.File)
		local := map[string]*environment{}
		for i := range ts.Environments {
			ts.Environments[i].dir = dir
			local[ts.Environments[i].Name] = &ts.Environments[i]
		}
		for i := range ts.Cases {
			tc := &ts.Cases[i]
			if cases != nil && !cases.MatchString(tc.Name) {
				continue
			}
			status, detail := r.safeRun(&ts, dir, tc, local)
			outcomes = append(outcomes, outcome{s.File, tc.Name, status, detail})
			if verbose && status == "fail" {
				fmt.Printf("FAIL %s %s: %s\n", s.File, tc.Name, detail)
			}
		}
	}
	type count struct{ pass, fail, skip int }
	dirs := map[string]*count{}
	total := &count{}
	for _, o := range outcomes {
		d, _, _ := strings.Cut(o.set, "/")
		c := dirs[d]
		if c == nil {
			c = &count{}
			dirs[d] = c
		}
		for _, x := range []*count{c, total} {
			switch o.status {
			case "pass":
				x.pass++
			case "fail":
				x.fail++
			default:
				x.skip++
			}
		}
	}
	names := make([]string, 0, len(dirs))
	for d := range dirs {
		names = append(names, d)
	}
	sort.Strings(names)
	fmt.Println("directory\tpass\tfail\tskip")
	for _, d := range names {
		fmt.Printf("%s\t%d\t%d\t%d\n", d, dirs[d].pass, dirs[d].fail, dirs[d].skip)
	}
	fmt.Printf("total\t%d\t%d\t%d\n", total.pass, total.fail, total.skip)
	if summaryFile != "" {
		type setCount struct{ pass, fail, skip int }
		per := map[string]*setCount{}
		var order []string
		for _, o := range outcomes {
			c := per[o.set]
			if c == nil {
				c = &setCount{}
				per[o.set] = c
				order = append(order, o.set)
			}
			switch o.status {
			case "pass":
				c.pass++
			case "fail":
				c.fail++
			default:
				c.skip++
			}
		}
		var b strings.Builder
		b.WriteString("# test set\tpass\tfail\tskip\n")
		for _, set := range order {
			fmt.Fprintf(&b, "%s\t%d\t%d\t%d\n", set, per[set].pass, per[set].fail, per[set].skip)
		}
		fmt.Fprintf(&b, "total\t%d\t%d\t%d\n", total.pass, total.fail, total.skip)
		if err := os.WriteFile(summaryFile, []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	if knownFile != "" {
		if err := known(outcomes, sets == nil && cases == nil); err != nil {
			return err
		}
	}
	if out != "" {
		var b strings.Builder
		b.WriteString("# test set\ttest case\toutcome\tdetail\n")
		for _, o := range outcomes {
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", o.set, o.name, o.status, o.detail)
		}
		return os.WriteFile(out, []byte(b.String()), 0o644)
	}
	return nil
}

// safeRun turns a panic of the library into a failure of the test case, so that one bug does not hide the rest.
func (r *runner) safeRun(set *testSet, dir string, tc *testCase, local map[string]*environment) (status, detail string) {
	defer func() {
		if p := recover(); p != nil {
			status, detail = "fail", "PANIC: "+oneLine(fmt.Sprint(p))
		}
	}()
	return r.run(set, dir, tc, local)
}

var (
	summaryFile             string
	knownFile               string
	checkKnown, updateKnown bool
)

// reason classifies a failure for the file of known failures: what is missing, not the whole message.
func reason(detail string) string {
	switch {
	case strings.Contains(detail, "dates, times and durations are not supported"):
		return "dates and durations (stage 2)"
	case strings.Contains(detail, "there is no function"):
		_, rest, _ := strings.Cut(detail, "there is no function ")
		name, _, _ := strings.Cut(rest, " ")
		return "no function " + strings.TrimRight(name, "#0123456789")
	case strings.Contains(detail, "xpath3-limit-"):
		return "limit"
	case strings.HasPrefix(detail, "PANIC"):
		return "panic"
	}
	return "wrong result"
}

// known compares the outcomes with the file of known failures, or rewrites the file.
func known(outcomes []outcome, whole bool) error {
	if updateKnown {
		if !whole {
			return errors.New("-update needs a run of the whole suite (no -set, no -case)")
		}
		var b strings.Builder
		b.WriteString("# Test cases of QT3 that apply to goxpath3go and fail. Written by qt3run -update; do not edit.\n")
		b.WriteString("# test set\ttest case\treason\n")
		for _, o := range outcomes {
			if o.status == "fail" {
				fmt.Fprintf(&b, "%s\t%s\t%s\n", o.set, o.name, reason(o.detail))
			}
		}
		return os.WriteFile(knownFile, []byte(b.String()), 0o644)
	}
	data, err := os.ReadFile(knownFile)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 2 {
			return fmt.Errorf("%s: bad line %q", knownFile, line)
		}
		want[f[0]+"\t"+f[1]] = true
	}
	if !checkKnown {
		return nil
	}
	var diffs []string
	seen := map[string]bool{}
	for _, o := range outcomes {
		key := o.set + "\t" + o.name
		seen[key] = true
		switch {
		case o.status == "fail" && !want[key]:
			diffs = append(diffs, "new failure: "+o.set+" "+o.name+": "+o.detail)
		case o.status != "fail" && want[key]:
			diffs = append(diffs, "known failure now has the outcome "+o.status+": "+o.set+" "+o.name)
		}
	}
	if whole {
		for key := range want {
			if !seen[key] {
				diffs = append(diffs, "known failure is not in the suite: "+strings.ReplaceAll(key, "\t", " "))
			}
		}
	}
	if len(diffs) == 0 {
		return nil
	}
	sort.Strings(diffs)
	for i, d := range diffs {
		if i == 50 {
			fmt.Fprintf(os.Stderr, "… and %d more\n", len(diffs)-50)
			break
		}
		fmt.Fprintln(os.Stderr, d)
	}
	return fmt.Errorf("%d differences from %s", len(diffs), knownFile)
}

// decimalFormat reads a decimal-format element of an environment: its name (with the prefixes that the element
// itself declares) and its properties.
func decimalFormat(attrs []xml.Attr) (xpath3.Name, xpath3.DecimalFormat) {
	var name xpath3.Name
	var f xpath3.DecimalFormat
	prefixes := map[string]string{}
	for _, a := range attrs {
		if a.Name.Space == "xmlns" {
			prefixes[a.Name.Local] = a.Value
		}
	}
	char := func(s string) rune {
		r, _ := utf8.DecodeRuneInString(s)
		return r
	}
	for _, a := range attrs {
		if a.Name.Space != "" {
			continue
		}
		switch a.Name.Local {
		case "name":
			if prefix, local, ok := strings.Cut(a.Value, ":"); ok {
				name = xpath3.Name{Space: prefixes[prefix], Local: local}
			} else {
				name = xpath3.Name{Local: a.Value}
			}
		case "decimal-separator":
			f.DecimalSeparator = char(a.Value)
		case "grouping-separator":
			f.GroupingSeparator = char(a.Value)
		case "exponent-separator":
			f.ExponentSeparator = char(a.Value)
		case "minus-sign":
			f.MinusSign = char(a.Value)
		case "percent":
			f.Percent = char(a.Value)
		case "per-mille":
			f.PerMille = char(a.Value)
		case "zero-digit":
			f.ZeroDigit = char(a.Value)
		case "digit":
			f.Digit = char(a.Value)
		case "pattern-separator":
			f.PatternSeparator = char(a.Value)
		case "infinity":
			f.Infinity = a.Value
		case "NaN":
			f.NaN = a.Value
		}
	}
	return name, f
}
