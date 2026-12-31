package xpath3

import (
	"context"
	"strings"
	"testing"
)

// chainKinds: expressions whose tree grows one level with every operator, step, postfix or clause, built from a
// head, a link repeated n times and a tail.
var chainKinds = []struct{ name, head, link, tail string }{
	{"union", "a", "|a", ""},
	{"union-word", "a", " union a", ""},
	{"intersect", ".", " intersect .", ""},
	{"except", ".", " except ()", ""},
	{"path", "/a", "/a", ""},
	{"path-descendant", "/a", "//a", ""},
	{"simple-map", "1", "!1", ""},
	{"concat", `"a"`, `||"a"`, ""},
	{"additive", "position()", "+position()", ""},
	{"multiplicative", "position()", "*position()", ""},
	{"or", "empty(.)", " or empty(.)", ""},
	{"and", "exists(.)", " and exists(.)", ""},
	{"arrow", "1", "=>abs()", ""},
	{"filter", "(1)", "[1]", ""},
	{"dynamic-call", "function() { true#0 }", "()", ""},
	{"lookup", "[1]", "?1", ""},
	{"let", "let $a := 1", ", $a := $a", " return $a"},
	{"for", "for $a in 1", ", $a in $a", " return $a"},
	{"some", "some $a in 1", ", $a in $a", " satisfies $a"},
}

func chainOf(head, link, tail string, n int) string {
	return head + strings.Repeat(link, n) + tail
}

// TestLongChains: a chain of operators nests the tree as deep as it is long, which the limit of nesting in the
// source does not see; the parser limits it, so that neither compiling nor evaluating can overflow the stack,
// which ends the process (reported by goxslt3go, 2026-12-31).
// REQ: SAFE-014
func TestLongChains(t *testing.T) {
	d, err := Parse(strings.NewReader("<a><a/></a>"), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	opts := EvalOptions{MaxSteps: 1 << 40, MaxSequence: 1 << 30}
	for _, k := range chainKinds {
		// the links of the head and the tail count too: n links in the source make at most n+1 nodes of the chain
		ok := chainOf(k.head, k.link, k.tail, MaxExprLinks-1)
		e, err := Compile(ok, CompileOptions{})
		if err != nil {
			t.Errorf("%s: %d links: %v", k.name, MaxExprLinks-1, err)
			continue
		}
		// any result or error is fine; what matters is that the process lives
		_, err = e.Evaluate(context.Background(), d.Root(), opts)
		mustBeError(t, k.name, err)

		_, err = Compile(chainOf(k.head, k.link, k.tail, MaxExprLinks+1), CompileOptions{})
		if code(err) != CodeLimitExprDepth {
			t.Errorf("%s: %d links: %v, want %s", k.name, MaxExprLinks+1, err, CodeLimitExprDepth)
		}
	}
	// parentheses do not multiply the limit: it counts the links of the whole expression
	group := "(" + chainOf("a", "|a", "", MaxExprLinks/2) + ")"
	_, err = Compile(group+"|"+group+"|"+group, CompileOptions{})
	if code(err) != CodeLimitExprDepth {
		t.Errorf("three groups of %d links: %v, want %s", MaxExprLinks/2, err, CodeLimitExprDepth)
	}
	// a long sequence or argument list is flat, not a chain
	if _, err := Compile("("+chainOf("1", ",1", "", 2*MaxExprLinks)+")", CompileOptions{}); err != nil {
		t.Errorf("a sequence of %d items: %v", 2*MaxExprLinks, err)
	}
}
