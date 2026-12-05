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
- No dependencies outside the standard library.
- Package name is `iri`, module path `github.com/stigsb/goiri`.
- `gofmt`, `go vet` and `go test -race ./...` must pass (see CI).
