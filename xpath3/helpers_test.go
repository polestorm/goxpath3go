package xpath3

import (
	"context"
	"strings"
	"testing"
)

// Test helpers of the model tests moved from goxpathgo (docs/provenance.md).

const testDoc = `<doc xmlns:p="urn:p" xml:lang="en-GB">
<chapter n="1"><title>A</title><para>a1</para><para type="warning">a2</para></chapter>
<chapter n="2"><title>B</title><para>b1</para><!--c--><?pi data?></chapter>
<chapter n="3"><p:x p:a="7">px</p:x><para>c1</para><para>c2</para><para>c3</para></chapter>
</doc>`

func doc(t testing.TB, s string) *Document {
	t.Helper()
	d, err := Parse(strings.NewReader(s), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func evalAt(t testing.TB, n *Node, src string) Sequence {
	t.Helper()
	e, err := Compile(src, CompileOptions{Namespaces: Namespaces{"p": "urn:p"}})
	if err != nil {
		t.Fatalf("compile %q: %v", src, err)
	}
	v, err := e.Evaluate(context.Background(), n, EvalOptions{})
	if err != nil {
		t.Fatalf("eval %q: %v", src, err)
	}
	return v
}

// showAt writes the result as the goxpathgo tests do: nodes as string values in {a|b}, atomic values as a string.
func showAt(t testing.TB, n *Node, src string) string {
	t.Helper()
	v := evalAt(t, n, src)
	if len(v) > 0 {
		if _, ok := v[0].(*Node); ok {
			parts := make([]string, len(v))
			for i, it := range v {
				parts[i] = it.(*Node).StringValue()
			}
			return "{" + strings.Join(parts, "|") + "}"
		}
	}
	if len(v) == 0 {
		return "{}"
	}
	parts := make([]string, len(v))
	for i, it := range v {
		parts[i] = it.(Atomic).String()
	}
	return strings.Join(parts, " ")
}
