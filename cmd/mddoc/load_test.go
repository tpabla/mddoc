package main

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

/*md
# Feature: Finding documentation

Program files are read as well as tests, because the reason for a design usually
belongs beside the code it explains.
*/

/*md
## Your source is searched, other people's isn't
*/

func TestSourceSearch(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		found bool
	}{
		{"a program file", "src/cost.ts", true},
		{"a file in another language", "native/cost.rs", true},
		{"an installed dependency", "node_modules/lib/index.js", false},
		{"a vendored dependency", "vendor/lib/lib.php", false},
		{"a hidden folder", ".cache/cost.ts", false},
		{"a file that isn't source code", "notes.txt", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("file", tt.path)
			t.Attr("searched", strconv.FormatBool(tt.found))

			files := fstest.MapFS{tt.path: {Data: []byte("/*md\n# Hi\n*/\n")}}
			docs, err := loadSourceDocs(files, &testResults{})
			if err != nil {
				t.Fatal(err)
			}
			if found := len(docs) == 1 && len(docs[0].sections) == 1; found != tt.found {
				t.Errorf("found = %t, want %t", found, tt.found)
			}
		})
	}
}

/*md
## A package's introduction comes first

Go packages introduce themselves in `doc.go`, so its docs open that package's section.
*/

func TestIntroductionComesFirst(t *testing.T) {
	got := docFirst([]string{"cost.go", "doc.go", "rates.go", "cost_test.go"})
	want := []string{"doc.go", "cost.go", "rates.go", "cost_test.go"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %s, want %s", strings.Join(got, ", "), strings.Join(want, ", "))
	}
}
