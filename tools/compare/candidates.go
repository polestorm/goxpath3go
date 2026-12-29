package main

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/knroy/go-xml/xdm"
	kxpath "github.com/knroy/go-xml/xpath"
	"github.com/lestrrat-go/helium"
	hxpath "github.com/lestrrat-go/helium/xpath3"
	"github.com/speedata/goxml"
	"github.com/speedata/goxpath"

	ours "github.com/polestorm/goxpath3go/xpath3"
)

// The candidates are run only through the public API described in their README and in go doc (black box,
// docs/provenance.md): we do not read their sources or tests. Each gets the same document, the same context
// item (the document node or none) and the same namespaces; all other settings are the defaults.

// kind is the kind of a result item in the form common to the candidates.
type kind int

const (
	kAtomic  kind = iota // an atomic value other than xs:boolean
	kBoolean             // xs:boolean
	kNode                // node
	kOther               // map, array, function
)

// item is a result item: its kind and string value (what fn:string would give for a node or an atomic
// value; empty for maps, arrays and functions).
type item struct {
	kind kind
	s    string
}

// candidate is one library. The document, the compiled expression and the raw result are opaque to the
// tool (any).
type candidate struct {
	name   string // name in the tables
	module string // module path the version is taken from
	dir    string // program directory in size/
	// separate: whether compile is a separate step
	separate bool
	// absent: whether the candidate can be run without a context item; if not, it always gets the document node
	absent bool
	// parse reads a document.
	parse func(src []byte) (any, error)
	// compile compiles an expression with namespaces; a candidate without separate compilation returns the text.
	compile func(expr string, ns map[string]string) (any, error)
	// run evaluates the compiled expression; the context item is the document node of doc when hasContext.
	// The result is raw (the candidate's type): the timing does not include converting it to the common form.
	run func(ctx context.Context, compiled, doc any, hasContext bool) (any, error)
	// items converts the raw result to the common form.
	items func(raw any) ([]item, error)
}

// eval evaluates an expression and returns the result in the common form.
func (c *candidate) eval(ctx context.Context, compiled, doc any, hasContext bool) ([]item, error) {
	raw, err := c.run(ctx, compiled, doc, hasContext)
	if err != nil {
		return nil, err
	}
	return c.items(raw)
}

var candidates = []*candidate{oursCandidate(), speedataCandidate(), knroyCandidate(), heliumCandidate()}

func candidateByName(name string) *candidate {
	for _, c := range candidates {
		if c.name == name {
			return c
		}
	}
	return nil
}

// ---- goxpath3go

func oursCandidate() *candidate {
	return &candidate{
		name: "goxpath3go", module: "github.com/polestorm/goxpath3go", dir: "goxpath3go", separate: true, absent: true,
		parse: func(src []byte) (any, error) {
			return ours.Parse(bytes.NewReader(src), ours.ParseOptions{})
		},
		compile: func(expr string, ns map[string]string) (any, error) {
			return ours.Compile(expr, ours.CompileOptions{Namespaces: ours.Namespaces(ns)})
		},
		run: func(ctx context.Context, compiled, doc any, hasContext bool) (any, error) {
			var it ours.Item
			if hasContext {
				it = doc.(*ours.Document).Root()
			}
			return compiled.(*ours.Expr).Evaluate(ctx, it, ours.EvalOptions{})
		},
		items: func(raw any) ([]item, error) {
			seq := raw.(ours.Sequence)
			out := make([]item, len(seq))
			for i, it := range seq {
				switch x := it.(type) {
				case *ours.Node:
					out[i] = item{kNode, x.StringValue()}
				case ours.Atomic:
					out[i] = item{kAtomic, x.String()}
					if x.Type() == ours.TypeBoolean {
						out[i].kind = kBoolean
					}
				default:
					out[i] = item{kind: kOther}
				}
			}
			return out, nil
		},
	}
}

// ---- speedata/goxpath with speedata/goxml

// The library has no separate compilation of expression text in its public API: Parser.Evaluate reads the text
// and remembers the expressions it has read (according to go doc), so a repeated evaluation does not reread it.
// The evaluation context is state of the Context object and stays after an expression, so every evaluation
// gets a new Context set to the document node (position 1 of 1). An absent context item cannot be set:
// paths from "/" work even after SetContextSequence(nil), so the candidate always gets the document.
type speedataExpr struct {
	text string
	ns   map[string]string
}

func speedataCandidate() *candidate {
	return &candidate{
		name: "speedata/goxpath", module: "github.com/speedata/goxpath", dir: "speedata",
		parse: func(src []byte) (any, error) {
			return goxml.Parse(bytes.NewReader(src))
		},
		compile: func(expr string, ns map[string]string) (any, error) {
			return speedataExpr{expr, ns}, nil
		},
		run: func(_ context.Context, compiled, doc any, _ bool) (any, error) {
			e := compiled.(speedataExpr)
			d := doc.(*goxml.XMLDocument)
			p := &goxpath.Parser{Ctx: goxpath.NewContext(d)}
			maps.Copy(p.Ctx.Namespaces, e.ns)
			p.Ctx.SetContextSequence(goxpath.Sequence{d})
			p.Ctx.Pos = 1
			p.Ctx.SetSize(1)
			return p.Evaluate(e.text)
		},
		items: func(raw any) ([]item, error) {
			seq := raw.(goxpath.Sequence)
			out := make([]item, len(seq))
			for i, it := range seq {
				switch it.(type) {
				case bool:
					out[i] = item{kBoolean, goxpath.ItemStringvalue(it)}
				case *goxpath.XPathMap, *goxpath.XPathArray, *goxpath.XPathFunction:
					out[i] = item{kind: kOther}
				case goxml.XMLNode, *goxml.Attribute, goxml.Attribute:
					out[i] = item{kNode, goxpath.ItemStringvalue(it)}
				default:
					// the library returns a text node as a string: here it is indistinguishable from xs:string
					out[i] = item{kAtomic, goxpath.ItemStringvalue(it)}
				}
			}
			return out, nil
		},
	}
}

// ---- knroy/go-xml (packages xpath and xdm)

// knroyNS is a NamespaceResolver: the namespaces of the test case and the prefixes the other candidates bind
// themselves (xml, xs, xsi, fn, math, map, array); without them "xs:integer" is error XPST0081 for this candidate.
type knroyNS map[string]string

var standardNS = map[string]string{
	"xml":   "http://www.w3.org/XML/1998/namespace",
	"xs":    "http://www.w3.org/2001/XMLSchema",
	"xsi":   "http://www.w3.org/2001/XMLSchema-instance",
	"fn":    "http://www.w3.org/2005/xpath-functions",
	"math":  "http://www.w3.org/2005/xpath-functions/math",
	"map":   "http://www.w3.org/2005/xpath-functions/map",
	"array": "http://www.w3.org/2005/xpath-functions/array",
}

func (n knroyNS) ResolvePrefix(prefix string) (string, bool) {
	if uri, ok := n[prefix]; ok {
		return uri, true
	}
	uri, ok := standardNS[prefix]
	return uri, ok
}
func (n knroyNS) DefaultElementNamespace() string  { return "" }
func (n knroyNS) DefaultFunctionNamespace() string { return standardNS["fn"] }

type knroyExpr struct {
	expr *kxpath.Compiled
	ns   knroyNS
}

func knroyCandidate() *candidate {
	return &candidate{
		name: "knroy/go-xml", module: "github.com/knroy/go-xml", dir: "knroy", separate: true, absent: true,
		parse: func(src []byte) (any, error) {
			// DOCTYPE is rejected by default; documents of the QT3 suite have it, so we allow it
			return xdm.Parse(bytes.NewReader(src), xdm.ParseOptions{AllowDOCTYPE: true})
		},
		compile: func(expr string, ns map[string]string) (any, error) {
			// the default version is XPath 2.0; we compare XPath 3.1
			e, err := kxpath.CompileVersion(expr, knroyNS(ns), kxpath.XPath31)
			if err != nil {
				return nil, err
			}
			return knroyExpr{e, knroyNS(ns)}, nil
		},
		run: func(ctx context.Context, compiled, doc any, hasContext bool) (any, error) {
			var it xdm.Item
			if hasContext {
				it = doc.(*xdm.Tree).Root
			}
			e := compiled.(knroyExpr)
			c := kxpath.NewContext(it, kxpath.Builtins())
			c.Version = kxpath.XPath31
			c.StaticNamespaces = e.ns
			// without a clock, current-dateTime() and related functions are error FODC0001 for this candidate
			c.Now, c.HasNow = time.Now(), true
			c.Ctx = ctx
			return e.expr.Eval(c)
		},
		items: func(raw any) ([]item, error) {
			seq := raw.(xdm.Sequence)
			out := make([]item, len(seq))
			for i, it := range seq {
				switch x := it.(type) {
				case *xdm.Node:
					out[i] = item{kNode, x.StringValue()}
				case *xdm.Atomic:
					out[i] = item{kAtomic, x.String()}
					if x.Type == xdm.TypeBoolean {
						out[i].kind = kBoolean
					}
				default:
					out[i] = item{kind: kOther}
				}
			}
			return out, nil
		},
	}
}

// ---- lestrrat-go/helium (package xpath3)

type heliumExpr struct {
	expr *hxpath.Expression
	ns   map[string]string
}

func heliumCandidate() *candidate {
	atomic := func(v hxpath.AtomicValue) (item, error) {
		s, err := hxpath.AtomicToString(v)
		if err != nil {
			return item{}, err
		}
		if v.TypeName == hxpath.TypeBoolean {
			return item{kBoolean, s}, nil
		}
		return item{kAtomic, s}, nil
	}
	return &candidate{
		name: "lestrrat-go/helium", module: "github.com/lestrrat-go/helium", dir: "helium", separate: true, absent: true,
		parse: func(src []byte) (any, error) {
			// settings with which the tree matches the XPath data model: CDATA sections merged with text,
			// entity references expanded
			return helium.NewParser().MergeCDATA(true).SubstituteEntities(true).Parse(context.Background(), src)
		},
		compile: func(expr string, ns map[string]string) (any, error) {
			e, err := hxpath.NewCompiler().Compile(expr)
			if err != nil {
				return nil, err
			}
			return heliumExpr{e, ns}, nil
		},
		run: func(ctx context.Context, compiled, doc any, hasContext bool) (any, error) {
			e := compiled.(heliumExpr)
			ev := hxpath.NewEvaluator(hxpath.DefaultEvaluatorOptions)
			if len(e.ns) > 0 {
				ev = ev.Namespaces(e.ns)
			}
			var n helium.Node
			if hasContext {
				n = doc.(*helium.Document)
			}
			r, err := ev.Evaluate(ctx, e.expr, n)
			if err != nil {
				return nil, err
			}
			seq := r.Sequence()
			if seq == nil {
				return []hxpath.Item(nil), nil
			}
			return seq.Materialize(), nil
		},
		items: func(raw any) ([]item, error) {
			seq := raw.([]hxpath.Item)
			out := make([]item, len(seq))
			for i, it := range seq {
				var err error
				switch x := it.(type) {
				case hxpath.NodeItem:
					out[i] = item{kNode, string(x.Node.Content())}
				case *hxpath.NodeItem:
					out[i] = item{kNode, string(x.Node.Content())}
				case hxpath.AtomicValue:
					out[i], err = atomic(x)
				case *hxpath.AtomicValue:
					out[i], err = atomic(*x)
				default:
					out[i] = item{kind: kOther}
				}
				if err != nil {
					return nil, fmt.Errorf("string value of item %d: %w", i+1, err)
				}
			}
			return out, nil
		},
	}
}
