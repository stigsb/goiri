// Package iri validates, resolves and relativizes IRIs as defined by
// RFC 3987 (Internationalized Resource Identifiers).
//
// It is a Go port of the Rust crate oxiri 0.2.11
// (https://github.com/oxigraph/oxiri). The port follows the upstream code
// closely so that fixes can be carried across. Behaviour must match oxiri
// exactly: the same inputs are accepted or rejected, and resolution and
// relativization give byte-identical results.
package iri
