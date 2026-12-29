package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Size: for every candidate the same small program (size/<directory>: reads an XML file, evaluates one expression,
// prints the result), built as for a release. The size of a baseline program that only reads the file is subtracted.

type sizeResult struct {
	cand   string
	bytes  int64
	added  int64    // bytes minus the baseline program
	deps   []string // modules outside the standard library other than the candidate's module
	output string   // output of the program (a check that it works)
}

const (
	sizeExpr  = "string(/catalog/item[2]/name)"
	sizeItems = 100
	toolPath  = "github.com/polestorm/goxpath3go/tools/compare"
)

// moduleDir is the directory of this module (tools/compare); go build and go list run in it.
func moduleDir() (string, error) {
	b, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", err
	}
	gomod := strings.TrimSpace(string(b))
	if filepath.Base(filepath.Dir(gomod)) != "compare" {
		return "", fmt.Errorf("run from tools/compare (go.mod here is %q)", gomod)
	}
	return filepath.Dir(gomod), nil
}

// build builds the program as for a release (without cgo, -trimpath, without symbol tables and DWARF), runs it
// and returns the size and what the program printed.
func build(dir, tmp, pkg, doc string) (int64, string, error) {
	bin := filepath.Join(tmp, "prog-"+pkg)
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", bin, "./size/"+pkg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return 0, "", fmt.Errorf("build %s: %v\n%s", pkg, err, out)
	}
	fi, err := os.Stat(bin)
	if err != nil {
		return 0, "", err
	}
	out, err := exec.Command(bin, doc, sizeExpr).Output()
	if err != nil {
		return 0, "", fmt.Errorf("run %s: %v", pkg, err)
	}
	return fi.Size(), strings.TrimSpace(string(out)), nil
}

func deps(dir, pkg, own string) ([]string, error) {
	cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "./size/"+pkg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %v", pkg, err)
	}
	seen := map[string]bool{}
	for _, m := range strings.Fields(string(out)) {
		if m == toolPath || m == own {
			continue
		}
		seen[m] = true
	}
	var ms []string
	for m := range seen {
		ms = append(ms, m)
	}
	sort.Strings(ms)
	return ms, nil
}

func measureSizes(dir string) ([]sizeResult, error) {
	tmp, err := os.MkdirTemp("", "goxpath3go-compare-size-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	doc := filepath.Join(tmp, "catalog.xml")
	if err := os.WriteFile(doc, benchDocument(sizeItems), 0o644); err != nil {
		return nil, err
	}
	base, _, err := build(dir, tmp, "baseline", doc)
	if err != nil {
		return nil, err
	}
	rs := []sizeResult{{cand: "baseline", bytes: base}}
	for _, c := range candidates {
		n, out, err := build(dir, tmp, c.dir, doc)
		if err != nil {
			return nil, err
		}
		ds, err := deps(dir, c.dir, c.module)
		if err != nil {
			return nil, err
		}
		rs = append(rs, sizeResult{cand: c.name, bytes: n, added: n - base, deps: ds, output: out})
	}
	return rs, nil
}

func writeSizes(path string, e env, rs []sizeResult) error {
	var w strings.Builder
	e.header(&w)
	w.WriteString("# size: go build -trimpath -ldflags=\"-s -w\" with CGO_ENABLED=0 of tools/compare/size/<program>;\n")
	w.WriteString("# added = size minus size/baseline (reads the same file, no XML and no XPath);\n")
	w.WriteString("# modules: modules outside the standard library other than the candidate's own module;\n")
	fmt.Fprintf(&w, "# output: what the program prints for %s on the generated catalog with %d items\n", sizeExpr, sizeItems)
	w.WriteString("candidate\tbytes\tadded_bytes\tmodules\tmodule_list\toutput\n")
	for _, r := range rs {
		fmt.Fprintf(&w, "%s\t%d\t%d\t%d\t%s\t%s\n", r.cand, r.bytes, r.added, len(r.deps), strings.Join(r.deps, " "), r.output)
	}
	return os.WriteFile(path, []byte(w.String()), 0o644)
}
