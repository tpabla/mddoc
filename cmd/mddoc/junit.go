package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

type junitReport struct {
	Suites []struct {
		Name  string `xml:"name,attr"`
		Cases []struct {
			Name      string        `xml:"name,attr"`
			ClassName string        `xml:"classname,attr"`
			File      string        `xml:"file,attr"`
			Failure   *junitProblem `xml:"failure"`
			Error     *junitProblem `xml:"error"`
			Skipped   *struct{}     `xml:"skipped"`
		} `xml:"testcase"`
	} `xml:"testsuite"`
}

type junitProblem struct {
	Message string `xml:"message,attr"`
	Detail  string `xml:",chardata"`
}

// caseValues matches the values at the end of a name such as "is free (subtotal=5000, want=0)".
var caseValues = regexp.MustCompile(`^(.*\S)\s*\(((?:[^\s=(),]+=[^=,]*)(?:, [^\s=(),]+=[^=,]*)*)\)$`)

// parseJUnit treats each test file as a package.
func parseJUnit(in io.Reader) (*testResults, error) {
	var report junitReport
	if err := xml.NewDecoder(in).Decode(&report); errors.Is(err, io.EOF) {
		return nil, errNoResults
	} else if err != nil {
		return nil, err
	}

	results := &testResults{}
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			path := c.File
			if path == "" {
				path = c.ClassName
			}
			file := results.packageNamed(path)
			test := &testResult{
				name:       fmt.Sprintf("%s/%d", path, len(file.tests)),
				title:      c.Name,
				outcome:    "pass",
				attrValues: map[string]string{},
			}
			if match := caseValues.FindStringSubmatch(c.Name); match != nil {
				test.title = match[1]
				for pair := range strings.SplitSeq(match[2], ", ") {
					name, value, _ := strings.Cut(pair, "=")
					test.setAttr(name, value)
				}
			}
			problem := c.Failure
			if problem == nil {
				problem = c.Error
			}
			switch {
			case problem != nil:
				test.outcome = "fail"
				file.failed, results.failed = true, true
				test.output.WriteString(problem.text())
			case c.Skipped != nil:
				test.outcome = "skip"
			}
			file.tests = append(file.tests, test)
		}
	}
	if len(results.packages) == 0 {
		return nil, errNoResults
	}
	return results, nil
}

func (p *junitProblem) text() string {
	if detail := strings.TrimSpace(p.Detail); detail != "" {
		return detail
	}
	return p.Message
}
