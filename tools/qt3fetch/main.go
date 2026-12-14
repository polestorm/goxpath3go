// Command qt3fetch downloads the W3C QT3 test suite for XPath and XQuery
// (https://github.com/w3c/qt3tests) at a pinned commit, writes or checks a
// manifest with SHA-256 sums, and counts the test cases that apply to an
// XPath 3.1 processor.
//
// The suite is not kept in the repository: files go to testdata/qt3/suite/
// (ignored by git), only testdata/qt3/manifest.tsv is committed.
//
//	qt3fetch update [-root testdata/qt3]   # download the pinned commit, select files, write manifest.tsv
//	qt3fetch fetch  [-root testdata/qt3]   # download when a file is missing or wrong, then check every sum
//	qt3fetch verify [-root testdata/qt3]   # check local files against manifest.tsv (offline)
//	qt3fetch count  [-root testdata/qt3]   # count test cases by XPath 3.1 applicability and dependency (offline)
//
// Selection: every file of the suite except the parts that are not test
// material: drivers/ and tools/ (code of and for other implementations, which
// this project does not read, docs/provenance.md), viewer/, releases/ and
// xqueryx.zip (an older packaged copy and the XQueryX form of the queries).
//
// The whole commit comes as one archive from codeload.github.com, so update
// and fetch make one request.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The suite and the commit the manifest is pinned to (ADR 0001).
const (
	repo   = "w3c/qt3tests"
	commit = "201a6e466940cdfc727f4babfedcde5332b9f578"
)

// Limits of what the tool accepts from the network.
const (
	maxFile  = 64 << 20  // one file of the suite
	maxTotal = 512 << 20 // all selected files together
	maxFiles = 20000
)

// entry is one line of manifest.tsv.
type entry struct {
	Path   string // path in the suite, slash-separated
	Size   int64
	SHA256 string
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	root := fs.String("root", "testdata/qt3", "directory with manifest.tsv; files go to <root>/suite")
	fs.Parse(os.Args[2:])
	var err error
	switch cmd {
	case "update":
		err = update(*root)
	case "fetch":
		err = fetch(*root)
	case "verify":
		err = verify(*root)
	case "count":
		err = count(*root, os.Stdout)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "qt3fetch:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: qt3fetch update|fetch|verify|count [-root dir]")
	os.Exit(2)
}

// selected reports whether a file of the suite is test material (see the package comment).
func selected(p string) bool {
	if p == "xqueryx.zip" {
		return false
	}
	for _, dir := range []string{"drivers/", "tools/", "viewer/", "releases/"} {
		if strings.HasPrefix(p, dir) {
			return false
		}
	}
	return true
}

// safePath reports whether p is a clean relative slash-separated path that stays inside the suite directory.
func safePath(p string) bool {
	if p == "" || path.IsAbs(p) || strings.ContainsAny(p, "\\\x00") || path.Clean(p) != p {
		return false
	}
	return p != ".." && !strings.HasPrefix(p, "../")
}

func local(root, p string) string {
	return filepath.Join(root, "suite", filepath.FromSlash(p))
}

// download reads the archive of the pinned commit and stores every regular file for which keep returns true.
// It returns the entries of the stored files.
func download(root string, keep func(p string) bool) ([]entry, error) {
	u := "https://codeload.github.com/" + repo + "/tar.gz/" + commit
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "qt3fetch")
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	return extract(resp.Body, root, keep)
}

// extract reads a gzipped tar archive whose paths start with one top directory (as GitHub makes them).
func extract(r io.Reader, root string, keep func(p string) bool) ([]entry, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(zr)
	var out []entry
	var total int64
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue // directories; links are not test material and are never followed
		}
		_, p, ok := strings.Cut(h.Name, "/")
		if !ok || !safePath(p) {
			return nil, fmt.Errorf("archive: bad path %q", h.Name)
		}
		if !keep(p) {
			continue
		}
		if h.Size > maxFile {
			return nil, fmt.Errorf("archive: %s is larger than %d bytes", p, maxFile)
		}
		total += h.Size
		if total > maxTotal || len(out) >= maxFiles {
			return nil, errors.New("archive: the selected files exceed the limits of the tool")
		}
		b, err := io.ReadAll(io.LimitReader(tr, maxFile+1))
		if err != nil {
			return nil, err
		}
		f := local(root, p)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(f, b, 0o644); err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		out = append(out, entry{p, int64(len(b)), hex.EncodeToString(sum[:])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func update(root string) error {
	entries, err := download(root, selected)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return errors.New("the archive has no selected files")
	}
	return writeManifest(root, entries)
}

func writeManifest(root string, entries []entry) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# W3C QT3 test suite (XPath and XQuery), test material; fetched %s by tools/qt3fetch\n", time.Now().UTC().Format("2006-01-02"))
	fmt.Fprintf(&b, "# repository https://github.com/%s commit %s\n", repo, commit)
	b.WriteString("# path\tsize\tsha256\n")
	var total int64
	for _, e := range entries {
		fmt.Fprintf(&b, "%s\t%d\t%s\n", e.Path, e.Size, e.SHA256)
		total += e.Size
	}
	fmt.Printf("manifest: %d files, %d bytes\n", len(entries), total)
	return os.WriteFile(filepath.Join(root, "manifest.tsv"), []byte(b.String()), 0o644)
}

func readManifest(root string) ([]entry, error) {
	f, err := os.Open(filepath.Join(root, "manifest.tsv"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "# repository ") && !strings.HasSuffix(line, " commit "+commit) {
				return nil, errors.New("manifest.tsv is pinned to another commit than this tool: " + line)
			}
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("manifest.tsv: bad line %q", line)
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("manifest.tsv: bad size in %q", line)
		}
		if !safePath(f[0]) {
			return nil, fmt.Errorf("manifest.tsv: bad path %q", f[0])
		}
		out = append(out, entry{f[0], n, f[2]})
	}
	return out, sc.Err()
}

// check reports whether the local copy of e matches its sum.
func check(root string, e entry) bool {
	b, err := os.ReadFile(local(root, e.Path))
	if err != nil {
		return false
	}
	sum := sha256.Sum256(b)
	return int64(len(b)) == e.Size && hex.EncodeToString(sum[:]) == e.SHA256
}

func fetch(root string) error {
	entries, err := readManifest(root)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	missing := 0
	for _, e := range entries {
		want[e.Path] = true
		if !check(root, e) {
			missing++
		}
	}
	fmt.Printf("%d of %d files missing or different\n", missing, len(entries))
	if missing > 0 {
		if _, err := download(root, func(p string) bool { return want[p] }); err != nil {
			return err
		}
	}
	return verify(root)
}

func verify(root string) error {
	entries, err := readManifest(root)
	if err != nil {
		return err
	}
	bad := 0
	for _, e := range entries {
		if !check(root, e) {
			fmt.Println("mismatch or missing:", e.Path)
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d of %d files do not match manifest.tsv", bad, len(entries))
	}
	fmt.Printf("%d files match manifest.tsv (%s at %s)\n", len(entries), repo, commit[:7])
	return nil
}

// dependency is a <dependency type value satisfied> element of a test set or a test case.
type dependency struct {
	Type      string `xml:"type,attr"`
	Value     string `xml:"value,attr"`
	Satisfied string `xml:"satisfied,attr"`
}

type testSet struct {
	Dependencies []dependency `xml:"dependency"`
	Cases        []struct {
		Name         string       `xml:"name,attr"`
		Dependencies []dependency `xml:"dependency"`
	} `xml:"test-case"`
}

// unmarshal is xml.Unmarshal for the encodings the files of the suite declare besides UTF-8.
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

// xpath31 reports whether a test with these spec dependencies applies to an XPath 3.1 processor. A test
// without a spec dependency applies to every language and version.
func xpath31(specs []string) bool {
	if len(specs) == 0 {
		return true
	}
	for _, v := range specs {
		for _, f := range strings.Fields(v) {
			switch f {
			case "XP20+", "XP30+", "XP31+", "XP31":
				return true
			}
		}
	}
	return false
}

// outOfScope lists the features of the suite that goxpath3go does not have (ADR 0001). A test case that
// requires one of them is not counted as a target.
var outOfScope = map[string]bool{
	"schemaImport":          true,
	"schemaValidation":      true,
	"schema-location-hint":  true,
	"staticTyping":          true,
	"fn-transform-XSLT":     true,
	"fn-transform-XSLT30":   true,
	"fn-load-xquery-module": true,
	"advanced-uca-fallback": true,
	"remote_http":           true,
	"infoset-dtd":           true,
}

// tally is the result of count.
type tally struct {
	Sets, Cases, XPath31, Target int
	Features                     map[string]int // required features among the XPath 3.1 cases
	Other                        map[string]int // other dependency types among the XPath 3.1 cases
	Dirs                         map[string][2]int
}

// countSets counts the test cases of the test sets; read returns the text of a test set file.
func countSets(files []string, read func(string) ([]byte, error)) (tally, error) {
	t := tally{Features: map[string]int{}, Other: map[string]int{}, Dirs: map[string][2]int{}}
	for _, f := range files {
		data, err := read(f)
		if err != nil {
			return t, err
		}
		var ts testSet
		if err := unmarshal(data, &ts); err != nil {
			return t, fmt.Errorf("%s: %w", f, err)
		}
		t.Sets++
		for _, c := range ts.Cases {
			t.Cases++
			// A spec dependency of the test case replaces the one of the test set; other dependencies add up.
			var specs, setSpecs []string
			features := map[string]bool{}
			other := map[string]bool{}
			for i, d := range append(append([]dependency{}, ts.Dependencies...), c.Dependencies...) {
				fromSet := i < len(ts.Dependencies)
				switch {
				case d.Type == "spec" && fromSet:
					setSpecs = append(setSpecs, d.Value)
				case d.Type == "spec":
					specs = append(specs, d.Value)
				case d.Type == "feature":
					if d.Satisfied != "false" {
						for _, v := range strings.Fields(d.Value) {
							features[v] = true
						}
					}
				default:
					other[d.Type] = true
				}
			}
			if specs == nil {
				specs = setSpecs
			}
			if !xpath31(specs) {
				continue
			}
			t.XPath31++
			target := true
			for v := range features {
				t.Features[v]++
				if outOfScope[v] {
					target = false
				}
			}
			for k := range other {
				t.Other[k]++
			}
			dir, _, _ := strings.Cut(f, "/")
			n := t.Dirs[dir]
			n[0]++
			if target {
				t.Target++
				n[1]++
			}
			t.Dirs[dir] = n
		}
	}
	return t, nil
}

func count(root string, w io.Writer) error {
	catalog, err := os.ReadFile(local(root, "catalog.xml"))
	if err != nil {
		return err
	}
	var c struct {
		Sets []struct {
			File string `xml:"file,attr"`
		} `xml:"test-set"`
	}
	if err := unmarshal(catalog, &c); err != nil {
		return err
	}
	var files []string
	for _, s := range c.Sets {
		if !safePath(s.File) {
			return fmt.Errorf("catalog.xml: bad path %q", s.File)
		}
		files = append(files, s.File)
	}
	t, err := countSets(files, func(f string) ([]byte, error) { return os.ReadFile(local(root, f)) })
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "# QT3 test cases, %s at %s; counted by tools/qt3fetch count\n", repo, commit)
	fmt.Fprintf(w, "test sets\t%d\n", t.Sets)
	fmt.Fprintf(w, "test cases\t%d\n", t.Cases)
	fmt.Fprintf(w, "apply to XPath 3.1\t%d\n", t.XPath31)
	fmt.Fprintf(w, "of these, require no feature out of scope\t%d\n", t.Target)
	fmt.Fprintln(w, "# directory\tapply to XPath 3.1\trequire no feature out of scope")
	for _, k := range sortedKeys(t.Dirs) {
		fmt.Fprintf(w, "%s\t%d\t%d\n", k, t.Dirs[k][0], t.Dirs[k][1])
	}
	fmt.Fprintln(w, "# required feature\tXPath 3.1 cases\tin scope")
	for _, k := range sortedKeys(t.Features) {
		scope := "yes"
		if outOfScope[k] {
			scope = "no"
		}
		fmt.Fprintf(w, "%s\t%d\t%s\n", k, t.Features[k], scope)
	}
	fmt.Fprintln(w, "# other dependency type\tXPath 3.1 cases")
	for _, k := range sortedKeys(t.Other) {
		fmt.Fprintf(w, "%s\t%d\n", k, t.Other[k])
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
