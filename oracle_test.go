package iri

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// TestOracle checks goiri against oxiri 0.2.11 itself: testdata/oracle.jsonl.gz
// holds oxiri's results for parsing, resolving and relativizing a corpus of
// upstream and generated inputs (see internal/gen/corpus.py and
// tools/oracle). Regenerate with tools/oracle/gen-golden.sh.
func TestOracle(t *testing.T) {
	f, err := os.Open("testdata/oracle.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(zr)
	sc.Buffer(nil, 1<<20)

	type result struct {
		Op        string `json:"op"`
		Base      string `json:"base"`
		In        string `json:"in"`
		Ref       []*string
		IRI       *bool `json:"iri"`
		Unchecked []*string
		Checked   []*string
		Out       []*string
	}
	bases := map[string]IRI{}
	lines, failures := 0, 0
	fail := func(want result, format string, args ...any) {
		failures++
		if failures <= 30 {
			t.Errorf("%s base=%q in=%q: "+format, append([]any{want.Op, want.Base, want.In}, args...)...)
		}
	}
	for sc.Scan() {
		lines++
		var want result
		if err := json.Unmarshal(sc.Bytes(), &want); err != nil {
			t.Fatal(err)
		}
		var base IRI
		if want.Base != "" {
			var ok bool
			if base, ok = bases[want.Base]; !ok {
				if base, err = Parse(want.Base); err != nil {
					t.Fatalf("base %q: %v", want.Base, err)
				}
				bases[want.Base] = base
			}
		}
		switch want.Op {
		case "parse":
			r, err := ParseRef(want.In)
			if got := partsOrNil(r, err); !reflect.DeepEqual(got, want.Ref) {
				fail(want, "ParseRef = %s, want %s", show(got), show(want.Ref))
			}
			_, err = Parse(want.In)
			if (err == nil) != *want.IRI {
				fail(want, "Parse accepted = %v, want %v", err == nil, *want.IRI)
			}
			if got := parts(ParseRefUnchecked(want.In)); !reflect.DeepEqual(got, want.Unchecked) {
				fail(want, "ParseRefUnchecked = %s, want %s", show(got), show(want.Unchecked))
			}
		case "resolve":
			r, err := base.Resolve(want.In)
			if got := partsOrNil(r.Ref(), err); !reflect.DeepEqual(got, want.Checked) {
				fail(want, "Resolve = %s, want %s", show(got), show(want.Checked))
			}
			if got := parts(base.ResolveUnchecked(want.In).Ref()); !reflect.DeepEqual(got, want.Unchecked) {
				fail(want, "ResolveUnchecked = %s, want %s", show(got), show(want.Unchecked))
			}
		case "relativize":
			abs, err := Parse(want.In)
			if err != nil {
				t.Fatalf("absolute %q: %v", want.In, err)
			}
			r, err := base.Relativize(abs)
			if got := partsOrNil(r, err); !reflect.DeepEqual(got, want.Out) {
				fail(want, "Relativize = %s, want %s", show(got), show(want.Out))
			}
		default:
			t.Fatalf("unknown op %q", want.Op)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if lines == 0 {
		t.Fatal("empty oracle file")
	}
	if failures > 0 {
		t.Errorf("%d of %d oracle results differ", failures, lines)
	}
	t.Logf("checked %d oracle results", lines)
}

// parts mirrors the oracle's [iri, scheme, authority, path, query, fragment].
func parts(r Ref) []*string {
	opt := func(s string, ok bool) *string {
		if !ok {
			return nil
		}
		return &s
	}
	iri, path := r.String(), r.Path()
	return []*string{
		&iri,
		opt(r.Scheme()),
		opt(r.Authority()),
		&path,
		opt(r.Query()),
		opt(r.Fragment()),
	}
}

func partsOrNil(r Ref, err error) []*string {
	if err != nil {
		return nil
	}
	return parts(r)
}

func show(p []*string) string {
	if p == nil {
		return "error"
	}
	b, _ := json.Marshal(p)
	return string(b)
}
