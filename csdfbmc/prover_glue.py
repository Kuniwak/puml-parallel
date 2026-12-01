"""The reference proof glue (docs/GLUE_CAPABILITIES.md, Proving with atoms).

    python -m csdfbmc.prover_glue PROVER [DEFINITIONS]

or, to an obligation tool, -prover-module "csdfbmc.prover_glue PROVER
[DEFINITIONS]". PROVER is isabelle or lean, the language of the atoms and
of the definitions. It answers define: of an atom, the atom's text with
each hole replaced by the name in params of the argument it reads; of a
function or a type, the text the Python module DEFINITIONS (a path) maps
its name to in DEFINITIONS = {NAME: TEXT, ...}, each $_i in it replaced by
the name in params of argument i, or null when it maps none. It does not
check that a text is a term of the prover's language; the prover does.
"""
import importlib.util
import re
import sys

from csdfbmc.protocol import PROTOCOL, MalformedRequest, field

PROVERS = ("isabelle", "lean")
HOLE = re.compile(r"\$_(\d+)")


def load_definitions(path: str) -> dict[str, str]:
    """The DEFINITIONS of the Python module at path."""
    spec = importlib.util.spec_from_file_location("csdfbmc_prover_definitions", path)
    if spec is None or spec.loader is None:
        raise SystemExit(f"cannot load the definitions module {path!r}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    definitions = getattr(module, "DEFINITIONS", None)
    if not isinstance(definitions, dict):
        raise SystemExit(f"the definitions module {path!r} defines no DEFINITIONS dict")
    return definitions


def evaluator(args: list[str]):
    """The handler of the protocol's requests; args are the prover and,
    optionally, the path of the definitions module."""
    if not 1 <= len(args) <= 2 or args[0] not in PROVERS:
        raise SystemExit("usage: csdfbmc.prover_glue isabelle|lean [DEFINITIONS]")
    language = args[0]
    definitions = load_definitions(args[1]) if len(args) == 2 else {}

    def define(request: dict) -> dict:
        target = request.get("target")
        if target is not None and target != language:
            return {"error": f"this glue reads {language}, not {target}"}
        params = field(request, "params")
        if "atom" in request:
            atom = request["atom"]
            text = atom["text"][0]
            for hole, piece in zip(atom["holes"], atom["text"][1:]):
                text += params[hole] + piece
            return {"definition": text}
        name = request["function"] if "function" in request else field(request, "type")
        text = definitions.get(name)
        if text is None:
            return {"definition": None}
        return {"definition": HOLE.sub(lambda m: params[int(m.group(1))], text)}

    greeted: list[bool] = []

    def handle(request: dict) -> dict:
        op = request.get("op")
        try:
            if op == "hello":
                if request.get("protocol") != PROTOCOL:
                    return {"error": f"this glue speaks protocol {PROTOCOL}, not {request.get('protocol')!r}"}
                greeted[:] = [True]
                return {"language": language, "protocol": PROTOCOL, "provides": ["proof"]}
            if not greeted:
                return {"error": "say hello first: the protocol is agreed on by hello"}
            if op == "define":
                return define(request)
            return {"error": f"this proof glue has no request {op!r}"}
        except MalformedRequest as e:
            return {"error": f"malformed request: {e}"}
        except (KeyError, IndexError, TypeError) as e:
            return {"error": f"malformed request: {type(e).__name__}: {e}"}
    return handle


if __name__ == "__main__":
    from csdfbmc.protocol import serve
    serve(evaluator(sys.argv[1:]), sys.stdin, sys.stdout)
