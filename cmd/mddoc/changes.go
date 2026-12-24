package main

import (
	"fmt"
	"strings"
)

/*md
# Why changes compare test runs, not source

An agent can turn a red build green by editing the expected value, deleting the case or
skipping it. The build then passes, so the build can't be what warns you.

A source diff shows these edits, but buried among the rest. Comparing what the tests
recorded leaves only the behavior that moved.
*/

const noValue = "(none)"

type caseKey struct {
	pkg, name  string
	occurrence int // tells apart cases that share a name
}

type caseList struct {
	keys  []caseKey
	cases map[caseKey]*testResult
}

func listCases(results *testResults) caseList {
	list := caseList{cases: map[caseKey]*testResult{}}
	for _, pkg := range results.packages {
		for _, test := range pkg.tests {
			if pkg.hasSubtests(test) {
				continue
			}
			key := caseKey{pkg: pkg.path, name: test.fullName()}
			for list.cases[key] != nil {
				key.occurrence++
			}
			list.keys = append(list.keys, key)
			list.cases[key] = test
		}
	}
	return list
}

func writeChanges(report *strings.Builder, baseResults, results *testResults) {
	report.WriteString("# Changed behavior\n\n")
	if baseResults == nil {
		report.WriteString("Nothing to compare with: the earlier run has no test results.\n\n")
		return
	}

	base, head := listCases(baseResults), listCases(results)
	var changed, removed, notRun, added [][]string
	for _, key := range base.keys {
		before, after := base.cases[key], head.cases[key]
		if after == nil && results.packageNamed(key.pkg).stoppedEarly() {
			notRun = append(notRun, []string{key.pkg, key.name, describeValues(before)})
		} else if after == nil {
			removed = append(removed, []string{key.pkg, key.name, describeValues(before)})
		} else if differences := compareCase(before, after); len(differences) > 0 {
			changed = append(changed, []string{key.pkg, key.name, strings.Join(differences, "<br>")})
		}
	}
	for _, key := range head.keys {
		if base.cases[key] == nil {
			added = append(added, []string{key.pkg, key.name, describeValues(head.cases[key])})
		}
	}

	if len(changed)+len(removed)+len(notRun)+len(added) == 0 {
		report.WriteString("No test case was changed, added or removed.\n\n")
		return
	}
	writeChangeTable(report, "✏️ Changed", "before → after", changed)
	writeChangeTable(report, "🗑️ Removed", "values", removed)
	writeChangeTable(report, "⚠️ Missing: removed, or not reached before the tests stopped", "values", notRun)
	writeChangeTable(report, "➕ Added", "values", added)
}

func compareCase(before, after *testResult) []string {
	if after.outcome != before.outcome && (after.outcome == "skip" || after.outcome == "") {
		// it may have stopped before recording its values
		return []string{describeOutcomeChange(before, after)}
	}

	var differences []string
	for _, name := range mergeColumns([]*testResult{before, after}) {
		if was, is := valueOf(before, name), valueOf(after, name); was != is {
			differences = append(differences, fmt.Sprintf("%s: **%s → %s**", name, was, is))
		}
	}
	if before.outcome != after.outcome {
		differences = append(differences, describeOutcomeChange(before, after))
	}
	return differences
}

func describeOutcomeChange(before, after *testResult) string {
	return fmt.Sprintf("result: **%s → %s**", outcomeLabels[before.outcome], outcomeLabels[after.outcome])
}

func valueOf(test *testResult, name string) string {
	if value, ok := test.attrValues[name]; ok {
		return value
	}
	return noValue
}

func describeValues(test *testResult) string {
	var values []string
	for _, name := range test.attrNames {
		values = append(values, name+": "+test.attrValues[name])
	}
	return strings.Join(values, ", ")
}

func writeChangeTable(report *strings.Builder, title, valuesColumn string, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(report, "## %s (%d)\n\n", title, len(rows))
	writeTableLine(report, []string{"where", "case", valuesColumn})
	writeTableLine(report, []string{"---", "---", "---"})
	for _, row := range rows {
		writeTableLine(report, row)
	}
	report.WriteString("\n")
}
