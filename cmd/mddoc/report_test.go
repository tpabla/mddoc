package main

import (
	"strings"
	"testing"
)

/*md
# Feature: An honest report

A reader must be able to tell what is proven, what is only claimed and what is broken.
*/

func reportOn(t *testing.T, filename, src string, events ...testEvent) string {
	t.Helper()
	var out strings.Builder
	r := report{
		docs:    []docFile{parseGoDoc("shop", filename, []byte("package shop\n\n"+src))},
		results: resultsOf(events...),
	}
	if err := r.write(&out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

const (
	testedDoc = "/*md\n# Shipping\n*/\n\nfunc TestCost(t *testing.T) {}\n"
	loneDoc   = "/*md\n# Shipping\n*/\n"
)

/*md
## Docs say how far to trust them
*/

func TestTrustLabels(t *testing.T) {
	passed := outcome("TestCost", "pass")
	tests := []struct {
		name     string
		filename string
		src      string
		events   []testEvent
		want     string
	}{
		{"a test under it ran", "shop_test.go", testedDoc, []testEvent{passed}, "✅ pass"},
		{"a test under it didn't run", "shop_test.go", testedDoc, nil, "⚠️ did not run"},
		{"no test is under it", "shop_test.go", loneDoc, []testEvent{passed}, "Not proven"},
		{"it's in a program file", "shop.go", loneDoc, []testEvent{passed}, "Not checked by tests"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("label", tt.want)
			requireContains(t, reportOn(t, tt.filename, tt.src, tt.events...), tt.want)
		})
	}
}

/*md
## Every failure is shown

That includes tests nobody wrote docs for. A report that hid them would be worse than none.
*/

func TestFailuresAreShown(t *testing.T) {
	packageFailed := testEvent{Action: "fail", Package: "shop"}

	t.Run("a documented test shows its output", func(t *testing.T) {
		got := reportOn(t, "shop_test.go", testedDoc,
			output("TestCost/free", "got 599, want 0\n"), outcome("TestCost/free", "fail"), outcome("TestCost", "fail"), packageFailed)
		requireContains(t, got, "| free | ❌ fail |")
		requireContains(t, got, "got 599, want 0")
		requireNotContains(t, got, "Other failures")
	})
	t.Run("a test without docs is listed at the end", func(t *testing.T) {
		got := reportOn(t, "shop_test.go", loneDoc,
			output("TestRefund", "no refund\n"), outcome("TestRefund", "fail"), packageFailed)
		requireContains(t, got, "# Other failures\n\n**❌ shop TestRefund**")
		requireContains(t, got, "no refund")
	})
	t.Run("a package that doesn't compile shows the compiler's message", func(t *testing.T) {
		got := reportOn(t, "shop_test.go", testedDoc, output("", "undefined: Cozt\n"), packageFailed)
		requireContains(t, got, "did not run")
		requireContains(t, got, "undefined: Cozt")
	})
	t.Run("a parent isn't listed again for its subtest's failure", func(t *testing.T) {
		got := reportOn(t, "shop_test.go", loneDoc,
			output("TestRefund/late", "no refund\n"), outcome("TestRefund/late", "fail"), outcome("TestRefund", "fail"), packageFailed)
		if n := strings.Count(got, "**❌"); n != 1 {
			t.Errorf("listed %d failures, want 1:\n%s", n, got)
		}
	})
}

/*md
## Text in a cell can't break the table
*/

func TestTableCells(t *testing.T) {
	got := reportOn(t, "shop_test.go", testedDoc, outcome("TestCost/a|b", "pass"))
	requireContains(t, got, `| a\|b | ✅ pass |`)
}
