# goiri — agent notes

Go port of the Rust crate oxiri **0.2.11**. The upstream source is in any
cargo registry cache (`~/.cargo/registry/src/*/oxiri-0.2.11/`), or at
https://github.com/oxigraph/oxiri at the matching tag.

## Rules

- Port faithfully. Keep upstream function and type structure where Go allows
  it, so upstream fixes can be carried across. Note any deliberate divergence
  in a comment that starts with `// divergence:`.
- Parity is the acceptance test: every case in upstream `tests/lib.rs` becomes
  a Go table test with the same input and expected result.
- Generated or derived files: `upstream_cases_test.go` (from
  `internal/gen/upstream_tests.py`) and `testdata/oracle.jsonl.gz` (from
  `tools/oracle/gen-golden.sh`). Never edit them by hand.
- No dependencies outside the standard library.
- Package name is `iri`, module path `github.com/stigsb/goiri`.
- `gofmt`, `go build`, `go vet` and `go test -race ./...` must pass (see CI).
  CI sets `GOFLAGS=-trimpath`; use it locally too to share build cache
  entries across checkouts.
