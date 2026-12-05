"""The reference proof glue (docs/GLUE_CAPABILITIES.md, Proving with atoms).

    python -m csdfbmc.prover_glue PROVER [DEFINITIONS]

or, to an obligation tool, -prover-module "csdfbmc.prover_glue PROVER
[DEFINITIONS]". PROVER is isabelle or lean, the language of the atoms and
of the definitions. It answers define: of an atom, the atom's text with
each hole replaced by the name in params of the argument it reads; of a
function, its call, the function applied to the names in params, so that
the skeleton's constant is defined by the user's function of that name
(docs/GLUE_COMMANDS.md, Proof definitions); of a type, the text the
Python module DEFINITIONS (a path) maps its name to in
DEFINITIONS = {NAME: TEXT, ...}, each $_i in it replaced by the name in
params of argument i, or null when it maps none. It does not
check that a text is a term of the prover's language; the prover does.

It provides rendering too: it spells each construct as an application of
the skeleton's csdf_* constant and lifts exactly those applications back
(csdfbmc.prover_markers), so that a CSDF written in the prover's language
is read by the obligation tools as the @ constructs are.
"""
import importlib.util
import re
import sys

from csdfbmc.prover_markers import MARKERS, PROVERS, READS, MarkerError, Markers
from csdfbmc.protocol import field, request_handler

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
        if "function" in request:
            return {"definition": " ".join([request["function"], *params])}
        name = field(request, "type")
        text = definitions.get(name)
        if text is None:
            return {"definition": None}
        return {"definition": HOLE.sub(lambda m: params[int(m.group(1))], text)}

    markers = Markers(language)

    def lift(request: dict) -> dict:
        try:
            return {"lifted": markers.lift(field(request, "atom"))}
        except MarkerError as e:
            return {"error": str(e)}

    requests = {
        "define": define,
        "render": lambda r: {"atom": markers.render(field(r, "form"), field(r, "primed"))},
        "lift": lift,
    }
    return request_handler(language, requests, ["lift"], lambda r: {"error": f"this proof glue has no request {r.get('op')!r}"},
                           {"provides": ["proof", "rendering"], "markers": MARKERS, "reads": list(READS)})


if __name__ == "__main__":
    from csdfbmc.protocol import serve
    serve(evaluator(sys.argv[1:]), sys.stdin, sys.stdout)
