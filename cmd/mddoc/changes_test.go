package main

import (
	"strings"
	"testing"
)

/*md
# Feature: Changed behavior

Shows a reviewer how a change moved the system's behavior, even when every test passes.
*/

/*md
## Edits to a case are shown

These are the ways to make a failing test go green without fixing anything.
*/

func TestCaseChanges(t *testing.T) {
	tests := []struct {
		name   string
		before caseRun
		after  caseRun
		want   string
	}{
		{"a changed expected value", caseRun{"pass", "want=0"}, caseRun{"pass", "want=599"}, "want: **0 → 599**"},
		{"a value that is no longer recorded", caseRun{"pass", "want=0"}, caseRun{"pass", ""}, "want: **0 → (none)**"},
		{"a deleted case", caseRun{"pass", "want=0"}, caseRun{}, "Removed (1)"},
		{"a skipped case", caseRun{"pass", "want=0"}, caseRun{"skip", ""}, "✅ pass → ⏭️ skipped"},
		{"a broken case", caseRun{"pass", "want=0"}, caseRun{"fail", "want=0"}, "✅ pass → ❌ fail"},
		{"a new case", caseRun{}, caseRun{"pass", "want=0"}, "Added (1)"},
		{"no change", caseRun{"pass", "want=0"}, caseRun{"pass", "want=0"}, "No test case was changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("before", tt.before.String())
			t.Attr("after", tt.after.String())
			t.Attr("shown", tt.want)

			var report strings.Builder
			writeChanges(&report, resultsOf(tt.before.events("TestCost/free")...), resultsOf(tt.after.events("TestCost/free")...))
			requireContains(t, report.String(), tt.want)
		})
	}
}

/*md
## A case that couldn't run isn't called removed

After a compile error or a panic, later cases are missing because nothing reached them.
Calling them removed would blame the author for something they didn't do.
*/

func TestCasesThatDidNotRun(t *testing.T) {
	tests := []struct {
		name  string
		after []testEvent
	}{
		{"the package doesn't compile", []testEvent{{Action: "fail", Package: "shop"}}},
		{"an earlier case panicked", []testEvent{
			output("TestCost/empty", "panic: boom\n"),
			outcome("TestCost/empty", "fail"),
			{Action: "fail", Package: "shop"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var report strings.Builder
			writeChanges(&report, resultsOf(outcome("TestCost/free", "pass")), resultsOf(tt.after...))
			requireContains(t, report.String(), "Missing: removed, or not reached before the tests stopped (1)")
			requireNotContains(t, report.String(), "🗑️ Removed")
		})
	}
}

/*md
## Cases that share a name are compared in order
*/

func TestCasesWithTheSameName(t *testing.T) {
	run := func(second string) *testResults {
		xml := `<testsuites><testsuite>
			<testcase classname="a.test.ts" name="is free (want=0)"/>
			<testcase classname="a.test.ts" name="is free (want=` + second + `)"/>
		</testsuite></testsuites>`
		results, err := parseJUnit(strings.NewReader(xml))
		if err != nil {
			t.Fatal(err)
		}
		return results
	}
	var report strings.Builder
	writeChanges(&report, run("1"), run("2"))
	requireContains(t, report.String(), "Changed (1)")
	requireContains(t, report.String(), "want: **1 → 2**")
}

/*md
## A first run has nothing to compare with

The report says so, and doesn't list every case as new.
*/

func TestNoEarlierResults(t *testing.T) {
	var report strings.Builder
	writeChanges(&report, nil, resultsOf(outcome("TestCost", "pass")))
	requireContains(t, report.String(), "Nothing to compare with")
	requireNotContains(t, report.String(), "Added")
}
