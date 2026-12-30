package xpath3_test

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/polestorm/goxpath3go/xpath3"
)

const order = `<order xmlns:p="urn:price">
  <item sku="A1" p:net="12.50" qty="2">Tea</item>
  <item sku="B7" p:net="3.20" qty="10">Sugar</item>
  <item sku="C3" p:net="40.00" qty="1">Teapot</item>
</order>`

func Example() {
	doc, err := xpath3.Parse(strings.NewReader(order), xpath3.ParseOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	expr, err := xpath3.Compile(
		`sum(for $i in //item return xs:decimal($i/@p:net) * xs:integer($i/@qty))`,
		xpath3.CompileOptions{Namespaces: xpath3.Namespaces{"p": "urn:price"}})
	if err != nil {
		fmt.Println(err)
		return
	}
	total, err := expr.Evaluate(context.Background(), doc.Root(), xpath3.EvalOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(total[0].(xpath3.Atomic).Type(), total[0])
	// Output: xs:decimal 97
}

// A variable is declared when the expression is compiled and gets its value when it is evaluated.
func ExampleExpr_Evaluate_variables() {
	doc, _ := xpath3.Parse(strings.NewReader(order), xpath3.ParseOptions{})
	min := xpath3.Name{Local: "min"}
	expr, err := xpath3.Compile(`//item[xs:decimal(@*:net) ge $min] ! string(@sku)`,
		xpath3.CompileOptions{Variables: []xpath3.Name{min}})
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, limit := range []int64{10, 40} {
		v, err := expr.Evaluate(context.Background(), doc.Root(), xpath3.EvalOptions{
			Variables: map[xpath3.Name]xpath3.Sequence{min: {xpath3.Integer(limit)}},
		})
		fmt.Println(v, err)
	}
	// Output:
	// [A1 C3] <nil>
	// [C3] <nil>
}

// An error carries the code that the W3C recommendations give it.
func ExampleError() {
	_, err := xpath3.Compile(`//item[`, xpath3.CompileOptions{})
	if e, ok := err.(*xpath3.Error); ok {
		fmt.Println(e.Code, e.Offset)
	}
	expr, _ := xpath3.Compile(`1 div 0`, xpath3.CompileOptions{})
	_, err = expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{})
	fmt.Println(err.(*xpath3.Error).Code)
	// Output:
	// XPST0003 7
	// FOAR0001
}

// Maps, arrays and functions are items like any other.
func ExampleCompile_mapsAndFunctions() {
	expr, err := xpath3.Compile(`
		let $stock := map { "tea": 12, "sugar": 0, "teapot": 3 },
		    $inStock := function($k) { $stock($k) gt 0 }
		return (map:keys($stock)[$inStock(.)] => sort() => string-join(", "),
		        [1, 2, 3] ! array:reverse(.)?*)`, xpath3.CompileOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	v, err := expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{})
	fmt.Println(v, err)
	// Output: [tea, teapot 3 2 1] <nil>
}

// An assertion of XML Schema 1.1 (xs:assert): XPath 2.0, evaluated on a tree whose root is the element
// being validated, with the types that validation gave to its attributes and with the variable $value.
func ExampleBuilder_SetAttributeType() {
	b := xpath3.NewBuilder(xpath3.BuildOptions{ElementRoot: true})
	// the last argument takes every namespace in scope on the element, not only its own declarations;
	// the element itself stays untyped, its attributes and descendants get their types
	b.StartElement("", "range", "", nil)
	b.Attribute("", "min", "", "3")
	b.Attribute("", "max", "", "12")
	// the validator knows that both attributes are xs:integer
	b.SetAttributeType("", "min", xpath3.NodeType{Type: xpath3.TypeInteger, Kind: xpath3.ValueTyped,
		Value: []xpath3.Atomic{xpath3.Integer(3)}})
	b.SetAttributeType("", "max", xpath3.NodeType{Type: xpath3.TypeInteger, Kind: xpath3.ValueTyped,
		Value: []xpath3.Atomic{xpath3.Integer(12)}})
	b.EndElement()
	doc, err := b.Document()
	if err != nil {
		fmt.Println(err)
		return
	}

	value := xpath3.Name{Local: "value"}
	assertion, err := xpath3.Compile(`@min le @max and empty($value)`, xpath3.CompileOptions{
		Language:  xpath3.LanguageXPath20,
		Variables: []xpath3.Name{value},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	// limits for an expression that comes from an untrusted schema
	result, err := assertion.Evaluate(context.Background(), doc.Root(), xpath3.EvalOptions{
		Variables:       map[xpath3.Name]xpath3.Sequence{value: nil},
		MaxSteps:        1_000_000,
		MaxSequence:     10_000,
		MaxStringLength: 1 << 20,
	})
	fmt.Println(result, err)
	// As strings, "3" le "12" would be false.

	// Output:
	// [true] <nil>
}

// The test of a type alternative of XML Schema 1.1 (xs:alternative) must be in a small subset of XPath 2.0.
func ExampleCompile_typeAlternative() {
	opts := xpath3.CompileOptions{Language: xpath3.LanguageXSDTypeAlternative}
	_, err := xpath3.Compile(`@kind = 'circle' and not(@side)`, opts)
	fmt.Println(err)
	_, err = xpath3.Compile(`count(@*) = 2`, opts)
	var xe *xpath3.Error
	if errors.As(err, &xe) {
		fmt.Println(xe.Code)
	}

	// Output:
	// <nil>
	// xpath3-subset
}

// A function of the caller is declared with its types when the expression is compiled; the state of one
// evaluation reaches it through EvalOptions.State, so one compiled expression can serve many goroutines.
func ExampleHostFunction() {
	str, _ := xpath3.ParseSequenceType("xs:string", xpath3.CompileOptions{})
	rate := xpath3.HostFunction{
		Name:   xpath3.Name{Space: "urn:shop", Local: "rate"},
		Params: []*xpath3.SequenceType{str},
		Call: func(call *xpath3.Call, args []xpath3.Sequence) (xpath3.Sequence, error) {
			rates := call.State().(map[string]float64)
			return xpath3.Sequence{xpath3.Double(rates[args[0][0].(xpath3.Atomic).String()])}, nil
		},
	}
	expr, err := xpath3.Compile(`100 * s:rate('EUR')`, xpath3.CompileOptions{
		Namespaces: xpath3.Namespaces{"s": "urn:shop"},
		Functions:  []xpath3.HostFunction{rate},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	v, err := expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{State: map[string]float64{"EUR": 4.25}})
	fmt.Println(v, err)
	// Output: [425] <nil>
}

// Evaluations that share a Budget count their work together, so that splitting the work among many
// expressions does not escape the limit.
func ExampleBudget() {
	expr, _ := xpath3.Compile(`count(1 to 1000)`, xpath3.CompileOptions{})
	budget := xpath3.NewBudget(xpath3.EvalOptions{MaxSteps: 2500})
	for range 3 {
		_, err := expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{Budget: budget})
		fmt.Println(xpath3.IsLimit(err))
	}
	// Output:
	// false
	// false
	// true
}

// A host language charges its own work to a budget, and gives one evaluation inside it a smaller limit of its own.
func ExampleBudget_Charge() {
	expr, _ := xpath3.Compile(`count(1 to 1000)`, xpath3.CompileOptions{})
	budget := xpath3.NewBudget(xpath3.EvalOptions{MaxSteps: 1_000_000})
	_ = budget.Charge(500, 0) // e.g. the work of an XSLT template rule
	_, err := expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{Budget: budget, MaxSteps: 100})
	fmt.Println(xpath3.IsLimit(err), budget.Steps() > 500)
	_, err = expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{Budget: budget})
	fmt.Println(err)
	// Output:
	// true true
	// <nil>
}

// The default collation applies to comparisons and to the functions called without a collation argument.
func ExampleCompileOptions_defaultCollation() {
	expr, err := xpath3.Compile(`"Tea" = "TEA", distinct-values(("tea", "Tea", "TEA"))`, xpath3.CompileOptions{
		DefaultCollation: "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive"})
	if err != nil {
		fmt.Println(err)
		return
	}
	result, _ := expr.Evaluate(context.Background(), nil, xpath3.EvalOptions{})
	fmt.Println(result)
	// Output: [true tea]
}

// A node without a parent, such as an attribute made by an XSLT instruction, is the root of a tree of its own.
func ExampleNewNode() {
	attr, err := xpath3.NewNode(xpath3.KindAttribute, xpath3.Name{Space: "urn:price", Local: "p:net"}, "12.50",
		xpath3.BuildOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	expr, _ := xpath3.Compile(`name(), xs:decimal(.) * 2, exists(..), root() is .`, xpath3.CompileOptions{})
	result, _ := expr.Evaluate(context.Background(), attr, xpath3.EvalOptions{})
	fmt.Println(result)
	// Output: [p:net 25 false true]
}
