"""The reference proof glues of Isabelle and Lean, which the glues
csdfglue-isabelle and csdfglue-lean run are tested against
(csdf/bmc/isabelleglue, csdf/bmc/leanglue) (docs/GLUE_COMMANDS.md, Proof
definitions).

    python -m csdfbmc.prover_glue PROVER [DEFS]

PROVER is isabelle or lean, the language of the atoms and of DEFS. DEFS is
text of the prover's language, written by the user, with no theory header
(no `theory ... begin`, no `import`): the glue reads it whole when it
starts and answers prelude with it verbatim, the empty text without DEFS,
for the tool to put after the skeleton's value type and builtins. It does
not parse DEFS; the prover reads it where it reads the skeleton.

It answers define: of an atom, the atom's text with each hole replaced by
the name in params of the argument it reads; of a function, its call, the
function applied to the names in params, so that the skeleton's constant is
defined by the user's function of that name; of a type, null, which leaves
it declared. It does not check that a text is a term of the prover's
language; the prover does.

It provides rendering too: it spells each construct as an application of
the skeleton's csdf_* constant and lifts exactly those applications back
(csdfbmc.prover_markers), so that a CSDF written in the prover's language
is read by the obligation tools as the @ constructs are.
"""
import sys

from csdfbmc.prover_markers import MARKERS, PROVERS, READS, MarkerError, Markers
from csdfbmc.protocol import field, request_handler, serve


def evaluator(args: list[str]):
    """The handler of the protocol's requests; args are the prover and,
    optionally, the path of DEFS. An unknown prover or more than one DEFS
    is a ValueError, and DEFS that cannot be read an OSError."""
    if not 1 <= len(args) <= 2 or args[0] not in PROVERS:
        raise ValueError(f"usage: python3 -m csdfbmc.prover_glue {'|'.join(PROVERS)} [DEFS]")
    language = args[0]
    prelude = ""
    if len(args) == 2:
        with open(args[1], encoding="utf-8") as f:
            prelude = f.read()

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
        field(request, "type")
        return {"definition": None}

    markers = Markers(language)

    def lift(request: dict) -> dict:
        try:
            return {"lifted": markers.lift(field(request, "atom"))}
        except MarkerError as e:
            return {"error": str(e)}

    requests = {
        "define": define,
        "prelude": lambda r: {"text": prelude},
        "render": lambda r: {"atom": markers.render(field(r, "form"), field(r, "primed"))},
        "lift": lift,
    }
    return request_handler(language, requests, ["lift"], lambda r: {"error": f"this proof glue has no request {r.get('op')!r}"},
                           {"provides": ["proof", "rendering"], "markers": MARKERS, "reads": list(READS)})


def command(argv: list[str], stdin, stdout, stderr) -> int:
    """Runs python3 -m csdfbmc.prover_glue PROVER [DEFS], the command
    csdfglue-PROVER. A missing or unknown prover, or more than one DEFS, is
    a usage error, with exit 1; DEFS that cannot be read are refused with
    exit 2 before anything is answered; otherwise it answers the requests of
    stdin on stdout."""
    try:
        handle = evaluator(argv)
    except ValueError as e:
        stderr.write(f"{e}\n")
        return 1
    except OSError as e:
        stderr.write(f"csdfglue-{argv[0]}: cannot read the DEFS {argv[1]}: {e.strerror}\n")
        return 2
    serve(handle, stdin, stdout)
    return 0


if __name__ == "__main__":
    sys.exit(command(sys.argv[1:], sys.stdin, sys.stdout, sys.stderr))
