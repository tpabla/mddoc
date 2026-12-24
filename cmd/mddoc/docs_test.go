package main

import (
	"strconv"
	"testing"
)

/*md
# Feature: Markdown in comments

You open a comment with the marker, write plain markdown, and close it on its own line.
No line in between needs a prefix, so tables and diagrams can be pasted straight in.
*/

/*md
## Only marked comments are used

Ordinary comments are for people reading the code, so they stay out of the report.
*/

func TestMarkedComments(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{"a marked comment", "/*md\n# Hi\n*/", 1},
		{"a marked comment with a space", "/* md\n# Hi\n*/", 1},
		{"two marked comments", "/*md\n# Hi\n*/\n\n/*md\n# Bye\n*/", 2},
		{"an ordinary comment", "/*\n# Hi\n*/", 0},
		{"a comment that only starts with md", "/*mdash\n# Hi\n*/", 0},
		{"a marker inside a string", "var s = `/*md\n# Hi\n*/`", 0},
		{"a file with a syntax error further down", "/*md\n# Hi\n*/\n\nfunc {", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("blocks", strconv.Itoa(tt.want))

			doc := parseGoDoc("shop", "shop.go", []byte("package shop\n\n"+tt.src+"\n"))
			if got := len(doc.sections); got != tt.want {
				t.Errorf("found %d blocks, want %d", got, tt.want)
			}
		})
	}
}

/*md
## A block is proven by the tests under it

A block covers everything up to the next heading at its level or above, as headings do
in any document. An introduction is therefore proven by the tests of its subsections.
*/

func TestProvenBlocks(t *testing.T) {
	const (
		feature  = "/*md\n# Feature\n*/\n\n"
		behavior = "/*md\n## Behavior\n*/\n\n"
		note     = "/*md\nJust a note.\n*/\n\n"
		fenced   = "/*md\n```sh\n# not a heading\n```\n\n## Behavior\n*/\n\n"
		test     = "func TestIt(t *testing.T) {}\n\n"
	)
	tests := []struct {
		name string
		src  string
		want bool // whether the first block is proven
	}{
		{"a test directly below", feature + test, true},
		{"a test below its subsection", feature + behavior + test, true},
		{"a test below a note without a heading", feature + note + test, true},
		{"a test above it", test + feature, false},
		{"a test that belongs to the next feature", behavior + feature + test, false},
		{"a hash inside a code block is not a heading", fenced + behavior + test, false},
		{"no test at all", feature, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("proven", strconv.FormatBool(tt.want))

			doc := parseGoDoc("shop", "shop_test.go", []byte("package shop\n\n"+tt.src))
			first := 0
			for doc.sections[first].markdown == "" {
				first++
			}
			if got := doc.hasTests(first); got != tt.want {
				t.Errorf("proven = %t, want %t", got, tt.want)
			}
		})
	}
}
