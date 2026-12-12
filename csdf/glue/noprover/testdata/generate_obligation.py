"""Writes obligation.jsonl, the requests of one session of obligation the
reference glue, csdfglue-PROVER-noprover (csdf/glue/noprover), answers, and
a proof glue is held to: the counter's invariant, deadlock freedom and
livelock freedom, its refinement of itself in each mode, and what is
refused.

    python3 csdf/glue/noprover/testdata/generate_obligation.py isabelle
    python3 csdf/glue/noprover/testdata/generate_obligation.py lean

It runs from the repository root, csdfpromote and the reference glue on
PATH; the diagram is the counter of the glue's emit cases, the requests go
to the testdata of the glue of PROVER, the answers are the test's.
"""
import json
import os
import subprocess
import sys

PROVER = sys.argv[1]
EMIT = os.path.join("csdf", "glue", PROVER, "testdata", "emit")
DIR = os.path.join("csdf", "glue", PROVER, "testdata", "obligation")

COUNTER = json.loads(subprocess.run(
    ["csdfpromote", "-format", "json", "-evaluator", PROVER + "=csdfglue-" + PROVER + "-noprover", os.path.join(EMIT, "counter.puml")],
    check=True, capture_output=True, text=True).stdout)
CHECKS = {"csdf-checks": 2, "types": {"Count": "CountValues"}, "environment": {"Allowed $_0": True},
          "invariants": [{"name": "bounded", "holds": "Bounded"}]}


def obligation(kind, diagrams, checks=CHECKS):
    return {"op": "obligation", "kind": kind, "diagrams": diagrams, "checks": checks}


def refinement(mode, diagrams=(COUNTER, COUNTER)):
    return obligation("refinement", list(diagrams)) | {"mode": mode}


requests = [
    {"op": "hello", "protocol": 3},
    obligation("invariant", [COUNTER]),
    obligation("deadlock-free", [COUNTER]),
    obligation("livelock-free", [COUNTER]),
    # no invariant to state
    obligation("invariant", [COUNTER], {k: v for k, v in CHECKS.items() if k != "invariants"}),
    # a kind of no obligation
    obligation("fairness", [COUNTER]),
    # two diagrams of a kind stated over one
    obligation("deadlock-free", [COUNTER, COUNTER]),
    # a shape emit refuses
    obligation("livelock-free", [COUNTER | {"post_mode": "next-state-func"}]),
    # a refinement in each mode, the counter refining itself
    refinement("trace"),
    refinement("stable-failure"),
    refinement("failures-divergence"),
    # a refinement of no mode, and of another
    obligation("refinement", [COUNTER, COUNTER]),
    refinement("divergence"),
    # a refinement of one diagram
    refinement("trace", [COUNTER]),
]
with open(os.path.join(DIR, "obligation.jsonl"), "w") as f:
    for r in requests:
        f.write(json.dumps(r, ensure_ascii=False) + "\n")
