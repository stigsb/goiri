package iri

import "strings"

// positions holds the byte offsets that split an IRI into its components.
// Port of oxiri's IriElementsPositions.
//
//	scheme ":" "//" authority path "?" query "#" fragment
//	        ^schemeEnd   ^authorityEnd ^pathEnd ^queryEnd
//
// schemeEnd is just after the ":" (0 when there is no scheme). Each later
// end is the offset where that component stops.
type positions struct {
	schemeEnd    int
	authorityEnd int
	pathEnd      int
	queryEnd     int
}

// Ref is an RFC 3987 IRI reference. Unlike [IRI], it may be relative.
//
// The zero value is the empty relative reference "". Compare two Refs with
// their String values.
//
// Port of oxiri's IriRef.
type Ref struct {
	iri string
	pos positions
}

// ParseRef validates and parses an IRI reference.
//
// Use [ParseRefUnchecked] when the input is already known to be valid, to
// skip validation.
func ParseRef(s string) (Ref, error) {
	pos, err := parse(s, nil, nil, false)
	if err != nil {
		return Ref{}, err
	}
	return Ref{iri: s, pos: pos}, nil
}

// ParseRefUnchecked parses an IRI reference without validating it. On
// invalid input it still returns a Ref, but its components may not be
// meaningful.
func ParseRefUnchecked(s string) Ref {
	pos, _ := parse(s, nil, nil, true)
	return Ref{iri: s, pos: pos}
}

// Resolve validates ref and resolves it against r, following the RFC 3986
// relative resolution algorithm.
func (r Ref) Resolve(ref string) (Ref, error) {
	buf := make([]byte, 0, len(r.iri)+len(ref))
	pos, err := parse(ref, &r, &buf, false)
	if err != nil {
		return Ref{}, err
	}
	return Ref{iri: string(buf), pos: pos}, nil
}

// ResolveUnchecked is [Ref.Resolve] without validation.
func (r Ref) ResolveUnchecked(ref string) Ref {
	buf := make([]byte, 0, len(r.iri)+len(ref))
	pos, _ := parse(ref, &r, &buf, true)
	return Ref{iri: string(buf), pos: pos}
}

// AppendResolve resolves ref against r like [Ref.Resolve] and appends the
// result to dst. On error dst is returned unchanged.
//
// Port of oxiri's resolve_into.
func (r Ref) AppendResolve(dst []byte, ref string) ([]byte, error) {
	return appendResolve(r, dst, ref, false)
}

// AppendResolveUnchecked is [Ref.AppendResolve] without validation.
func (r Ref) AppendResolveUnchecked(dst []byte, ref string) []byte {
	dst, _ = appendResolve(r, dst, ref, true)
	return dst
}

// divergence: oxiri parses straight into the caller's buffer, which gives
// wrong results if that buffer is not empty, because the positions it copies
// from the base are not offset. Here the result is built in its own buffer
// and then appended, so a non-empty dst works.
func appendResolve(r Ref, dst []byte, ref string, unchecked bool) ([]byte, error) {
	buf := make([]byte, 0, len(r.iri)+len(ref))
	if _, err := parse(ref, &r, &buf, unchecked); err != nil {
		return dst, err
	}
	return append(dst, buf...), nil
}

// String returns the IRI reference.
func (r Ref) String() string { return r.iri }

// IsAbsolute reports whether the reference has a scheme, so is an absolute
// IRI.
func (r Ref) IsAbsolute() bool { return r.pos.schemeEnd != 0 }

// Scheme returns the scheme, without the trailing ":", and whether there is
// one.
func (r Ref) Scheme() (string, bool) {
	if r.pos.schemeEnd == 0 {
		return "", false
	}
	return r.iri[:r.pos.schemeEnd-1], true
}

// Authority returns the authority and whether there is one. An empty
// authority, as in "file:///x", is present and empty.
func (r Ref) Authority() (string, bool) {
	if r.pos.schemeEnd+2 > r.pos.authorityEnd {
		return "", false
	}
	return r.iri[r.pos.schemeEnd+2 : r.pos.authorityEnd], true
}

// Path returns the path. It is always present, but may be empty.
func (r Ref) Path() string { return r.iri[r.pos.authorityEnd:r.pos.pathEnd] }

// Query returns the query, without the leading "?", and whether there is
// one.
func (r Ref) Query() (string, bool) {
	if r.pos.pathEnd >= r.pos.queryEnd {
		return "", false
	}
	return r.iri[r.pos.pathEnd+1 : r.pos.queryEnd], true
}

// Fragment returns the fragment, without the leading "#", and whether there
// is one.
func (r Ref) Fragment() (string, bool) {
	if r.pos.queryEnd >= len(r.iri) {
		return "", false
	}
	return r.iri[r.pos.queryEnd+1:], true
}

// MarshalText implements [encoding.TextMarshaler].
func (r Ref) MarshalText() ([]byte, error) { return []byte(r.iri), nil }

// UnmarshalText implements [encoding.TextUnmarshaler]. It validates the
// input like [ParseRef].
func (r *Ref) UnmarshalText(text []byte) error {
	v, err := ParseRef(string(text))
	if err != nil {
		return err
	}
	*r = v
	return nil
}

// IRI is an absolute RFC 3987 IRI: an IRI reference with a scheme.
//
// The zero value is not a valid IRI. Compare two IRIs with their String
// values.
//
// Port of oxiri's Iri.
type IRI struct {
	ref Ref
}

// Parse validates and parses an absolute IRI. A relative reference is an
// error.
func Parse(s string) (IRI, error) {
	r, err := ParseRef(s)
	if err != nil {
		return IRI{}, err
	}
	return FromRef(r)
}

// ParseUnchecked parses an absolute IRI without validating it.
func ParseUnchecked(s string) IRI { return IRI{ref: ParseRefUnchecked(s)} }

// FromRef returns r as an IRI, or an error if r is relative.
func FromRef(r Ref) (IRI, error) {
	if !r.IsAbsolute() {
		return IRI{}, &ParseError{kind: errNoScheme}
	}
	return IRI{ref: r}, nil
}

// Ref returns the IRI as an IRI reference.
func (i IRI) Ref() Ref { return i.ref }

// Resolve validates ref and resolves it against i. The result is always
// absolute.
func (i IRI) Resolve(ref string) (IRI, error) {
	r, err := i.ref.Resolve(ref)
	if err != nil {
		return IRI{}, err
	}
	return IRI{ref: r}, nil
}

// ResolveUnchecked is [IRI.Resolve] without validation.
func (i IRI) ResolveUnchecked(ref string) IRI { return IRI{ref: i.ref.ResolveUnchecked(ref)} }

// AppendResolve is [Ref.AppendResolve] with i as the base.
func (i IRI) AppendResolve(dst []byte, ref string) ([]byte, error) {
	return i.ref.AppendResolve(dst, ref)
}

// AppendResolveUnchecked is [Ref.AppendResolveUnchecked] with i as the base.
func (i IRI) AppendResolveUnchecked(dst []byte, ref string) []byte {
	return i.ref.AppendResolveUnchecked(dst, ref)
}

// String returns the IRI.
func (i IRI) String() string { return i.ref.iri }

// Scheme returns the scheme, without the trailing ":". It is empty only for
// the zero IRI.
func (i IRI) Scheme() string {
	s, _ := i.ref.Scheme()
	return s
}

// Authority is [Ref.Authority].
func (i IRI) Authority() (string, bool) { return i.ref.Authority() }

// Path is [Ref.Path].
func (i IRI) Path() string { return i.ref.Path() }

// Query is [Ref.Query].
func (i IRI) Query() (string, bool) { return i.ref.Query() }

// Fragment is [Ref.Fragment].
func (i IRI) Fragment() (string, bool) { return i.ref.Fragment() }

// MarshalText implements [encoding.TextMarshaler].
func (i IRI) MarshalText() ([]byte, error) { return []byte(i.ref.iri), nil }

// UnmarshalText implements [encoding.TextUnmarshaler]. It validates the
// input like [Parse].
func (i *IRI) UnmarshalText(text []byte) error {
	v, err := Parse(string(text))
	if err != nil {
		return err
	}
	*i = v
	return nil
}

// Relativize returns the shortest IRI reference that resolves against i
// (the base) to abs.
//
// It fails when abs has "." or ".." path segments, because resolution
// removes them, so no reference can resolve back to abs.
//
// As upstream warns, the exact output may change between minor releases.
func (i IRI) Relativize(abs IRI) (Ref, error) {
	base := i
	absAuthority, absHasAuthority := abs.Authority()
	baseAuthority, baseHasAuthority := base.Authority()
	absPath := abs.Path()
	basePath := base.Path()
	absQuery, absHasQuery := abs.Query()
	baseQuery, baseHasQuery := base.Query()
	a := abs.ref

	// Resolution removes /. and /.. from hierarchical paths, so they can't
	// round-trip.
	for _, segment := range strings.Split(absPath, "/") {
		if segment == "." || segment == ".." {
			return Ref{}, ErrRelativize
		}
	}

	if abs.Scheme() != base.Scheme() ||
		!absHasAuthority &&
			(baseHasAuthority ||
				absPath == "" &&
					(basePath != "" || !absHasQuery && baseHasQuery)) ||
		// Might be confused with a scheme.
		mightBeScheme(absPath) {
		return a, nil
	}
	if absHasAuthority != baseHasAuthority || absAuthority != baseAuthority ||
		// The resolution algorithm does not handle empty paths.
		absPath == "" && (basePath != "" || baseHasQuery) ||
		// Confusion with authority.
		strings.HasPrefix(absPath, "//") {
		return Ref{
			iri: a.iri[a.pos.schemeEnd:],
			pos: positions{
				schemeEnd:    0,
				authorityEnd: a.pos.authorityEnd - a.pos.schemeEnd,
				pathEnd:      a.pos.pathEnd - a.pos.schemeEnd,
				queryEnd:     a.pos.queryEnd - a.pos.schemeEnd,
			},
		}, nil
	}
	if absPath != basePath || !absHasQuery && baseHasQuery {
		shared := sharedPrefixLen(absPath, basePath)
		// Back off to just after the last "/".
		if n := strings.LastIndexByte(absPath[:shared], '/'); n >= 0 {
			shared = n + 1
		} else {
			shared = 0
		}
		switch {
		case strings.HasPrefix(absPath[shared:], "/") ||
			strings.Contains(basePath[shared:], "/") ||
			strings.Contains(absPath[shared:], ":"):
			// Output the full path, because there is a / or an empty end.
			if !strings.HasPrefix(absPath, "/") && basePath != "" {
				// The path does not start with /, so it can't be read as
				// absolute: output the full IRI.
				return a, nil
			}
			return Ref{
				iri: a.iri[a.pos.authorityEnd:],
				pos: positions{
					pathEnd:  a.pos.pathEnd - a.pos.authorityEnd,
					queryEnd: a.pos.queryEnd - a.pos.authorityEnd,
				},
			}, nil
		case absPath[shared:] == "":
			// Use ".".
			return Ref{
				iri: "." + a.iri[a.pos.authorityEnd+shared:],
				pos: positions{
					pathEnd:  a.pos.pathEnd - a.pos.authorityEnd - shared + 1,
					queryEnd: a.pos.queryEnd - a.pos.authorityEnd - shared + 1,
				},
			}, nil
		default:
			// Just override the last segment.
			return Ref{
				iri: a.iri[a.pos.authorityEnd+shared:],
				pos: positions{
					pathEnd:  a.pos.pathEnd - a.pos.authorityEnd - shared,
					queryEnd: a.pos.queryEnd - a.pos.authorityEnd - shared,
				},
			}, nil
		}
	}
	if absHasQuery != baseHasQuery || absQuery != baseQuery {
		return Ref{
			iri: a.iri[a.pos.pathEnd:],
			pos: positions{queryEnd: a.pos.queryEnd - a.pos.pathEnd},
		}, nil
	}
	return Ref{iri: a.iri[a.pos.queryEnd:]}, nil
}

// mightBeScheme reports whether a relative path would be misread as having
// a scheme: it has a ":" before any "/".
func mightBeScheme(path string) bool {
	i := strings.IndexByte(path, ':')
	return i >= 0 && !strings.Contains(path[:i], "/")
}

// sharedPrefixLen returns the byte length of the longest common prefix of a
// and b, counted in whole characters.
func sharedPrefixLen(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) {
		ra, sa := decodeRune(a[n:])
		rb, sb := decodeRune(b[n:])
		if ra != rb || sa != sb {
			break
		}
		n += sa
	}
	return n
}
