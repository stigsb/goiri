# goiri

RFC 3987 IRI parsing, validation, resolution and relativization for Go.

A port of the Rust crate [oxiri](https://github.com/oxigraph/oxiri) 0.2.11,
used by [gordf](https://github.com/stigsb/gordf). No dependencies outside the
standard library.

```go
import iri "github.com/stigsb/goiri"
```

Status: scaffold only. The port has not started yet.

## Compatibility

The goal is exact behavioural parity with oxiri: the same inputs accepted or
rejected, and byte-identical output from resolution and relativization. The
upstream test tables (`oxiri/tests/lib.rs`, about 600 cases) are carried over
as Go table tests.

## License

MIT. This is a derivative of oxiri, © 2018 Oxigraph developers, used under
its MIT license. See `third_party/oxiri-LICENSE-MIT`.
