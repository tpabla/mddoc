package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// testEvent is one line of `go test -json`; see `go doc test2json`.
type testEvent struct {
	Action, Package, ImportPath, Test, Output, Key, Value string
}

type testResult struct {
	name       string // full name, such as TestCost/empty_order
	title      string // name as written in the source, if the format keeps it
	outcome    string // pass, fail, skip, or empty if it never finished
	attrNames  []string
	attrValues map[string]string
	output     strings.Builder
}

type packageResult struct {
	path   string
	failed bool
	tests  []*testResult
	output strings.Builder
}

type testResults struct {
	failed   bool
	packages []*packageResult
}

func parseGoTest(in io.Reader) (*testResults, error) {
	results := &testResults{}
	lines := bufio.NewReader(in)
	for {
		line, err := lines.ReadBytes('\n')
		if len(line) > 0 {
			var event testEvent
			if jsonErr := json.Unmarshal(line, &event); jsonErr != nil {
				return nil, fmt.Errorf("input is not `go test -json` output: %q", line)
			}
			results.add(event)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if len(results.packages) == 0 {
		return nil, fmt.Errorf("%w; expected `go test -json ./...` output", errNoResults)
	}
	return results, nil
}

func (r *testResults) add(event testEvent) {
	if event.Action == "fail" || event.Action == "build-fail" {
		r.failed = true
	}
	path := event.Package
	if path == "" {
		// build events name the test variant, such as "a/b [a/b.test]"
		path, _, _ = strings.Cut(event.ImportPath, " ")
		path = strings.TrimSuffix(path, "_test")
	}
	pkg := r.packageNamed(path)

	if event.Test == "" {
		switch event.Action {
		case "fail", "build-fail":
			pkg.failed = true
		case "output", "build-output":
			pkg.output.WriteString(event.Output)
		}
		return
	}

	test := pkg.testNamed(event.Test)
	switch event.Action {
	case "pass", "fail", "skip":
		test.outcome = event.Action
	case "attr":
		test.setAttr(event.Key, event.Value)
	case "output":
		if text := strings.TrimSpace(event.Output); !strings.HasPrefix(text, "=== ") && !strings.HasPrefix(text, "--- ") {
			test.output.WriteString(event.Output)
		}
	}
}

func (r *testResults) packageNamed(path string) *packageResult {
	for _, pkg := range r.packages {
		if pkg.path == path {
			return pkg
		}
	}
	pkg := &packageResult{path: path}
	r.packages = append(r.packages, pkg)
	return pkg
}

func (p *packageResult) testNamed(name string) *testResult {
	if i := slices.IndexFunc(p.tests, func(t *testResult) bool { return t.name == name }); i >= 0 {
		return p.tests[i]
	}
	test := &testResult{name: name, attrValues: map[string]string{}}
	p.tests = append(p.tests, test)
	return test
}

// setAttr records a named value, keeping the order values were first set in.
func (t *testResult) setAttr(name, value string) {
	if _, seen := t.attrValues[name]; !seen {
		t.attrNames = append(t.attrNames, name)
	}
	t.attrValues[name] = value
}

// fullName is the test's name for display outside its own table.
func (t *testResult) fullName() string {
	if t.title != "" {
		return t.title
	}
	top, rest, isSubtest := strings.Cut(t.name, "/")
	if !isSubtest {
		return top
	}
	return top + " › " + strings.ReplaceAll(rest, "_", " ")
}

func (p *packageResult) hasSubtests(test *testResult) bool {
	return slices.ContainsFunc(p.tests, func(other *testResult) bool {
		return strings.HasPrefix(other.name, test.name+"/")
	})
}

// stoppedEarly reports whether tests may be missing because of a panic or a file that didn't load.
func (p *packageResult) stoppedEarly() bool {
	return p.failed && (len(p.tests) == 0 || slices.ContainsFunc(p.tests, func(t *testResult) bool {
		return t.outcome == "" || t.title == p.path || strings.Contains(t.output.String(), "panic: ")
	}))
}

// casesOf returns a test's innermost subtests, or the test itself if it has none.
func (p *packageResult) casesOf(testName string) []*testResult {
	var cases []*testResult
	for _, test := range p.tests {
		if test.name != testName && !strings.HasPrefix(test.name, testName+"/") {
			continue
		}
		// a parent that fails on its own account has output worth showing
		if !p.hasSubtests(test) || test.outcome == "fail" && test.output.Len() > 0 {
			cases = append(cases, test)
		}
	}
	return cases
}
