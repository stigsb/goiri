//! Reads JSON lines describing operations on stdin and writes oxiri's
//! results as JSON lines on stdout, one per input line.
//!
//! {"op":"parse","in":S}
//!     ref:       checked IriRef::parse, as parts or null
//!     iri:       whether Iri::parse accepts S
//!     unchecked: IriRef::parse_unchecked, as parts
//! {"op":"resolve","base":B,"in":S}   (B must be a valid absolute IRI)
//!     checked:   Iri::resolve, as parts or null
//!     unchecked: Iri::resolve_unchecked, as parts
//! {"op":"relativize","base":B,"in":S}  (both valid absolute IRIs)
//!     out:       Iri::relativize, as parts or null
//!
//! Parts are [iri, scheme, authority, path, query, fragment], with null for
//! a missing component.

use oxiri::{Iri, IriRef};
use serde_json::{json, Value};
use std::io::{self, BufRead, Write};

fn parts<T: std::ops::Deref<Target = str>>(r: &IriRef<T>) -> Value {
    json!([
        r.as_str(),
        r.scheme(),
        r.authority(),
        r.path(),
        r.query(),
        r.fragment()
    ])
}

fn main() {
    let stdin = io::stdin();
    let mut out = io::BufWriter::new(io::stdout().lock());
    for line in stdin.lock().lines() {
        let line = line.unwrap();
        let req: Value = serde_json::from_str(&line).unwrap();
        let s = req["in"].as_str().unwrap();
        let mut res = req.clone();
        match req["op"].as_str().unwrap() {
            "parse" => {
                res["ref"] = IriRef::parse(s).map(|r| parts(&r)).unwrap_or(Value::Null);
                res["iri"] = json!(Iri::parse(s).is_ok());
                res["unchecked"] = parts(&IriRef::parse_unchecked(s));
            }
            "resolve" => {
                let base = Iri::parse(req["base"].as_str().unwrap()).unwrap();
                res["checked"] = base
                    .resolve(s)
                    .map(|r| parts(&IriRef::from(r)))
                    .unwrap_or(Value::Null);
                res["unchecked"] = parts(&IriRef::from(base.resolve_unchecked(s)));
            }
            "relativize" => {
                let base = Iri::parse(req["base"].as_str().unwrap()).unwrap();
                let abs = Iri::parse(s).unwrap();
                res["out"] = base
                    .relativize(&abs)
                    .map(|r| parts(&r))
                    .unwrap_or(Value::Null);
            }
            op => panic!("unknown op {op}"),
        }
        writeln!(out, "{res}").unwrap();
    }
}
