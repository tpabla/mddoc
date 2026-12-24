package main

import (
	"strings"
	"testing"
)

/*md
# Feature: Other languages through JUnit XML

Most test runners can write JUnit XML, so one tool can serve every language without
a plugin for each.
*/

func parseOneCase(t *testing.T, attributes, body string) *testResult {
	t.Helper()
	xml := `<testsuites><testsuite><testcase ` + attributes + `>` + body + `</testcase></testsuite></testsuites>`
	results, err := parseJUnit(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	return results.packages[0].tests[0]
}

/*md
## Values at the end of a name become columns

JUnit XML has no standard place for a case's inputs, so they go in its name.
Other text in brackets is left alone.
*/

func TestValuesInNames(t *testing.T) {
	tests := []struct {
		name      string
		caseName  string
		wantTitle string
		wantValue string
	}{
		{"one value", "is free (want=0)", "is free", "want: 0"},
		{"several values", "is free (subtotal=5000, want=0)", "is free", "subtotal: 5000, want: 0"},
		{"a value with spaces", "greets (name=Ada Lovelace)", "greets", "name: Ada Lovelace"},
		{"ordinary brackets", "is free (see policy)", "is free (see policy)", ""},
		{"brackets in the middle", "is (want=0) free", "is (want=0) free", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("name", tt.caseName)
			t.Attr("title", tt.wantTitle)
			t.Attr("values", tt.wantValue)

			got := parseOneCase(t, `classname="a.test.ts" name="`+tt.caseName+`"`, "")
			if got.title != tt.wantTitle {
				t.Errorf("title = %q, want %q", got.title, tt.wantTitle)
			}
			if values := describeValues(got); values != tt.wantValue {
				t.Errorf("values = %q, want %q", values, tt.wantValue)
			}
		})
	}
}

/*md
## Each kind of result is recognised
*/

func TestJUnitOutcomes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"an empty case passed", "", "✅ pass"},
		{"a failure", `<failure message="expected 0"/>`, "❌ fail"},
		{"an error, such as a file that won't load", `<error message="no module"/>`, "❌ fail"},
		{"a skipped case", "<skipped/>", "⏭️ skipped"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("shown", tt.want)

			got := parseOneCase(t, `classname="a.test.ts" name="case"`, tt.body)
			if outcomeLabels[got.outcome] != tt.want {
				t.Errorf("outcome = %q, want %q", outcomeLabels[got.outcome], tt.want)
			}
		})
	}
}
