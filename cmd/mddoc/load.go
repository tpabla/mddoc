package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Languages with /* */ comments
var sourceExtensions = []string{
	".c", ".cc", ".cpp", ".cs", ".css", ".cts", ".h", ".java", ".js", ".jsx", ".kt",
	".mjs", ".mts", ".php", ".rs", ".scala", ".scss", ".sql", ".swift", ".ts", ".tsx",
}

func readResults(filename string, parse func(io.Reader) (*testResults, error)) (*testResults, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	results, err := parse(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	return results, nil
}

// docFirst puts doc.go, where Go packages introduce themselves, ahead of the other files.
func docFirst(names []string) []string {
	return slices.SortedStableFunc(slices.Values(names), func(a, b string) int {
		switch {
		case a == b || a != "doc.go" && b != "doc.go":
			return 0
		case a == "doc.go":
			return -1
		default:
			return 1
		}
	})
}

// loadGoDocs reads the Go files of every package under the current directory.
func loadGoDocs() ([]docFile, error) {
	cmd := exec.Command("go", "list", "-e", "-json=ImportPath,Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles", "./...")
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	var docs []docFile
	for dec := json.NewDecoder(out); ; {
		var pkg struct {
			ImportPath, Dir                              string
			GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
		}
		if err := dec.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		for _, name := range docFirst(slices.Concat(pkg.GoFiles, pkg.CgoFiles, pkg.TestGoFiles, pkg.XTestGoFiles)) {
			src, err := os.ReadFile(filepath.Join(pkg.Dir, name))
			if err != nil {
				return nil, err
			}
			docs = append(docs, parseGoDoc(pkg.ImportPath, name, src))
		}
	}
	return docs, cmd.Wait()
}

// loadSourceDocs finds markdown in any source file. JUnit XML doesn't say where in a file
// a test is, so a test file's results all go after its markdown.
func loadSourceDocs(src fs.FS, results *testResults) ([]docFile, error) {
	var docs []docFile
	found := map[string]bool{}
	err := fs.WalkDir(src, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if base := entry.Name(); name != "." && (strings.HasPrefix(base, ".") || base == "node_modules" || base == "vendor") {
				return fs.SkipDir
			}
			return nil
		}
		isTest := slices.ContainsFunc(results.packages, func(p *packageResult) bool { return p.path == name })
		if !isTest && !slices.Contains(sourceExtensions, path.Ext(name)) {
			return nil
		}
		source, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		found[name] = true
		docs = append(docs, parseSourceDoc(name, string(source), isTest))
		return nil
	})
	for _, pkg := range results.packages {
		if !found[pkg.path] {
			log.Printf("no test file %q under -src, so its markdown is left out", pkg.path)
		}
	}
	return docs, err
}
