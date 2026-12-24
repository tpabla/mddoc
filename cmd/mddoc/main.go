// Command mddoc prints a markdown report: each /*md comment in the source files,
// followed by the results of the tests below it. It exits with status 1 if anything failed.
//
// Go results come from `go test -json` on stdin. For other languages, -junit names a
// JUnit XML file and -src the directory its test file paths are relative to.
// With -base, the report starts with the cases that changed since that earlier run.
package main

import (
	"errors"
	"flag"
	"log"
	"os"
)

var errNoResults = errors.New("no test results")

func main() {
	log.SetFlags(0)
	junitFile := flag.String("junit", "", "read results from this JUnit XML `file` instead of go test")
	srcDir := flag.String("src", ".", "`directory` that test file paths in the JUnit file are relative to")
	baseFile := flag.String("base", "", "compare with an earlier run saved in this `file`, in the same format")
	flag.Parse()

	var (
		r   report
		err error
	)
	parse := parseGoTest
	if *junitFile != "" {
		parse = parseJUnit
		if r.results, err = readResults(*junitFile, parse); err == nil {
			r.docs, err = loadSourceDocs(os.DirFS(*srcDir), r.results)
		}
	} else if r.results, err = parse(os.Stdin); err == nil {
		r.docs, err = loadGoDocs()
	}
	if err != nil {
		log.Fatal(err)
	}

	if *baseFile != "" {
		r.compared = true
		r.base, err = readResults(*baseFile, parse)
		if err != nil && !errors.Is(err, errNoResults) {
			log.Fatal(err)
		}
	}

	if err := r.write(os.Stdout); err != nil {
		log.Fatal(err)
	}
	if r.results.failed {
		os.Exit(1)
	}
}
