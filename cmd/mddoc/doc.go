package main

/*md
# How mddoc works

A comment can claim anything. A test proves something but rarely says why it matters.
mddoc puts the two on one page, and marks what isn't proven.

```mermaid
flowchart LR
    S[Source files] -->|markdown comments| D[Docs]
    T[Test run] -->|go test JSON or JUnit XML| R[Results]
    B[Earlier test run] -.->|optional| C[Changes]
    R --> C
    D --> P[Markdown report]
    R --> P
    C --> P
```

It never runs tests or draws anything itself. It reads what test runners already
write and prints markdown, so people can keep their own runner and viewer.
*/
