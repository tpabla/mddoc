package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// docFile lists a source file's markdown comments and test functions in source order.
type docFile struct {
	pkg      string
	name     string
	isTest   bool
	sections []section
}

// section holds either markdown or the name of a test function.
type section struct {
	pos      token.Pos
	markdown string
	testName string
}

// parseGoDoc ignores syntax errors: the test results already report them.
func parseGoDoc(pkg, name string, src []byte) docFile {
	doc := docFile{pkg: pkg, name: name, isTest: strings.HasSuffix(name, "_test.go")}
	file, _ := parser.ParseFile(token.NewFileSet(), name, src, parser.ParseComments|parser.SkipObjectResolution)
	if file == nil {
		return doc
	}

	for _, group := range file.Comments {
		for _, comment := range group.List {
			if markdown, ok := markdownInComment(comment.Text); ok {
				doc.sections = append(doc.sections, section{pos: comment.Pos(), markdown: markdown})
			}
		}
	}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && doc.isTest && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
			doc.sections = append(doc.sections, section{pos: fn.Pos(), testName: fn.Name.Name})
		}
	}
	slices.SortFunc(doc.sections, func(a, b section) int { return int(a.pos - b.pos) })
	return doc
}

func parseSourceDoc(name, source string, isTest bool) docFile {
	doc := docFile{pkg: name, name: name, isTest: isTest}
	for {
		start := strings.Index(source, "/*md\n")
		if start < 0 {
			break
		}
		source = source[start:]
		end := strings.Index(source, "*/")
		if end < 0 {
			break
		}
		if markdown, ok := markdownInComment(source[:end+2]); ok {
			doc.sections = append(doc.sections, section{markdown: markdown})
		}
		source = source[end+2:]
	}
	if isTest {
		doc.sections = append(doc.sections, section{testName: name})
	}
	return doc
}

func markdownInComment(comment string) (string, bool) {
	opener, markdown, multiline := strings.Cut(comment, "\n")
	opener = strings.TrimSpace(opener)
	if !multiline || (opener != "/*md" && opener != "/* md") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimSuffix(markdown, "*/")), true
}

// hasTests reports whether a test sits under the markdown at index i. Like a heading in
// a document, a block covers everything up to the next one at its level or above.
func (d docFile) hasTests(i int) bool {
	level := headingLevel(d.sections[i].markdown)
	for _, next := range d.sections[i+1:] {
		if next.testName != "" {
			return true
		}
		if headingLevel(next.markdown) <= level {
			return false
		}
	}
	return false
}

// headingLevel returns the level of the first heading, or 7 if there is none.
func headingLevel(markdown string) int {
	inCodeFence := false
	for line := range strings.Lines(markdown) {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCodeFence = !inCodeFence
		}
		hashes := len(line) - len(strings.TrimLeft(line, "#"))
		if !inCodeFence && hashes >= 1 && hashes <= 6 && strings.HasPrefix(line[hashes:], " ") {
			return hashes
		}
	}
	return 7
}
