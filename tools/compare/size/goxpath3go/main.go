// Command goxpath3go is the program whose size tools/compare measures: it reads an XML file, evaluates one
// XPath expression and prints the result as a string. The baseline program only reads the file.
//
//	goxpath3go file.xml expression
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/polestorm/goxpath3go/xpath3"
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: goxpath3go file.xml expression")
		os.Exit(2)
	}
	src, err := os.ReadFile(os.Args[1])
	check(err)
	d, err := xpath3.Parse(bytes.NewReader(src), xpath3.ParseOptions{})
	check(err)
	e, err := xpath3.Compile(os.Args[2], xpath3.CompileOptions{})
	check(err)
	v, err := e.Evaluate(context.Background(), d.Root(), xpath3.EvalOptions{})
	check(err)
	for _, it := range v {
		switch x := it.(type) {
		case *xpath3.Node:
			fmt.Println(x.StringValue())
		case xpath3.Atomic:
			fmt.Println(x.String())
		}
	}
}
