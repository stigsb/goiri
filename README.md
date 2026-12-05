# goiri

RFC 3987 IRI parsing, validation, resolution and relativization for Go.

A port of the Rust crate [oxiri](https://github.com/oxigraph/oxiri) 0.2.11,
used by [gordf](https://github.com/stigsb/gordf). No dependencies outside the
standard library.

```go
import iri "github.com/stigsb/goiri"
```

```go
base, _ := iri.Parse("http://foo.com/bar/baz")
i, _ := base.Resolve("../bat?q#f")        // http://foo.com/bat?q#f
r, _ := base.Relativize(i)                 // /bat?q#f
ref, _ := iri.ParseRef("//example.com/x")  // relative references too
```

| oxiri | goiri |
|---|---|
| `IriRef<T>` | `Ref` |
| `Iri<T>` | `IRI` |
| `parse` / `parse_unchecked` | `ParseRef` / `ParseRefUnchecked`, `Parse` / `ParseUnchecked` |
| `resolve` / `resolve_unchecked` | `Resolve` / `ResolveUnchecked` |
| `resolve_into` | `AppendResolve` (appends to a `[]byte`) |
| `relativize` | `IRI.Relativize` |
| `scheme()` etc. returning `Option` | `Scheme()` etc. returning `(string, bool)` |
| serde | `encoding.TextMarshaler` / `TextUnmarshaler` |
| `IriParseError` / `IriRelativizeError` | `*ParseError` / `ErrRelativize` |

## Compatibility

Exact behavioural parity with oxiri: the same inputs accepted or rejected,
byte-identical output from resolution and relativization, and the same
component boundaries. Three layers check it:

1. **Upstream tests.** All 494 cases from oxiri's `tests/lib.rs`, generated
   into `upstream_cases_test.go` by `internal/gen/upstream_tests.py`.
2. **Differential test against oxiri itself.** `testdata/oracle.jsonl.gz` holds
   oxiri 0.2.11's results for 90,117 parse, resolve and relativize requests
   over upstream's inputs plus 1,500 seeded random ones. `TestOracle` requires
   goiri to match every one. Regenerate with `tools/oracle/gen-golden.sh`
   (needs Rust); CI checks the committed file is current.
3. **Fuzzing.** `FuzzResolve` checks invariants: no panics, checked and
   unchecked agree, results reparse, and relativize round-trips.

Deliberate differences, each marked `// divergence:` in the code:

- Go strings may hold invalid UTF-8. Checked parsing rejects it; unchecked
  parsing copies the bytes through unchanged.
- `AppendResolve` works with a non-empty buffer. oxiri's `resolve_into`
  gives wrong results unless the buffer is empty.
- IPv6 hosts are checked with `net/netip` plus extra rules (no IPv4, no
  zones) so they accept what Rust's `Ipv6Addr` accepts.

## License

MIT. This is a derivative of oxiri, © 2018 Oxigraph developers, used under
its MIT license. See `third_party/oxiri-LICENSE-MIT`.
