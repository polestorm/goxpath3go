// Command speedata is the program whose size tools/compare measures: it reads an XML file, evaluates one
// XPath expression and prints the result as a string. The baseline program only reads the file.
//
//	speedata file.xml expression
package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/speedata/goxpath"
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: speedata file.xml expression")
		os.Exit(2)
	}
	src, err := os.ReadFile(os.Args[1])
	check(err)
	p, err := goxpath.NewParser(bytes.NewReader(src))
	check(err)
	v, err := p.Evaluate(os.Args[2])
	check(err)
	for _, it := range v {
		fmt.Println(goxpath.ItemStringvalue(it))
	}
}
