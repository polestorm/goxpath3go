// Command knroy is the program whose size tools/compare measures: it reads an XML file, evaluates one
// XPath expression and prints the result as a string. The baseline program only reads the file.
//
//	knroy file.xml expression
package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/knroy/go-xml/xdm"
	"github.com/knroy/go-xml/xpath"
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: knroy file.xml expression")
		os.Exit(2)
	}
	src, err := os.ReadFile(os.Args[1])
	check(err)
	t, err := xdm.Parse(bytes.NewReader(src), xdm.ParseOptions{})
	check(err)
	e, err := xpath.CompileVersion(os.Args[2], nil, xpath.XPath31)
	check(err)
	c := xpath.NewContext(t.Root, xpath.Builtins())
	c.Version = xpath.XPath31
	v, err := e.Eval(c)
	check(err)
	for _, it := range v {
		switch x := it.(type) {
		case *xdm.Node:
			fmt.Println(x.StringValue())
		case *xdm.Atomic:
			fmt.Println(x.String())
		}
	}
}
