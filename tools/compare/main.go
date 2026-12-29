// Command compare runs goxpath3go and other XPath 3.1 libraries written in pure Go on the same input and
// writes the raw results to docs/results.
//
//	go -C tools/compare run . [-root ../../testdata/qt3] [-out ../../docs/results] [-runs N] [-date YYYY-MM-DD]
//	    [-timeout 10s] agreement|speed|size|summary|all
//
// agreement runs the selected cases of the W3C QT3 test suite (fetched by tools/qt3fetch), speed times
// reading a generated document, compiling and evaluating a list of expressions, size builds one small
// program for each library, summary writes compare.md from the three result files, and all does the four in
// turn, each in a process of its own.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// env describes the run: it goes into the header of every result file.
type env struct {
	date, commit, goVersion, platform, cpu string
	versions                               []string
	runs                                   int
}

func command(dir, name string, args ...string) string {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// modules: the modules whose versions the header gives (the candidates and what they read the document with).
var modules = []string{"github.com/polestorm/goxpath3go", "github.com/polestorm/goxmlgo",
	"github.com/polestorm/goregexgo", "github.com/speedata/goxpath", "github.com/speedata/goxml",
	"github.com/knroy/go-xml", "github.com/lestrrat-go/helium"}

func newEnv(repo, date string, runs int) env {
	e := env{date: date, goVersion: runtime.Version(), platform: runtime.GOOS + "/" + runtime.GOARCH, runs: runs}
	e.commit = command(repo, "git", "rev-parse", "--short", "HEAD")
	if e.commit == "" {
		e.commit = "unknown"
	}
	// files the tool writes itself do not make the tree modified
	for _, line := range strings.Split(command(repo, "git", "status", "--porcelain"), "\n") {
		if f := strings.Fields(line); len(f) >= 2 && !strings.HasPrefix(f[len(f)-1], "docs/results/compare") {
			e.commit += "+dirty"
			break
		}
	}
	switch runtime.GOOS {
	case "darwin":
		e.cpu = command("", "sysctl", "-n", "machdep.cpu.brand_string")
	case "linux":
		for _, line := range strings.Split(command("", "cat", "/proc/cpuinfo"), "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
				e.cpu = strings.TrimSpace(v)
				break
			}
		}
	}
	if e.cpu == "" {
		e.cpu = "unknown"
	}
	e.cpu += ", " + strconv.Itoa(runtime.NumCPU()) + " logical CPUs"
	if bi, ok := debug.ReadBuildInfo(); ok {
		mods := map[string]string{}
		for _, m := range bi.Deps {
			v := m.Version
			if m.Replace != nil {
				v = "working tree at " + e.commit
			}
			mods[m.Path] = v
		}
		for _, m := range modules {
			if v, ok := mods[m]; ok {
				e.versions = append(e.versions, m+" "+v)
			}
		}
	}
	return e
}

func (e env) header(w *strings.Builder) {
	fmt.Fprintf(w, "# goxpath3go tools/compare; date %s; commit %s; %s %s; %s\n", e.date, e.commit, e.goVersion,
		e.platform, e.cpu)
	for _, v := range e.versions {
		fmt.Fprintf(w, "# module %s\n", v)
	}
}

func run() error {
	root := flag.String("root", "../../testdata/qt3", "directory of the QT3 test suite (with suite/ and manifest.tsv)")
	out := flag.String("out", "../../docs/results", "directory of the result files")
	runs := flag.Int("runs", 20, "timed runs of every measurement of speed; the median is reported")
	date := flag.String("date", time.Now().UTC().Format("2006-01-02"), "date written to the result files")
	limit := flag.Duration("timeout", 10*time.Second, "limit of one evaluation in agreement")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: compare [flags] agreement|speed|size|summary|all")
		flag.PrintDefaults()
	}
	flag.Parse()
	mode := flag.Arg(0)
	if mode == "worker" {
		// worker process of the agreement mode: worker <candidate> <test case file> <from index>
		cand := candidateByName(flag.Arg(1))
		from, err := strconv.Atoi(flag.Arg(3))
		if cand == nil || err != nil {
			return fmt.Errorf("bad worker arguments %q", flag.Args())
		}
		return worker(cand, flag.Arg(2), from, *limit)
	}
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	// the repository is the directory two levels above the tool module
	dir, err := moduleDir()
	if err != nil {
		return err
	}
	e := newEnv(filepath.Join(dir, "..", ".."), *date, *runs)
	switch mode {
	case "agreement":
		a, err := measureAgreement(*root, *limit)
		if err != nil {
			return err
		}
		return writeAgreement(*out, e, a)
	case "speed":
		s, err := measureSpeed(*runs)
		if err != nil {
			return err
		}
		return writeSpeed(filepath.Join(*out, "compare-speed.tsv"), e, s)
	case "size":
		s, err := measureSizes(dir)
		if err != nil {
			return err
		}
		return writeSizes(filepath.Join(*out, "compare-size.tsv"), e, s)
	case "summary":
		return writeSummary(*out)
	case "all":
		// each mode in a separate process: a goroutine left after a timeout in one does not disturb the measurement in another
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		for _, m := range []string{"agreement", "speed", "size", "summary"} {
			cmd := exec.Command(exe, "-root", *root, "-out", *out, "-runs", strconv.Itoa(*runs), "-date", *date,
				"-timeout", limit.String(), m)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("%s: %w", m, err)
			}
		}
		return nil
	}
	return fmt.Errorf("unknown mode %q", mode)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "compare:", err)
		os.Exit(1)
	}
}
