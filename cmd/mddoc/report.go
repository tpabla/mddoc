package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

var outcomeLabels = map[string]string{
	"pass": "✅ pass",
	"fail": "❌ fail",
	"skip": "⏭️ skipped",
	"":     "⚠️ did not finish",
}

type report struct {
	docs     []docFile
	results  *testResults
	compared bool
	base     *testResults // nil if the earlier run had no results
}

func (r report) write(out io.Writer) error {
	var report strings.Builder
	reported := map[*testResult]bool{}

	if r.compared {
		writeChanges(&report, r.base, r.results)
	}
	for _, doc := range r.docs {
		pkg := r.results.packageNamed(doc.pkg)
		underMarkdown := false
		for i, section := range doc.sections {
			if section.markdown != "" {
				underMarkdown = true
				fmt.Fprintf(&report, "%s\n\n", section.markdown)
				if !doc.isTest {
					fmt.Fprintf(&report, "_From `%s`. Not checked by tests._\n\n", doc.name)
				} else if !doc.hasTests(i) {
					fmt.Fprintf(&report, "> ⚠️ **Not proven:** no test in `%s` sits under this.\n\n", doc.name)
				}
				continue
			}
			if !underMarkdown {
				continue
			}
			cases := pkg.casesOf(section.testName)
			for _, c := range cases {
				reported[c] = true
			}
			writeCases(&report, section.testName, cases)
		}
	}
	writeOtherFailures(&report, r.results, reported)

	_, err := io.WriteString(out, strings.TrimSpace(report.String())+"\n")
	return err
}

func writeCases(report *strings.Builder, testName string, cases []*testResult) {
	if len(cases) == 0 {
		fmt.Fprintf(report, "`%s` ⚠️ did not run\n\n", testName)
		return
	}

	columns := mergeColumns(cases)
	writeTableLine(report, append(append([]string{"case"}, columns...), "result"))
	writeTableLine(report, slices.Repeat([]string{"---"}, len(columns)+2))
	for _, c := range cases {
		cells := []string{caseName(c, testName)}
		for _, column := range columns {
			cells = append(cells, c.attrValues[column])
		}
		writeTableLine(report, append(cells, outcomeLabels[c.outcome]))
	}
	report.WriteString("\n")

	for _, c := range cases {
		if c.outcome == "fail" || c.outcome == "" {
			writeOutput(report, caseName(c, testName), c.output.String())
		}
	}
}

func mergeColumns(cases []*testResult) []string {
	var columns []string
	for _, c := range cases {
		for _, name := range c.attrNames {
			if !slices.Contains(columns, name) {
				columns = append(columns, name)
			}
		}
	}
	return columns
}

func writeOtherFailures(report *strings.Builder, results *testResults, reported map[*testResult]bool) {
	var other strings.Builder
	for _, pkg := range results.packages {
		explained := false
		for _, test := range pkg.tests {
			if test.outcome != "fail" && test.outcome != "" {
				continue
			}
			explained = true
			// a parent with no output of its own only failed because a subtest did
			hasDetail := test.output.Len() > 0 || !pkg.hasSubtests(test)
			covered := slices.ContainsFunc(pkg.tests, func(t *testResult) bool {
				return reported[t] && (t == test || strings.HasPrefix(t.name, test.name+"/"))
			})
			if hasDetail && !covered {
				writeOutput(&other, pkg.path+" "+test.fullName(), test.output.String())
			}
		}
		if pkg.failed && !explained {
			writeOutput(&other, pkg.path, pkg.output.String())
		}
	}
	if other.Len() > 0 {
		fmt.Fprintf(report, "# Other failures\n\n%s", other.String())
	}
}

func writeOutput(report *strings.Builder, title, output string) {
	fmt.Fprintf(report, "**❌ %s**\n\n", title)
	if output = strings.Trim(output, "\n"); output != "" {
		fmt.Fprintf(report, "````text\n%s\n````\n\n", output)
	}
}

// caseName undoes the underscores that t.Run puts in place of spaces.
func caseName(c *testResult, testName string) string {
	if c.title != "" {
		return c.title
	}
	if c.name == testName {
		return testName
	}
	return strings.ReplaceAll(strings.TrimPrefix(c.name, testName+"/"), "_", " ")
}

func writeTableLine(report *strings.Builder, cells []string) {
	for _, cell := range cells {
		fmt.Fprintf(report, "| %s ", strings.ReplaceAll(cell, "|", `\|`))
	}
	report.WriteString("|\n")
}
