"""Writes emit.jsonl, the requests of one session of emit the reference
glue, csdfglue-PROVER-noprover (csdf/glue/noprover), answers, and a glue
listing emit among the services it provides is held to: the counter's
model, and the shapes refused by name.

    python3 csdf/glue/noprover/testdata/generate_emit.py isabelle
    python3 csdf/glue/noprover/testdata/generate_emit.py lean

It runs from the repository root, csdfpromote and the reference glue on
PATH; the requests go to the testdata of the glue of PROVER, the answers
are the test's.
"""
import json
import os
import subprocess
import sys

PROVER = sys.argv[1]
GLUE = {"isabelle": "isabelle", "lean": "lean"}[PROVER]
DIR = os.path.join("csdf", "glue", GLUE, "testdata", "emit")


def diagram(name):
    """The diagram JSON of DIR/name.puml, read by the reference glue."""
    out = subprocess.run(["csdfpromote", "-format", "json", "-evaluator", PROVER + "=csdfglue-" + PROVER + "-noprover", os.path.join(DIR, name + ".puml")],
                         check=True, capture_output=True, text=True).stdout
    return json.loads(out)


COUNTER = diagram("counter")
CHECKS = {"csdf-checks": 2, "types": {"Count": "CountValues"}, "environment": {"Allowed $_0": True}}


def emit(d, checks):
    return {"op": "emit", "diagram": d, "checks": checks}


def free(name, primed=False):
    return {"kind": "free", "name": name, "primed": primed}


def atom(pieces, holes, args):
    """An atom of the diagram JSON: its pieces, each hole the index of the
    term in args it reads."""
    return {"kind": "atom", "pieces": pieces, "holes": holes, "args": args, "text": pieces,
            "primed": [a.get("primed", False) for a in args],
            "function": "".join(p + ("$_" + str(h) if i < len(holes) else "") for i, (p, h) in enumerate(zip(pieces, holes + [None])))}


# out!n sends n, and Same reads it twice
OUT = {"src": "a", "dst": "a", "channel": "out", "fields": [{"dir": "!", "name": "n"}], "label": "out!n",
       "guard": [atom(["Same ", " ", ""], [0, 0], [free("n")])], "post": [atom(["", " = ", ""], [0, 1], [free("n", True), free("n")])],
       "drawn": COUNTER["edges"][0]["drawn"]}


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
    # a field sent, and an atom reading one variable twice
    emit(COUNTER | {"edges": COUNTER["edges"] + [OUT], "channels": COUNTER["channels"] | {"out": ["Count"]}}, CHECKS),
    # a map type
    emit(COUNTER | {"vars": {s: [{"name": "n", "type": "Count ⇸ Count"}] for s in COUNTER["vars"]}}, CHECKS),
    # an ∃
    emit(COUNTER | {"init_post": [{"kind": "exists", "type": "Count", "body": COUNTER["init_post"]}]}, CHECKS),
    # any_value
    emit(COUNTER | {"init_post": [{"kind": "any_value", "var": free("n", True), "type": "Count"}]}, CHECKS),
    # a term not a free variable
    emit(COUNTER | {"init_post": [atom(["", " = 3"], [0], [{"kind": "lit", "value": 3}])]}, CHECKS),
    # an assume note
    emit(COUNTER | {"assumes": [{"id": "A1", "text": "the environment is fair"}]}, CHECKS),
    # no end edge: the ends bind no state
    emit(COUNTER | {"ends": []}, CHECKS),
    # the model of the Spec of a refinement, in its theory
    emit(COUNTER, CHECKS) | {"theory": "Csdf_Spec"},
    # a theory of no model
    emit(COUNTER, CHECKS) | {"theory": "Csdf_Other"},
]
with open(os.path.join(DIR, "emit.jsonl"), "w") as f:
    for r in requests:
        f.write(json.dumps(r, ensure_ascii=False) + "\n")
