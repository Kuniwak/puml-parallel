"""A proof glue for tests (docs/GLUE_CAPABILITIES.md, Proving with atoms).

Run as `python3 proof_glue.py LANGUAGE`. It answers define: an atom by its
text with each hole replaced by the name in params of the argument it reads,
a type by True, and a function by null, which keeps the constant; and it
answers defs with a theory of LANGUAGE importing the base theory, DEFS says
which. A request
whose target is not LANGUAGE is answered with an error.
"""
import json
import sys

DEFS = {
    "isabelle": {"Test_Defs.thy": "theory Test_Defs imports Csdf_Value begin\nend\n"},
    "lean": {"TestDefs.lean": "import CsdfValue\n"},
}


def define(language, request):
    target = request.get("target")
    if target is not None and target != language:
        return {"error": f"this glue reads {language}, not {target}"}
    params = request["params"]
    if "atom" in request:
        atom = request["atom"]
        text = atom["text"][0]
        for hole, piece in zip(atom["holes"], atom["text"][1:]):
            text += params[hole] + piece
        return {"definition": text}
    if "type" in request:
        return {"definition": "True"}
    return {"definition": None}


def main():
    language = sys.argv[1]
    for line in sys.stdin:
        request = json.loads(line)
        if request["op"] == "hello":
            answer = {"language": language, "protocol": 3, "provides": ["proof"]}
        elif request["op"] == "defs":
            answer = {"files": DEFS[language]}
        elif request["op"] == "define":
            answer = define(language, request)
        else:
            answer = {"error": f"unknown request {request['op']}"}
        print(json.dumps(answer), flush=True)


main()
