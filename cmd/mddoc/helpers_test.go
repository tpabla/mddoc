package main

import (
	"strings"
	"testing"
)

// caseRun is how one test case went. The zero value means the case doesn't exist.
type caseRun struct {
	outcome string
	values  string // such as "subtotal=5000 want=0"
}

func (c caseRun) String() string {
	if c.outcome == "" {
		return "no such case"
	}
	return strings.TrimSpace(c.outcome + " " + c.values)
}

func (c caseRun) events(test string) []testEvent {
	if c.outcome == "" {
		return nil
	}
	var events []testEvent
	for pair := range strings.FieldsSeq(c.values) {
		name, value, _ := strings.Cut(pair, "=")
		events = append(events, testEvent{Action: "attr", Package: "shop", Test: test, Key: name, Value: value})
	}
	return append(events, testEvent{Action: c.outcome, Package: "shop", Test: test})
}

func resultsOf(events ...testEvent) *testResults {
	results := &testResults{}
	results.packageNamed("shop")
	for _, event := range events {
		results.add(event)
	}
	return results
}

func output(test, text string) testEvent {
	return testEvent{Action: "output", Package: "shop", Test: test, Output: text}
}

func outcome(test, action string) testEvent {
	return testEvent{Action: action, Package: "shop", Test: test}
}

func requireContains(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("missing %q in:\n%s", want, got)
	}
}

func requireNotContains(t *testing.T, got, unwanted string) {
	t.Helper()
	if strings.Contains(got, unwanted) {
		t.Errorf("unexpected %q in:\n%s", unwanted, got)
	}
}
