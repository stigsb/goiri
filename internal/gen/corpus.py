#!/usr/bin/env python3
"""Write the differential-test requests for tools/oracle as JSON lines.

Usage: corpus.py path/to/oxiri-0.2.11/tests/lib.rs > requests.jsonl

Inputs are every string in upstream's test tables plus a fixed, seeded set of
generated strings built from IRI-ish fragments. Requests:
- parse every input,
- resolve every input against each base from upstream's resolve table
  (all valid absolute IRIs),
- relativize every pair of absolute IRIs from upstream's parsing and
  relativize tables.
"""
import json
import os
import random
import sys

sys.path.insert(0, os.path.dirname(__file__))
import upstream_tests as up  # noqa: E402

FRAGMENTS = [
    "http:", "x:", "urn:", "//", "/", ".", "..", "./", "../", "?", "#", ":", "@",
    "[", "]", "::1", "[::1]", "[v1.x]", "[1.2.3.4]", "%41", "%", "%g", "a", "b",
    "é", "", "\U000f0000", "�", " ", "~", "1", "80", "//a", "a:b",
    "C:", ";p", "=", "+",
]


def tables(path):
    src = open(path, encoding="utf-8").read()
    out = {}
    import re
    for fn, (name, arity) in up.TABLES.items():
        m = re.search(r"fn %s\(\) \{.*?let examples = \[" % re.escape(fn), src, re.S)
        body = src[m.end():up.array_end(src, m.end())]
        items, cur = [], None
        for t in up.tokens(body):
            if t == "(":
                cur = []
            elif t == ")":
                items.append(cur)
                cur = None
            elif cur is not None:
                cur.append(t)
            else:
                items.append([t])
        out[fn] = items
    return out


def main():
    t = tables(sys.argv[1])
    inputs = []
    for items in t.values():
        for item in items:
            inputs.extend(item)
    rng = random.Random(20261205)
    for _ in range(1500):
        inputs.append("".join(rng.choice(FRAGMENTS) for _ in range(rng.randint(1, 7))))
    inputs = list(dict.fromkeys(inputs))  # dedupe, keep order

    bases = list(dict.fromkeys(c[1] for c in t["test_resolve_relative_iri"]))

    absolutes = [c[0] for c in t["test_parsing"]]
    absolutes += [c[0] for c in t["test_relativize_iri"]] + [c[1] for c in t["test_relativize_iri"]]
    absolutes += [c[0] for c in t["test_relativize_iri_fails"]]
    absolutes = list(dict.fromkeys(absolutes))

    w = sys.stdout
    for s in inputs:
        w.write(json.dumps({"op": "parse", "in": s}) + "\n")
    for b in bases:
        for s in inputs:
            w.write(json.dumps({"op": "resolve", "base": b, "in": s}) + "\n")
    for b in absolutes:
        for s in absolutes:
            w.write(json.dumps({"op": "relativize", "base": b, "in": s}) + "\n")
    print(f"{len(inputs)} inputs, {len(bases)} bases, {len(absolutes)} absolutes", file=sys.stderr)


if __name__ == "__main__":
    main()
