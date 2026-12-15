// Command helium is the program whose size tools/compare measures: it reads an XML file, evaluates one
// XPath expression and prints the result as a string. The baseline program only reads the file.
//
//	helium file.xml expression
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lestrrat-go/helium"
	"github.com/lestrrat-go/helium/xpath3"
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: helium file.xml expression")
		os.Exit(2)
	}
	src, err := os.ReadFile(os.Args[1])
	check(err)
	ctx := context.Background()
	d, err := helium.NewParser().Parse(ctx, src)
	check(err)
	e, err := xpath3.NewCompiler().Compile(os.Args[2])
	check(err)
	r, err := xpath3.NewEvaluator(xpath3.DefaultEvaluatorOptions).Evaluate(ctx, e, d)
	check(err)
	for _, it := range r.Sequence().Materialize() {
		switch x := it.(type) {
		case xpath3.NodeItem:
			fmt.Println(string(x.Node.Content()))
		case xpath3.AtomicValue:
			s, err := xpath3.AtomicToString(x)
			check(err)
			fmt.Println(s)
		}
	}
}
