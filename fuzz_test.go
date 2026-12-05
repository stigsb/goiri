package iri

import (
	"strings"
	"testing"
)

func fuzzSeeds(f *testing.F) {
	for _, s := range upstreamRelativeParsing {
		f.Add("http://a/b/c/d;p?q", s)
	}
	for _, c := range upstreamResolve {
		f.Add(c[1], c[0])
	}
}

// FuzzResolve checks properties that must hold for any input:
//   - nothing panics, checked or unchecked;
//   - when checked resolution succeeds, unchecked gives the same IRI;
//   - a resolved IRI parses back to the same string and components;
//   - relativizing it against the base and resolving again round-trips.
func FuzzResolve(f *testing.F) {
	fuzzSeeds(f)
	f.Fuzz(func(t *testing.T, baseStr, s string) {
		ParseRefUnchecked(s)
		ParseUnchecked(baseStr).ResolveUnchecked(s)
		ParseRefUnchecked(baseStr).AppendResolveUnchecked(nil, s)

		base, err := Parse(baseStr)
		if err != nil {
			return
		}
		r, err := base.Resolve(s)
		if err != nil {
			return
		}
		if u := base.ResolveUnchecked(s); u.String() != r.String() {
			t.Fatalf("unchecked %q, checked %q", u, r)
		}
		again, err := Parse(r.String())
		if err != nil {
			t.Fatalf("resolved %q does not parse: %v", r, err)
		}
		sameComponents(t, "reparse", again.Ref(), r.Ref())

		rel, err := base.Relativize(r)
		if err != nil {
			if !strings.Contains(r.Path(), ".") {
				t.Fatalf("Relativize(%q) against %q: %v", r, base, err)
			}
			return
		}
		back, err := base.Resolve(rel.String())
		if err != nil || back.String() != r.String() {
			t.Fatalf("relativized %q against %q to %q, which resolves to %q (%v)", r, base, rel, back, err)
		}
	})
}
