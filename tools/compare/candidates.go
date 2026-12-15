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

// Kandydatów uruchamiamy wyłącznie przez publiczne API opisane w ich README i w go doc (czarna skrzynka,
// docs/provenance.md): ich źródeł ani testów nie czytamy. Każdy dostaje ten sam dokument, ten sam element
// kontekstu (węzeł dokumentu albo brak) i te same przestrzenie nazw; ustawienia poza tym są domyślne.

// kind to rodzaj elementu wyniku w postaci wspólnej dla kandydatów.
type kind int

const (
	kAtomic  kind = iota // wartość atomowa inna niż xs:boolean
	kBoolean             // xs:boolean
	kNode                // węzeł
	kOther               // mapa, tablica, funkcja
)

// item to element wyniku: rodzaj i wartość tekstowa (taka, jaką dałoby fn:string dla węzła albo wartości
// atomowej; pusta dla map, tablic i funkcji).
type item struct {
	kind kind
	s    string
}

// candidate to jedna biblioteka. Dokument, skompilowane wyrażenie i surowy wynik są dla narzędzia
// nieprzezroczyste (any).
type candidate struct {
	name   string // nazwa w tabelach
	module string // ścieżka modułu, z której bierzemy wersję
	dir    string // katalog programu w size/
	// separate: czy compile jest osobnym krokiem
	separate bool
	// absent: czy kandydatowi da się nie podać elementu kontekstu; gdy nie, dostaje węzeł dokumentu zawsze
	absent bool
	// parse czyta dokument.
	parse func(src []byte) (any, error)
	// compile kompiluje wyrażenie z przestrzeniami nazw; kandydat bez osobnej kompilacji zwraca tekst.
	compile func(expr string, ns map[string]string) (any, error)
	// run wartościuje skompilowane wyrażenie; elementem kontekstu jest węzeł dokumentu doc, gdy hasContext.
	// Wynik jest surowy (typ kandydata): pomiar czasu nie obejmuje przepisania go na postać wspólną.
	run func(ctx context.Context, compiled, doc any, hasContext bool) (any, error)
	// items przepisuje surowy wynik na postać wspólną.
	items func(raw any) ([]item, error)
}

// eval wartościuje wyrażenie i podaje wynik w postaci wspólnej.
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

// ---- speedata/goxpath z speedata/goxml

// Biblioteka nie ma osobnej kompilacji w publicznym API dla tekstu wyrażenia: Parser.Evaluate czyta tekst,
// a przeczytane wyrażenia pamięta (według go doc), więc powtórne wartościowanie nie czyta go od nowa.
// Kontekst wartościowania jest stanem obiektu Context i zostaje po wyrażeniu, dlatego każde wartościowanie
// dostaje nowy Context ustawiony na węzeł dokumentu (pozycja 1 z 1). Braku elementu kontekstu ustawić się
// nie da: ścieżki od „/” działają także po SetContextSequence(nil), więc kandydat dostaje dokument zawsze.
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
					// węzeł tekstowy biblioteka podaje jako string: jest tu nieodróżnialny od xs:string
					out[i] = item{kAtomic, goxpath.ItemStringvalue(it)}
				}
			}
			return out, nil
		},
	}
}

// ---- knroy/go-xml (pakiety xpath i xdm)

// knroyNS to NamespaceResolver: przestrzenie nazw przypadku oraz prefiksy, które pozostali kandydaci wiążą
// sami (xml, xs, xsi, fn, math, map, array); bez nich „xs:integer” jest u tego kandydata błędem XPST0081.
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
			// DOCTYPE jest domyślnie odrzucany; dokumenty zestawu QT3 go mają, więc go dopuszczamy
			return xdm.Parse(bytes.NewReader(src), xdm.ParseOptions{AllowDOCTYPE: true})
		},
		compile: func(expr string, ns map[string]string) (any, error) {
			// wersja domyślna to XPath 2.0; porównujemy XPath 3.1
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
			// bez zegara current-dateTime() i pokrewne są u tego kandydata błędem FODC0001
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

// ---- lestrrat-go/helium (pakiet xpath3)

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
			// ustawienia, z którymi drzewo odpowiada modelowi danych XPath: sekcje CDATA scalone z tekstem,
			// odwołania do encji rozwinięte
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
