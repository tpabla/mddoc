# mddoc

**Documentation humans can read, next to the code, with tests that show what's still true.**

Write markdown in a `/*md` comment, above ordinary tests. `mddoc` combines the two into one report: your explanation and diagrams, then the live test results.

    go test -json ./... | go run ./cmd/mddoc | mdd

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

Start with `shipping/shipping_test.go`.

- `/*md` opens a comment and `*/` closes it, each on its own line. Lines between need no prefix.
- Name each case so it reads as behavior: "exactly $50 is free".
- `t.Attr("subtotal", ...)` adds a column to the report, and lets `-base` spot a changed value.
- Leave a blank line between `*/` and a following declaration. Otherwise gofmt treats it as a doc comment and rewrites the markdown.

## Other languages

`mddoc` also reads JUnit XML, which most test runners can write. `typescript/` has the same spec using Vitest:

    cd typescript && npm install && npm run test:junit; cd ..
    go run ./cmd/mddoc -junit typescript/test-results.xml -src typescript | mdd

- End a case name with its values, as in `exactly $50 is free (subtotal=5000, want=0)`, to get the same columns and comparison.
- Only Vitest has been tried. The XML must give each test's file path, and only `/*md` comments are read.

`examples/` shows markdown comments in other languages, for editors that render them.
