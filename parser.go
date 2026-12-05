package iri

import (
	"bytes"
	"net/netip"
	"strings"
	"unicode/utf8"
)

// output is where the parser writes the resolved IRI. Port of oxiri's
// OutputBuffer: when buf is nil it only counts bytes (VoidOutputBuffer),
// which is all plain parsing needs, since the output then equals the input.
type output struct {
	buf *[]byte
	n   int
}

func (o *output) pushByte(b byte) {
	if o.buf != nil {
		*o.buf = append(*o.buf, b)
	}
	o.n++
}

func (o *output) pushString(s string) {
	if o.buf != nil {
		*o.buf = append(*o.buf, s...)
	}
	o.n += len(s)
}

func (o *output) clear() { o.truncate(0) }

func (o *output) truncate(n int) {
	if o.buf != nil {
		*o.buf = (*o.buf)[:n]
	}
	o.n = n
}

func (o *output) len() int { return o.n }

// from returns the output from byte offset i on. It is empty when only
// counting, as upstream's as_str. It is only read where a base IRI is
// present, and then there is always a real buffer.
func (o *output) from(i int) []byte {
	if o.buf == nil {
		return nil
	}
	return (*o.buf)[i:]
}

// parser is a port of oxiri's IriParser. Upstream's const generic UNCHECKED
// becomes the unchecked field, and REMOVE_DOT_SEGMENTS becomes a parameter.
//
// divergence: Rust strings are always valid UTF-8, Go strings need not be.
// An invalid byte decodes as utf8.RuneError with size 1. That rune is not an
// allowed IRI character, so checked parsing rejects it. Unchecked parsing
// copies the original bytes, never the replacement character, so offsets in
// the output still line up with the input.
type parser struct {
	iri            string
	base           *Ref
	pos            int    // input position, in bytes
	cur            string // bytes of the character next() last returned
	out            output
	op             positions // output positions
	inputSchemeEnd int
	unchecked      bool
}

func parse(iri string, base *Ref, buf *[]byte, unchecked bool) (positions, error) {
	p := parser{iri: iri, base: base, out: output{buf: buf}, unchecked: unchecked}
	if err := p.parseSchemeStart(); err != nil {
		return positions{}, err
	}
	return p.op, nil
}

const eof rune = -1

// next consumes and returns the next character, or eof.
func (p *parser) next() rune {
	if p.pos >= len(p.iri) {
		p.cur = ""
		return eof
	}
	r, size := decodeRune(p.iri[p.pos:])
	p.cur = p.iri[p.pos : p.pos+size]
	p.pos += size
	return r
}

// front returns the next character without consuming it, or eof.
func (p *parser) front() rune {
	if p.pos >= len(p.iri) {
		return eof
	}
	r, _ := decodeRune(p.iri[p.pos:])
	return r
}

func (p *parser) startsWith(b byte) bool {
	return p.pos < len(p.iri) && p.iri[p.pos] == b
}

// pushCur writes the character next() last returned, as its original bytes.
func (p *parser) pushCur() { p.out.pushString(p.cur) }

func decodeRune(s string) (rune, int) {
	if s[0] < utf8.RuneSelf {
		return rune(s[0]), 1
	}
	return utf8.DecodeRuneInString(s)
}

func isASCIIAlpha(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isASCIIDigit(c rune) bool { return c >= '0' && c <= '9' }
func isASCIIHexDigit(c rune) bool {
	return isASCIIDigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func (p *parser) parseSchemeStart() error {
	switch c := p.front(); {
	case c == ':':
		if p.unchecked {
			return p.parseScheme()
		}
		return &ParseError{kind: errNoScheme}
	case isASCIIAlpha(c):
		return p.parseScheme()
	default:
		return p.parseRelative()
	}
}

func (p *parser) parseScheme() error {
	for {
		c := p.next()
		switch {
		case isASCIIAlpha(c) || isASCIIDigit(c) || c == '+' || c == '-' || c == '.':
			p.pushCur()
		case c == ':':
			p.out.pushByte(':')
			p.op.schemeEnd = p.out.len()
			p.inputSchemeEnd = p.pos
			if p.startsWith('/') {
				p.next()
				p.out.pushByte('/')
				return p.parsePathOrAuthority()
			}
			p.op.authorityEnd = p.out.len()
			return p.parsePath(false)
		default:
			// Not a scheme after all: start again as a relative reference.
			p.pos = 0
			p.out.clear()
			return p.parseRelative()
		}
	}
}

func (p *parser) parsePathOrAuthority() error {
	if p.startsWith('/') {
		p.next()
		p.out.pushByte('/')
		return p.parseAuthority()
	}
	p.op.authorityEnd = p.out.len() - 1
	return p.parsePath(false)
}

func (p *parser) parseRelative() error {
	if p.base == nil {
		p.op.schemeEnd = 0
		p.inputSchemeEnd = 0
		if p.startsWith('/') {
			p.next()
			p.out.pushByte('/')
			return p.parsePathOrAuthority()
		}
		p.op.authorityEnd = 0
		return p.parseRelativePath(false)
	}
	base := p.base
	switch p.front() {
	case eof:
		p.out.pushString(base.iri[:base.pos.queryEnd])
		p.op = base.pos
		return nil
	case '/':
		p.next()
		return p.parseRelativeSlash(base)
	case '?':
		p.next()
		p.out.pushString(base.iri[:base.pos.pathEnd])
		p.out.pushByte('?')
		p.op.schemeEnd = base.pos.schemeEnd
		p.op.authorityEnd = base.pos.authorityEnd
		p.op.pathEnd = base.pos.pathEnd
		return p.parseQuery()
	case '#':
		p.next()
		p.out.pushString(base.iri[:base.pos.queryEnd])
		p.op = base.pos
		p.out.pushByte('#')
		return p.parseFragment()
	default:
		p.out.pushString(base.iri[:base.pos.pathEnd])
		p.op.schemeEnd = base.pos.schemeEnd
		p.op.authorityEnd = base.pos.authorityEnd
		p.op.pathEnd = base.pos.pathEnd
		p.removeLastSegment()
		return p.parseRelativePath(true)
	}
}

func (p *parser) parseRelativePath(removeDotSegments bool) error {
	for {
		c := p.front()
		if c == eof || c == '/' || c == '?' || c == '#' {
			break
		}
		p.next()
		if err := p.readURLCodepointOrEchar(c, func(c rune) bool {
			return isIunreservedOrSubDelims(c) || c == '@'
		}); err != nil {
			return err
		}
	}
	return p.parsePath(removeDotSegments)
}

func (p *parser) parseRelativeSlash(base *Ref) error {
	if p.startsWith('/') {
		p.next()
		p.out.pushString(base.iri[:base.pos.schemeEnd])
		p.op.schemeEnd = base.pos.schemeEnd
		p.out.pushString("//")
		return p.parseAuthority()
	}
	p.out.pushString(base.iri[:base.pos.authorityEnd])
	p.out.pushByte('/')
	p.op.schemeEnd = base.pos.schemeEnd
	p.op.authorityEnd = base.pos.authorityEnd
	return p.parsePath(true)
}

func (p *parser) parseAuthority() error {
	// "@" is not allowed in IRI authorities, so there is no ambiguity.
	for {
		c := p.next()
		switch c {
		case '@':
			p.out.pushByte('@')
			return p.parseHost()
		case eof, '[', '/', '?', '#':
			// No userinfo: start again at the host.
			p.pos = p.inputSchemeEnd + 2
			p.out.truncate(p.op.schemeEnd + 2)
			return p.parseHost()
		default:
			if err := p.readURLCodepointOrEchar(c, func(c rune) bool {
				return isIunreservedOrSubDelims(c) || c == ':'
			}); err != nil {
				return err
			}
		}
	}
}

func (p *parser) parseHost() error {
	if !p.startsWith('[') {
		// Other host
		for {
			c := p.next()
			switch c {
			case ':':
				p.out.pushByte(':')
				return p.parsePort()
			case eof, '/', '?', '#':
				p.op.authorityEnd = p.out.len()
				return p.parsePathStart(c)
			default:
				if err := p.readURLCodepointOrEchar(c, isIunreservedOrSubDelims); err != nil {
					return err
				}
			}
		}
	}

	// IP literal
	start := p.pos
	for {
		c := p.next()
		if c == eof {
			break
		}
		p.pushCur()
		if c != ']' {
			continue
		}
		ip := p.iri[start+1 : p.pos-1]
		if !p.unchecked {
			if strings.HasPrefix(ip, "v") || strings.HasPrefix(ip, "V") {
				if err := validateIPvFuture(ip); err != nil {
					return err
				}
			} else if err := validateIPv6(ip); err != nil {
				return err
			}
		}
		c = p.next()
		switch c {
		case ':':
			p.out.pushByte(':')
			return p.parsePort()
		case eof, '/', '?', '#':
			p.op.authorityEnd = p.out.len()
			return p.parsePathStart(c)
		default:
			if p.unchecked {
				p.pushCur()
				continue
			}
			return &ParseError{kind: errInvalidHostCharacter, char: c}
		}
	}
	if p.unchecked {
		// Accept an unfinished IP literal.
		p.op.authorityEnd = p.out.len()
		return p.parsePathStart(eof)
	}
	return &ParseError{kind: errInvalidHostCharacter, char: '['}
}

// validateIPv6 checks ip the way Rust's Ipv6Addr::from_str does.
//
// divergence: oxiri uses Rust's standard IPv6 parser. netip accepts more
// (IPv4 addresses, and zones after "%"), so those are rejected here first.
func validateIPv6(ip string) error {
	addr, err := netip.ParseAddr(ip)
	if err == nil && (!addr.Is6() || addr.Zone() != "" || strings.ContainsRune(ip, '%')) {
		err = errNotIPv6
	}
	if err != nil {
		return &ParseError{kind: errInvalidHostIP, ip: err}
	}
	return nil
}

func (p *parser) parsePort() error {
	for {
		c := p.next()
		switch c {
		case '/', '?', '#', eof:
			p.op.authorityEnd = p.out.len()
			return p.parsePathStart(c)
		default:
			if !p.unchecked && !isASCIIDigit(c) {
				return &ParseError{kind: errInvalidPortCharacter, char: c}
			}
			p.pushCur()
		}
	}
}

// parsePathStart continues after the authority. c is the character that
// ended the authority, already consumed, or eof.
func (p *parser) parsePathStart(c rune) error {
	switch c {
	case eof:
		p.op.pathEnd = p.out.len()
		p.op.queryEnd = p.out.len()
		return nil
	case '?':
		p.op.pathEnd = p.out.len()
		p.out.pushByte('?')
		return p.parseQuery()
	case '#':
		p.op.pathEnd = p.out.len()
		p.op.queryEnd = p.out.len()
		p.out.pushByte('#')
		return p.parseFragment()
	case '/':
		p.out.pushByte('/')
		return p.parsePath(false)
	default:
		if err := p.readURLCodepointOrEchar(c, isPathChar); err != nil {
			return err
		}
		return p.parsePath(false)
	}
}

func isPathChar(c rune) bool { return isIunreservedOrSubDelims(c) || c == ':' || c == '@' }

func (p *parser) parsePath(removeDotSegments bool) error {
	for {
		c := p.next()
		if c != eof && c != '/' && c != '?' && c != '#' {
			if err := p.readURLCodepointOrEchar(c, isPathChar); err != nil {
				return err
			}
			continue
		}
		if removeDotSegments {
			outputPath := p.out.from(p.op.authorityEnd)
			switch {
			case bytes.HasSuffix(outputPath, []byte("/..")):
				p.out.truncate(p.out.len() - 3)
				p.removeLastSegment()
			case bytes.HasSuffix(outputPath, []byte("/.")) || string(outputPath) == ".":
				p.out.truncate(p.out.len() - 1)
			case string(outputPath) == "..":
				p.out.truncate(p.out.len() - 2)
			case c == '/':
				p.out.pushByte('/')
				continue
			}
		} else if c == '/' {
			p.out.pushByte('/')
			continue
		}

		// After removing ./ and ../ the path may start with "//", which
		// would read as an authority.
		if removeDotSegments && !p.unchecked &&
			bytes.HasPrefix(p.out.from(p.op.authorityEnd), []byte("//")) &&
			p.op.authorityEnd == p.op.schemeEnd {
			return &ParseError{kind: errPathStartingWithTwoSlashes}
		}

		switch c {
		case '?':
			p.op.pathEnd = p.out.len()
			p.out.pushByte('?')
			return p.parseQuery()
		case '#':
			p.op.pathEnd = p.out.len()
			p.op.queryEnd = p.out.len()
			p.out.pushByte('#')
			return p.parseFragment()
		case eof:
			p.op.pathEnd = p.out.len()
			p.op.queryEnd = p.out.len()
			return nil
		}
		// c == '/' after a dot segment was removed: loop on.
	}
}

func (p *parser) parseQuery() error {
	for {
		c := p.next()
		if c == eof {
			break
		}
		if c == '#' {
			p.op.queryEnd = p.out.len()
			p.out.pushByte('#')
			return p.parseFragment()
		}
		if err := p.readURLCodepointOrEchar(c, func(c rune) bool {
			return isIunreservedOrSubDelims(c) || c == ':' || c == '@' || c == '/' || c == '?' ||
				c >= 0xE000 && c <= 0xF8FF ||
				c >= 0xF0000 && c <= 0xFFFFD ||
				c >= 0x100000 && c <= 0x10FFFD
		}); err != nil {
			return err
		}
	}
	p.op.queryEnd = p.out.len()
	return nil
}

func (p *parser) parseFragment() error {
	for {
		c := p.next()
		if c == eof {
			return nil
		}
		if err := p.readURLCodepointOrEchar(c, func(c rune) bool {
			return isIunreservedOrSubDelims(c) || c == ':' || c == '@' || c == '/' || c == '?'
		}); err != nil {
			return err
		}
	}
}

func (p *parser) removeLastSegment() {
	ae := p.op.authorityEnd
	if i := bytes.LastIndexByte(p.out.from(ae), '/'); i >= 0 {
		p.out.truncate(i + ae)
		p.out.pushByte('/')
		return
	}
	p.out.truncate(ae)
	if ae > p.op.schemeEnd {
		p.out.pushByte('/')
	}
}

// readURLCodepointOrEchar writes c, the character next() just returned, if
// valid allows it. A "%" must start a percent-encoding.
func (p *parser) readURLCodepointOrEchar(c rune, valid func(rune) bool) error {
	switch {
	case p.unchecked || valid(c):
		p.pushCur()
		return nil
	case c == '%':
		return p.readEchar()
	default:
		return &ParseError{kind: errInvalidIRICodePoint, char: c}
	}
}

func (p *parser) readEchar() error {
	c1 := p.next()
	c2 := p.next()
	if isASCIIHexDigit(c1) && isASCIIHexDigit(c2) {
		p.out.pushByte('%')
		p.out.pushByte(byte(c1))
		p.out.pushByte(byte(c2))
		return nil
	}
	return percentEncodingError('%', c1, c2)
}

// validateIPvFuture checks
//
//	IPvFuture = "v" 1*HEXDIG "." 1*( unreserved / sub-delims / ":" )
func validateIPvFuture(ip string) error {
	hostErr := func(c rune) error { return &ParseError{kind: errInvalidHostCharacter, char: c} }
	if ip == "" {
		return hostErr(']')
	}
	c, size := decodeRune(ip)
	if c != 'v' && c != 'V' {
		return hostErr(c)
	}
	rest := ip[size:]

	withAVersion := false
	for rest != "" {
		c, size := decodeRune(rest)
		rest = rest[size:]
		if c == '.' {
			break
		} else if isASCIIHexDigit(c) {
			withAVersion = true
		} else {
			return hostErr(c)
		}
	}
	if !withAVersion {
		if rest == "" {
			return hostErr(']')
		}
		c, _ := decodeRune(rest)
		return hostErr(c)
	}

	if rest == "" {
		return hostErr(']')
	}
	for rest != "" {
		c, size := decodeRune(rest)
		rest = rest[size:]
		if !isUnreservedOrSubDelims(c) && c != ':' {
			return hostErr(c)
		}
	}
	return nil
}

func isUnreservedOrSubDelims(c rune) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	switch c {
	case '!', '$', '&', '\'', '(', ')', '*', '+', ',', '-', '.', ';', '=', '_', '~':
		return true
	}
	return false
}

func isIunreservedOrSubDelims(c rune) bool {
	if c < 0x80 {
		return isUnreservedOrSubDelims(c)
	}
	switch {
	case c >= 0xA0 && c <= 0xD7FF,
		c >= 0xF900 && c <= 0xFDCF,
		c >= 0xFDF0 && c <= 0xFFEF:
		return true
	case c >= 0x10000 && c <= 0xEFFFD:
		// ucschar planes 1 to 14: each plane except 14 is allowed up to
		// xFFFD; plane 14 only from xE1000.
		if c&0xFFFF > 0xFFFD {
			return false
		}
		return c < 0xE0000 || c >= 0xE1000
	}
	return false
}
