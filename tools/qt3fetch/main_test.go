package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestXPath31(t *testing.T) {
	for v, want := range map[string]bool{
		"XP31+ XQ31+": true, "XP20+": true, "XP30+ XQ30+": true, "XP31 XQ31": true, "XQ10+ XP20+": true,
		"XQ31+": false, "XP20 XQ10": false, "XP30 XQ30": false, "XP20 XP30": false,
	} {
		if got := xpath31([]string{v}); got != want {
			t.Errorf("xpath31(%q) = %v, want %v", v, got, want)
		}
	}
	if !xpath31(nil) {
		t.Error("a test without a spec dependency applies to XPath 3.1")
	}
}

func TestSelectedAndSafePath(t *testing.T) {
	for p, want := range map[string]bool{
		"catalog.xml": true, "fn/abs.xml": true, "app/XMark/XMark.xml": true,
		"drivers/saxon/Driver.java": false, "tools/build.xml": false, "viewer/x.html": false,
		"releases/QT3_1_0.zip": false, "xqueryx.zip": false,
	} {
		if got := selected(p); got != want {
			t.Errorf("selected(%q) = %v, want %v", p, got, want)
		}
	}
	for p, want := range map[string]bool{
		"fn/abs.xml": true, "../x": false, "/etc/passwd": false, "fn/../../x": false, "fn//x": false, "": false,
		"..": false, `fn\x`: false, "fn/..x": true,
	} {
		if got := safePath(p); got != want {
			t.Errorf("safePath(%q) = %v, want %v", p, got, want)
		}
	}
}

func archive(t *testing.T, files map[string]string, links ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	for _, name := range links {
		tw.WriteHeader(&tar.Header{Name: name, Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink})
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func TestExtract(t *testing.T) {
	root := t.TempDir()
	data := archive(t, map[string]string{
		"qt3tests-abc/catalog.xml":     "<catalog/>",
		"qt3tests-abc/fn/abs.xml":      "<test-set/>",
		"qt3tests-abc/tools/build.xml": "<project/>",
	}, "qt3tests-abc/fn/link.xml")
	entries, err := extract(bytes.NewReader(data), root, selected)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Path != "catalog.xml" || entries[1].Path != "fn/abs.xml" {
		t.Fatalf("entries = %+v", entries)
	}
	if !check(root, entries[1]) {
		t.Error("the stored file does not match its entry")
	}
	for _, p := range []string{"tools/build.xml", "fn/link.xml"} {
		if _, err := os.Lstat(filepath.Join(root, "suite", filepath.FromSlash(p))); err == nil {
			t.Errorf("%s was stored", p)
		}
	}
	bad := archive(t, map[string]string{"qt3tests-abc/../../evil": "x"})
	if _, err := extract(bytes.NewReader(bad), t.TempDir(), selected); err == nil {
		t.Error("a path outside the suite was accepted")
	}
}

func TestCountSets(t *testing.T) {
	sets := map[string]string{
		"fn/a.xml": `<test-set xmlns="http://www.w3.org/2010/09/qt-fots-catalog">
			<dependency type="spec" value="XQ10+"/>
			<test-case name="xq-only"/>
			<test-case name="xpath"><dependency type="spec" value="XP20+ XQ10+"/></test-case>
			<test-case name="hof"><dependency type="spec" value="XP31+ XQ31+"/><dependency type="feature" value="higherOrderFunctions"/></test-case>
		</test-set>`,
		"prod/b.xml": `<test-set xmlns="http://www.w3.org/2010/09/qt-fots-catalog">
			<test-case name="any"/>
			<test-case name="schema"><dependency type="feature" value="schemaImport"/></test-case>
			<test-case name="no-schema"><dependency type="feature" value="schemaImport" satisfied="false"/></test-case>
			<test-case name="lang"><dependency type="language" value="de"/></test-case>
		</test-set>`,
	}
	got, err := countSets([]string{"fn/a.xml", "prod/b.xml"}, func(f string) ([]byte, error) { return []byte(sets[f]), nil })
	if err != nil {
		t.Fatal(err)
	}
	if got.Sets != 2 || got.Cases != 7 || got.XPath31 != 6 || got.Target != 5 {
		t.Errorf("tally = %+v", got)
	}
	if got.Features["higherOrderFunctions"] != 1 || got.Features["schemaImport"] != 1 || got.Other["language"] != 1 {
		t.Errorf("tally = %+v", got)
	}
	if got.Dirs["fn"] != [2]int{2, 2} || got.Dirs["prod"] != [2]int{4, 3} {
		t.Errorf("dirs = %+v", got.Dirs)
	}
}
