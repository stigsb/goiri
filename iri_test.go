package iri

import (
	"encoding/json"
	"errors"
	"testing"
)

// The tests below mirror oxiri 0.2.11's tests/lib.rs one for one. The
// tables come from upstream_cases_test.go, which is generated from that file.

type components struct {
	scheme, authority, path, query, fragment       string
	hasScheme, hasAuthority, hasQuery, hasFragment bool
}

func componentsOf(r Ref) components {
	var c components
	c.scheme, c.hasScheme = r.Scheme()
	c.authority, c.hasAuthority = r.Authority()
	c.path = r.Path()
	c.query, c.hasQuery = r.Query()
	c.fragment, c.hasFragment = r.Fragment()
	return c
}

func sameComponents(t *testing.T, what string, got, want Ref) {
	t.Helper()
	if g, w := componentsOf(got), componentsOf(want); g != w {
		t.Errorf("%s: components differ\n got %+v\nwant %+v", what, g, w)
	}
}

func TestParsing(t *testing.T) {
	for _, e := range upstreamParsing {
		unchecked := ParseUnchecked(e)
		if unchecked.String() != e {
			t.Errorf("ParseUnchecked(%q) = %q", e, unchecked)
		}
		got, err := Parse(e)
		if err != nil {
			t.Errorf("%v on IRI %q", err, e)
			continue
		}
		if got.String() != unchecked.String() {
			t.Errorf("Parse(%q) = %q, unchecked %q", e, got, unchecked)
		}
		sameComponents(t, e, unchecked.Ref(), got.Ref())
	}
}

func TestRelativeParsing(t *testing.T) {
	base, err := Parse("http://a/b/c/d;p?q")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range upstreamRelativeParsing {
		unchecked := ParseRefUnchecked(e)
		if unchecked.String() != e {
			t.Errorf("ParseRefUnchecked(%q) = %q", e, unchecked)
		}
		got, err := ParseRef(e)
		if err != nil {
			t.Errorf("%v on relative IRI %q", err, e)
			continue
		}
		if got.String() != unchecked.String() {
			t.Errorf("ParseRef(%q) = %q, unchecked %q", e, got, unchecked)
		}
		sameComponents(t, e, unchecked, got)

		resolved, err := base.Resolve(e)
		if err != nil {
			t.Errorf("%v on relative IRI %q", err, e)
			continue
		}
		if u := base.ResolveUnchecked(e); u.String() != resolved.String() {
			t.Errorf("resolving %q: unchecked %q, checked %q", e, u, resolved)
		}
	}
}

func TestWrongRelativeParsing(t *testing.T) {
	base, err := Parse("http://a/b/c/d;p?q")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range upstreamWrongRelativeParsing {
		if r, err := base.Resolve(e); err == nil {
			t.Errorf("%q is wrongly considered valid (resolved to %q)", e, r)
		}
	}
}

func TestWrongRelativeParsingOnScheme(t *testing.T) {
	base, err := Parse("x:")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range upstreamWrongRelativeParsingOnScheme {
		if r, err := base.Resolve(e); err == nil {
			t.Errorf("%q is wrongly considered valid (resolved to %q)", e, r)
		}
	}
}

func TestResolveRelativeIRI(t *testing.T) {
	for _, c := range upstreamResolve {
		relative, baseStr, outputStr := c[0], c[1], c[2]
		base, err := Parse(baseStr)
		if err != nil {
			t.Fatalf("base %q: %v", baseStr, err)
		}
		output, err := Parse(outputStr)
		if err != nil {
			t.Fatalf("output %q: %v", outputStr, err)
		}
		result, err := base.Resolve(relative)
		if err != nil {
			t.Errorf("Resolving of %q against %q failed with error: %v", relative, baseStr, err)
			continue
		}
		if result.String() != outputStr {
			t.Errorf("Resolving of %q against %q is wrong. Found %q and expecting %q", relative, baseStr, result, outputStr)
		}
		sameComponents(t, relative+" against "+baseStr, result.Ref(), output.Ref())
		if u := base.ResolveUnchecked(relative); u.String() != outputStr {
			t.Errorf("Lenient resolving of %q against %q is wrong. Found %q and expecting %q", relative, baseStr, u, outputStr)
		}
	}
}

func TestResolveRelativeIRIUnchecked(t *testing.T) {
	for _, c := range upstreamResolveUnchecked {
		relative, baseStr, output := c[0], c[1], c[2]
		result := ParseUnchecked(baseStr).ResolveUnchecked(relative)
		if result.String() != output {
			t.Errorf("Resolving of %q against %q is wrong. Found %q and expecting %q", relative, baseStr, result, output)
		}
	}
}

func TestRelativizeIRI(t *testing.T) {
	for _, c := range upstreamRelativize {
		original, err := Parse(c[0])
		if err != nil {
			t.Fatalf("original %q: %v", c[0], err)
		}
		base, err := Parse(c[1])
		if err != nil {
			t.Fatalf("base %q: %v", c[1], err)
		}
		output, err := ParseRef(c[2])
		if err != nil {
			t.Fatalf("output %q: %v", c[2], err)
		}
		actual, err := base.Relativize(original)
		if err != nil {
			t.Errorf("Relativizing %q against %q: %v", original, base, err)
			continue
		}
		if actual.String() != output.String() {
			t.Errorf("Relativizing %q against %q gives %q and not %q", original, base, actual, output)
		}
		sameComponents(t, "relativize "+c[0]+" against "+c[1], actual, output)
		resolved, err := base.Resolve(actual.String())
		if err != nil {
			t.Errorf("Resolving %q against %q: %v", actual, base, err)
		} else if resolved.String() != original.String() {
			t.Errorf("Resolving %q against %q gives %q and not %q", actual, base, resolved, original)
		}
	}
}

func TestRelativizeIRIFails(t *testing.T) {
	for _, c := range upstreamRelativizeFails {
		iri, err := Parse(c[0])
		if err != nil {
			t.Fatal(err)
		}
		base, err := Parse(c[1])
		if err != nil {
			t.Fatal(err)
		}
		if r, err := base.Relativize(iri); !errors.Is(err, ErrRelativize) {
			t.Errorf("Relativize %q against %q is not properly failing: got %q, %v", iri, base, r, err)
		}
	}
}

// Upstream's serde tests, as encoding.TextMarshaler/TextUnmarshaler.
func TestText(t *testing.T) {
	var r Ref
	if err := json.Unmarshal([]byte(`"//example.com"`), &r); err != nil || r.String() != "//example.com" {
		t.Errorf("unmarshal Ref: %q, %v", r, err)
	}
	if b, err := json.Marshal(r); err != nil || string(b) != `"//example.com"` {
		t.Errorf("marshal Ref: %s, %v", b, err)
	}
	if err := json.Unmarshal([]byte(`":"`), &r); err == nil || err.Error() != "No scheme found in an absolute IRI" {
		t.Errorf("unmarshal Ref \":\": %v", err)
	}

	var i IRI
	if err := json.Unmarshal([]byte(`"http://example.com"`), &i); err != nil || i.String() != "http://example.com" {
		t.Errorf("unmarshal IRI: %q, %v", i, err)
	}
	if b, err := json.Marshal(i); err != nil || string(b) != `"http://example.com"` {
		t.Errorf("marshal IRI: %s, %v", b, err)
	}
	for _, bad := range []string{`":"`, `"//example.com"`} {
		if err := json.Unmarshal([]byte(bad), &i); err == nil || err.Error() != "No scheme found in an absolute IRI" {
			t.Errorf("unmarshal IRI %s: %v", bad, err)
		}
	}
}

// Go-specific tests: behaviour upstream has no counterpart for.

func TestAppendResolveNonEmptyBuffer(t *testing.T) {
	base, err := ParseRef("//foo.com/bar/baz")
	if err != nil {
		t.Fatal(err)
	}
	dst, err := base.AppendResolve([]byte("prefix "), "bat#foo")
	if err != nil || string(dst) != "prefix //foo.com/bar/bat#foo" {
		t.Errorf("AppendResolve = %q, %v", dst, err)
	}
	dst, err = base.AppendResolve([]byte("keep"), "%zz")
	if err == nil || string(dst) != "keep" {
		t.Errorf("AppendResolve on error = %q, %v; want dst unchanged and an error", dst, err)
	}
	if dst := base.AppendResolveUnchecked(nil, "bat#foo"); string(dst) != "//foo.com/bar/bat#foo" {
		t.Errorf("AppendResolveUnchecked = %q", dst)
	}
}

func TestInvalidUTF8(t *testing.T) {
	for _, s := range []string{"http://a/\xff", "http://a/?\xff", "http://a/#\xff", "\xff", "http://\xff/"} {
		if _, err := ParseRef(s); err == nil {
			t.Errorf("ParseRef(%q) accepted invalid UTF-8", s)
		}
		// Unchecked parsing keeps the original bytes.
		if got := ParseRefUnchecked(s).String(); got != s {
			t.Errorf("ParseRefUnchecked(%q) = %q", s, got)
		}
	}
	base := ParseUnchecked("http://a/b")
	if got := base.ResolveUnchecked("c\xff").String(); got != "http://a/c\xff" {
		t.Errorf("ResolveUnchecked kept %q, want the original bytes", got)
	}
}

func TestIPv6RejectsWhatRustRejects(t *testing.T) {
	for _, s := range []string{
		"http://[1.2.3.4]/",        // IPv4, which netip would accept
		"http://[fe80::1%25eth0]/", // zone
		"http://[::1%eth0]/",
	} {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) accepted a host Rust's Ipv6Addr rejects", s)
		}
	}
	for _, s := range []string{"http://[::1]/", "http://[::ffff:1.2.3.4]/", "http://[1:2:3:4:5:6:7:8]:80/"} {
		if _, err := Parse(s); err != nil {
			t.Errorf("Parse(%q): %v", s, err)
		}
	}
}

func TestErrorMessages(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{":", "No scheme found in an absolute IRI"},
		{"http://a b/", "Invalid IRI code point ' '"},
		{"http://a:8b/", "Invalid character 'b'"},
		{"http://[::1]x/", "Invalid character 'x' in host"},
		{"http://[zz]/", "Invalid host IP (invalid IPv6 address syntax)"},
		{"http://a/%4", "Invalid IRI percent encoding '%4'"},
		{"http://a/%", "Invalid IRI percent encoding '%'"},
	} {
		_, err := ParseRef(c.in)
		if err == nil || err.Error() != c.want {
			t.Errorf("ParseRef(%q) error = %v, want %q", c.in, err, c.want)
		}
	}
	base, _ := Parse("x:")
	if _, err := base.Resolve(".///C:::"); err == nil || err.Error() != "An IRI path is not allowed to start with //" {
		t.Errorf("got %v", err)
	}
}

func TestZeroValues(t *testing.T) {
	var r Ref
	if r.String() != "" || r.IsAbsolute() || r.Path() != "" {
		t.Errorf("zero Ref = %q", r)
	}
	var i IRI
	if i.Scheme() != "" || i.String() != "" {
		t.Errorf("zero IRI = %q", i)
	}
}
