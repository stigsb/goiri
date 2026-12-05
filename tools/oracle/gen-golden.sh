#!/usr/bin/env bash
# Regenerate testdata/oracle.jsonl.gz: oxiri 0.2.11's results for the
# requests made by internal/gen/corpus.py. TestOracle checks goiri against it.
set -euo pipefail
cd "$(dirname "$0")/../.."
cargo build --quiet --release --manifest-path tools/oracle/Cargo.toml
lib=$(cargo metadata --format-version 1 --manifest-path tools/oracle/Cargo.toml \
  | python3 -c 'import json,sys; print([p for p in json.load(sys.stdin)["packages"] if p["name"]=="oxiri"][0]["manifest_path"])')
python3 internal/gen/corpus.py "$(dirname "$lib")/tests/lib.rs" \
  | tools/oracle/target/release/oracle | gzip -n -9 > testdata/oracle.jsonl.gz
echo "wrote $(zcat testdata/oracle.jsonl.gz | wc -l) results"
