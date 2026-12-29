package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Catalog of the QT3 suite: the same types and the same dependency filter as in tools/qt3run (the tools are separate
// modules, so the code is copied, not imported). We do not read the drivers/ and tools/ directories of the suite.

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

type environment struct {
	Name    string   `xml:"name,attr"`
	Ref     string   `xml:"ref,attr"`
	Sources []source `xml:"source"`
	Params  []struct {
		Name string `xml:"name,attr"`
	} `xml:"param"`
	Namespaces []struct {
		Prefix string `xml:"prefix,attr"`
		URI    string `xml:"uri,attr"`
	} `xml:"namespace"`
	BaseURI     []struct{} `xml:"static-base-uri"`
	Schemas     []struct{} `xml:"schema"`
	Collections []struct{} `xml:"collection"`
	Resources   []struct{} `xml:"resource"`
	Formats     []struct{} `xml:"decimal-format"`
	Collations  []struct{} `xml:"collation"`
	ContextItem []struct{} `xml:"context-item"`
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

// Features of the suite that goxpath3go has; a test case requiring another feature is not selected (as in qt3run).
var supported = map[string]bool{
	"higherOrderFunctions":            true,
	"namespace-axis":                  true,
	"simple-uca-fallback":             true,
	"non_unicode_codepoint_collation": true,
	"arbitraryPrecisionDecimal":       true,
	"serialization":                   true,
}

// applies reports whether the dependencies allow running the test case; reason says why not (copied from qt3run).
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
				case "XP20+", "XP30+", "XP31+", "XP31":
					found = true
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
			if (d.Value == "١") != want {
				return false, d.Type + " " + d.Value
			}
		case "unicode-normalization-form":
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

// qt3Case is a selected test case in the form every candidate gets.
type qt3Case struct {
	Set, Name string
	Expr      string
	Doc       string            // file of the context document (file system path) or ""
	NS        map[string]string // namespaces of the environment
	Assert    assertion
}

// Assertions we check the same way for every candidate. The others (assert, assert-xml, assert-permutation,
// assert-serialization-error, serialization-matches) need the $result variable or serialization, which not
// every candidate has: a test case with such an assertion is not selected.
var checkable = map[string]bool{
	"all-of": true, "any-of": true, "not": true, "assert-true": true, "assert-false": true, "assert-empty": true,
	"assert-count": true, "assert-string-value": true, "assert-eq": true, "assert-deep-eq": true,
	"assert-type": true, "error": true,
}

func assertionCheckable(a *assertion) bool {
	if !checkable[a.XMLName.Local] {
		return false
	}
	for i := range a.Children {
		if !assertionCheckable(&a.Children[i]) {
			return false
		}
	}
	return true
}

// environmentFair reports whether the environment can be given to every candidate; reason says why not.
func environmentFair(env *environment) (ok bool, reason string) {
	switch {
	case len(env.Params) > 0:
		return false, "environment: param"
	case len(env.Collations) > 0:
		return false, "environment: collation"
	case len(env.BaseURI) > 0:
		return false, "environment: static-base-uri"
	case len(env.Formats) > 0:
		return false, "environment: decimal-format"
	case len(env.Resources) > 0:
		return false, "environment: resource"
	case len(env.Collections) > 0:
		return false, "environment: collection"
	case len(env.Schemas) > 0:
		return false, "environment: schema"
	case len(env.ContextItem) > 0:
		return false, "environment: context-item"
	case len(env.Sources) > 1:
		return false, "environment: more than one source"
	}
	for _, s := range env.Sources {
		if s.Role != "." {
			return false, "environment: source that is not the context item"
		}
		if s.URI != "" {
			return false, "environment: source with a document URI"
		}
	}
	for _, n := range env.Namespaces {
		if n.Prefix == "" {
			return false, "environment: default element namespace"
		}
	}
	return true, ""
}

type selection struct {
	cases    []qt3Case
	total    int            // test cases in the catalog
	rejected map[string]int // reason -> count
	commit   string         // commit of the suite from the manifest
}

// selectCases reads the catalog and selects test cases: the dependency filter of qt3run and what can fairly be
// given to every candidate.
func selectCases(root string) (*selection, error) {
	file := func(p string) string { return filepath.Join(root, "suite", filepath.FromSlash(p)) }
	data, err := os.ReadFile(file("catalog.xml"))
	if err != nil {
		return nil, fmt.Errorf("%w (fetch the suite: go -C tools/qt3fetch run . fetch -root ../../testdata/qt3)", err)
	}
	var cat catalog
	if err := unmarshal(data, &cat); err != nil {
		return nil, err
	}
	globals := map[string]*environment{}
	for i := range cat.Environments {
		globals[cat.Environments[i].Name] = &cat.Environments[i]
	}
	sel := &selection{rejected: map[string]int{}, commit: manifestCommit(root)}
	reject := func(reason string) {
		// reasons with values (feature, version) are reduced to their kind, so that the header stays short
		if strings.HasPrefix(reason, "environment: ") || strings.HasPrefix(reason, "assertion") {
			sel.rejected[reason]++
		} else {
			sel.rejected["dependency (the filter of tools/qt3run)"]++
		}
	}
	for _, s := range cat.Sets {
		data, err := os.ReadFile(file(s.File))
		if err != nil {
			return nil, err
		}
		var ts testSet
		if err := unmarshal(data, &ts); err != nil {
			return nil, fmt.Errorf("%s: %w", s.File, err)
		}
		dir := path.Dir(s.File)
		local := map[string]*environment{}
		for i := range ts.Environments {
			ts.Environments[i].dir = dir
			local[ts.Environments[i].Name] = &ts.Environments[i]
		}
		for i := range ts.Cases {
			tc := &ts.Cases[i]
			sel.total++
			if ok, reason := applies(ts.Dependencies, tc.Dependencies); !ok {
				reject(reason)
				continue
			}
			c := qt3Case{Set: s.File, Name: tc.Name, NS: map[string]string{}}
			if len(tc.Environment) > 0 {
				env := &tc.Environment[0]
				if env.Ref != "" {
					if e, ok := local[env.Ref]; ok {
						env = e
					} else if e, ok := globals[env.Ref]; ok {
						env = e
					} else {
						reject("environment: unknown")
						continue
					}
				} else {
					env.dir = dir
				}
				if ok, reason := environmentFair(env); !ok {
					reject(reason)
					continue
				}
				for _, n := range env.Namespaces {
					c.NS[n.Prefix] = n.URI
				}
				for _, src := range env.Sources {
					c.Doc = file(path.Join(env.dir, src.File))
				}
			}
			if len(tc.Result.Assertions) != 1 || !assertionCheckable(&tc.Result.Assertions[0]) {
				reject("assertion that is not checked the same way for every candidate")
				continue
			}
			c.Assert = tc.Result.Assertions[0]
			c.Expr = tc.Test.Text
			if tc.Test.File != "" {
				data, err := os.ReadFile(file(path.Join(dir, tc.Test.File)))
				if err != nil {
					return nil, err
				}
				c.Expr = string(data)
			}
			sel.cases = append(sel.cases, c)
		}
	}
	return sel, nil
}

// manifestCommit reads the commit of the suite from the second line of testdata/qt3/manifest.tsv.
func manifestCommit(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "manifest.tsv"))
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		if _, rest, ok := strings.Cut(line, " commit "); ok {
			return strings.Fields(rest)[0]
		}
	}
	return "unknown"
}
