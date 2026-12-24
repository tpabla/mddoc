package main

import (
	"errors"
	"strings"
	"testing"
)

/*md
# Feature: Reading Go test results

Reads what `go test -json` already prints, so tests need no library or special runner.
*/

func TestGoOutcomes(t *testing.T) {
	const start = `{"Action":"run","Package":"shop","Test":"TestCost"}` + "\n"
	tests := []struct {
		name  string
		lines string
		want  string
	}{
		{"a passing test", start + `{"Action":"pass","Package":"shop","Test":"TestCost"}`, "✅ pass"},
		{"a failing test", start + `{"Action":"fail","Package":"shop","Test":"TestCost"}`, "❌ fail"},
		{"a skipped test", start + `{"Action":"skip","Package":"shop","Test":"TestCost"}`, "⏭️ skipped"},
		{"a test that was cut off", start, "⚠️ did not finish"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("shown", tt.want)

			results, err := parseGoTest(strings.NewReader(tt.lines))
			if err != nil {
				t.Fatal(err)
			}
			if got := outcomeLabels[results.packages[0].tests[0].outcome]; got != tt.want {
				t.Errorf("outcome = %q, want %q", got, tt.want)
			}
		})
	}
}

/*md
## A failed build is a failure

The compiler reports it against the package, with no test to blame.
*/

func TestBuildFailure(t *testing.T) {
	results, err := parseGoTest(strings.NewReader(
		`{"Action":"build-output","ImportPath":"shop [shop.test]","Output":"undefined: Cozt\n"}` + "\n" +
			`{"Action":"build-fail","ImportPath":"shop [shop.test]"}` + "\n" +
			`{"Action":"fail","Package":"shop"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !results.failed || len(results.packages) != 1 {
		t.Fatalf("failed = %t with %d packages, want one failed package", results.failed, len(results.packages))
	}
	requireContains(t, results.packages[0].output.String(), "undefined: Cozt")
}

/*md
## Bad input is an error, not an empty report

An empty report would look like nothing is wrong.
*/

func TestBadInput(t *testing.T) {
	t.Run("nothing was piped in", func(t *testing.T) {
		if _, err := parseGoTest(strings.NewReader("")); !errors.Is(err, errNoResults) {
			t.Errorf("err = %v, want errNoResults", err)
		}
	})
	t.Run("plain go test output without -json", func(t *testing.T) {
		if _, err := parseGoTest(strings.NewReader("ok  \tshop\t0.1s\n")); err == nil {
			t.Error("no error for input that isn't JSON")
		}
	})
	t.Run("a JUnit file with no tests", func(t *testing.T) {
		if _, err := parseJUnit(strings.NewReader("<testsuites></testsuites>")); !errors.Is(err, errNoResults) {
			t.Errorf("err = %v, want errNoResults", err)
		}
	})
}
