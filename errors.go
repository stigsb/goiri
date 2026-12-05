package iri

import (
	"errors"
	"fmt"
	"strings"
)

type errKind int

const (
	errNoScheme errKind = iota
	errInvalidHostCharacter
	errInvalidHostIP
	errInvalidPortCharacter
	errInvalidIRICodePoint
	errInvalidPercentEncoding
	errPathStartingWithTwoSlashes
)

// ParseError reports why an IRI or IRI reference is invalid.
//
// Messages are oxiri's, word for word.
type ParseError struct {
	kind errKind
	char rune   // the offending character, where there is one
	enc  string // the bad percent-encoding, for errInvalidPercentEncoding
	ip   error  // the IPv6 parse error, for errInvalidHostIP
}

func (e *ParseError) Error() string {
	switch e.kind {
	case errNoScheme:
		return "No scheme found in an absolute IRI"
	case errInvalidHostCharacter:
		return fmt.Sprintf("Invalid character '%c' in host", e.char)
	case errInvalidHostIP:
		// Rust's AddrParseError text, which oxiri prints.
		return "Invalid host IP (invalid IPv6 address syntax)"
	case errInvalidPortCharacter:
		return fmt.Sprintf("Invalid character '%c'", e.char)
	case errInvalidIRICodePoint:
		return fmt.Sprintf("Invalid IRI code point '%c'", e.char)
	case errInvalidPercentEncoding:
		return fmt.Sprintf("Invalid IRI percent encoding '%s'", e.enc)
	case errPathStartingWithTwoSlashes:
		return "An IRI path is not allowed to start with //"
	}
	return "invalid IRI"
}

// Unwrap returns the underlying IPv6 address error, if any.
func (e *ParseError) Unwrap() error { return e.ip }

// ErrRelativize is returned by [IRI.Relativize] when no relative reference
// can resolve back to the given IRI.
var ErrRelativize = errors.New("It is not possible to make this IRI relative because it contains `/..` or `/.`")

// errNotIPv6 is wrapped when netip parses the host but it is not a plain
// IPv6 address (an IPv4 address, or one with a zone).
var errNotIPv6 = errors.New("not an IPv6 address")

func percentEncodingError(runes ...rune) *ParseError {
	var b strings.Builder
	for _, r := range runes {
		if r >= 0 {
			b.WriteRune(r)
		}
	}
	return &ParseError{kind: errInvalidPercentEncoding, enc: b.String()}
}
