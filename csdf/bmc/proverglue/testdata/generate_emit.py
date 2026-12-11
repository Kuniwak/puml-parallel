"""Writes emit.jsonl, the requests of one session of emit the reference
glue, csdfglue-PROVER-noprover (csdf/bmc/proverglue), answers, and a glue
listing emit among the services it provides is held to: the counter's
model, and the shapes refused by name.

    python3 csdf/bmc/proverglue/testdata/generate_emit.py isabelle
    python3 csdf/bmc/proverglue/testdata/generate_emit.py lean

It runs from the repository root, csdfpromote and the reference glue on
PATH; the requests go to the testdata of the glue of PROVER, the answers
are the test's.
"""
import json
import os
import subprocess
import sys

PROVER = sys.argv[1]
GLUE = {"isabelle": "isabelleglue", "lean": "leanglue"}[PROVER]
DIR = os.path.join("csdf", "bmc", GLUE, "testdata", "emit")


def diagram(name):
    """The diagram JSON of DIR/name.puml, read by the reference glue."""
    out = subprocess.run(["csdfpromote", "-format", "json", "-evaluator", PROVER + "=csdfglue-" + PROVER + "-noprover", os.path.join(DIR, name + ".puml")],
                         check=True, capture_output=True, text=True).stdout
    return json.loads(out)


COUNTER = diagram("counter")
CHECKS = {"csdf-checks": 2, "types": {"Count": "CountValues"}, "environment": {"Allowed $_0": True}}


def emit(d, checks):
    return {"op": "emit", "diagram": d, "checks": checks}


def without(d, key):
    return {k: v for k, v in d.items() if k != key}


requests = [
    {"op": "hello", "protocol": 3},
    emit(COUNTER, CHECKS),
    # a type the checks data does not give
    emit(COUNTER, without(CHECKS, "types") | {"types": {}}),
    # a ghost, which #643 makes a monitor
    emit(COUNTER, CHECKS | {"ghosts": [{"name": "steps", "initial": "Zero", "updates": {"tau": "AddStep"}}]}),
    # a diagram of another language
    emit(COUNTER | {"language": {"name": "go", "version": "2"}}, CHECKS),
    # a builtin
    emit(COUNTER | {"init_post": [{"kind": "builtin", "op": "empty", "args": [{"kind": "free", "name": "n", "primed": True}]}]}, CHECKS),
    # the post mode next-state-func
    emit(COUNTER | {"post_mode": "next-state-func"}, CHECKS),
]
with open(os.path.join(DIR, "emit.jsonl"), "w") as f:
    for r in requests:
        f.write(json.dumps(r, ensure_ascii=False) + "\n")
