package xpath3_test

import (
	"context"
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
