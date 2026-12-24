# mddoc

**Documentation humans can read, next to the code, with tests that show what's still true.**

Write markdown in a `/*md` comment, above ordinary tests. `mddoc` combines the two into one report: your explanation and diagrams, then the live test results.

    go test -json ./... | go run ./cmd/mddoc | mdd

This repo documents itself that way. Run the command to read how `mddoc` works, or open the latest [Actions run](../../actions/workflows/mddoc.yml?query=branch%3Amain) to see it on GitHub.

It prints plain markdown, so any viewer works. It exits with status 1 if a test failed.

## What the report shows

- **Changed behavior.** With `-base`, the report starts with every test case whose values changed, or that was removed, added or newly skipped. A test edited to make it pass shows up here, even though the build is green.

      go test -json ./... > /tmp/base.json      # on main
      go test -json ./... | go run ./cmd/mddoc -base /tmp/base.json

- **Docs that aren't proven.** Markdown in a test file with no test under it gets a warning. A block covers everything up to the next heading at its level or above.
- **Docs in program files.** These are included and labelled as not checked by tests.
- **Failures.** Output appears under the table. Failures in tests with no markdown are listed at the end.

`.github/workflows/mddoc.yml` puts the report on each GitHub Actions run page, and compares pull requests with their base branch.

## Writing it

Start with `examples/go/shipping/shipping_test.go`, then `cmd/mddoc/changes_test.go` for a real one.

- `/*md` opens a comment and `*/` closes it, each on its own line. Lines between need no prefix.
- Name each case so it reads as behavior: "exactly $50 is free".
- `t.Attr("subtotal", ...)` adds a column to the report, and lets `-base` spot a changed value.
- Leave a blank line between `*/` and a following declaration. Otherwise gofmt treats it as a doc comment and rewrites the markdown.

## Other languages

`mddoc` also reads JUnit XML, which most test runners can write. `examples/typescript/` has the shipping spec using Vitest:

    (cd examples/typescript && npm install && npm run test:junit)
    go run ./cmd/mddoc -junit examples/typescript/test-results.xml -src examples/typescript | mdd

- End a case name with its values, as in `exactly $50 is free (subtotal=5000, want=0)`, to get the same columns and comparison.
- Only Vitest has been tried. The XML must give each test's file path, and only `/*md` comments are read.

`examples/comments/` shows markdown comments in more languages, for editors that render them.

## Changing mddoc

- Put a feature's spec in a `/*md` comment above the tests that prove it. Say why the behavior matters; let the cases say what it is.
- Put the reason for a design in the program file it explains.
- Record the values a reader needs with `t.Attr`, including the expected one.
- Read the report before you push. Nothing should be marked "Not proven".
