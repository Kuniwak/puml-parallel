"""The reference proof glues of Isabelle and Lean, which the glues
csdfglue-isabelle and csdfglue-lean run are tested against
(csdf/bmc/isabelleglue, csdf/bmc/leanglue) (docs/GLUE_COMMANDS.md, Proof
definitions).

    python -m csdfbmc.prover_glue PROVER [DEFS]

PROVER is isabelle or lean, the language of the atoms and of DEFS. DEFS is
a theory of its own written by the user, header included: an Isabelle
theory file (CsdfDefs.thy) or a Lean module (CsdfDefs.lean), importing the base
theory Csdf_Value (CsdfValue) when it uses the value type or the builtins.
The glue reads it whole when it starts and answers defs with it verbatim
under its base name, no file without DEFS, for the tool to write beside
the skeleton, which imports it. It refuses at start a DEFS whose base name
is not that of a theory (Isabelle) or a module (Lean), or is the base
theory's. It does not parse DEFS; the prover reads it as a theory of its
own.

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
import os
import re
import sys

from csdfbmc.prover_markers import MARKERS, PROVERS, READS, MarkerError, Markers
from csdfbmc.protocol import field, request_handler, serve


# What a DEFS of each prover is, a theory or a module, the extension of its
# file, the name its base theory is reserved for, and the names it may have.
THEORY_FILES = {
    "isabelle": ("theory", ".thy", "Csdf_Value", re.compile(r"[A-Za-z][A-Za-z0-9_']*")),
    "lean": ("module", ".lean", "CsdfValue", re.compile(r"[A-Za-z_][A-Za-z0-9_]*")),
}


class DefsError(Exception):
    """A DEFS the glue does not start with: not named after a theory of
    its own."""


def defs_files(language: str, path: str) -> dict:
    """The answer of defs reading the DEFS at path: its text by its base
    name. A base name no theory of language has, or the base theory's,
    is a DefsError; a file that cannot be read an OSError."""
    noun, ext, base, name = THEORY_FILES[language]
    file = os.path.basename(path)
    theory = file[:-len(ext)] if file.endswith(ext) else None
    if theory is None or not name.fullmatch(theory):
        raise DefsError(f"the DEFS {path} is not named after a {noun} of {language}: "
                        f"a DEFS is a file NAME{ext}, NAME the name of its {noun}")
    if theory == base:
        raise DefsError(f"the DEFS {path} is named after the base {noun} {base}; rename it")
    with open(path, encoding="utf-8") as f:
        return {file: f.read()}


def evaluator(args: list[str]):
    """The handler of the protocol's requests; args are the prover and,
    optionally, the path of DEFS. An unknown prover or more than one DEFS
    is a ValueError, DEFS not named after a theory of its own a DefsError,
    and DEFS that cannot be read an OSError."""
    if not 1 <= len(args) <= 2 or args[0] not in PROVERS:
        raise ValueError(f"usage: python3 -m csdfbmc.prover_glue {'|'.join(PROVERS)} [DEFS]")
    language = args[0]
    files = defs_files(language, args[1]) if len(args) == 2 else {}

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
        "defs": lambda r: {"files": files},
        "render": lambda r: {"atom": markers.render(field(r, "form"), field(r, "primed"))},
        "lift": lift,
    }
    return request_handler(language, requests, ["lift"], lambda r: {"error": f"this proof glue has no request {r.get('op')!r}"},
                           {"provides": ["proof", "rendering"], "markers": MARKERS, "reads": list(READS)})


def command(argv: list[str], stdin, stdout, stderr) -> int:
    """Runs python3 -m csdfbmc.prover_glue PROVER [DEFS], the command
    csdfglue-PROVER. A missing or unknown prover, or more than one DEFS, is
    a usage error, with exit 1; DEFS not named after a theory of its own,
    or that cannot be read, are refused with exit 2 before anything is
    answered; otherwise it answers the requests of
    stdin on stdout."""
    try:
        handle = evaluator(argv)
    except ValueError as e:
        stderr.write(f"{e}\n")
        return 1
    except DefsError as e:
        stderr.write(f"csdfglue-{argv[0]}: {e}\n")
        return 2
    except OSError as e:
        stderr.write(f"csdfglue-{argv[0]}: cannot read the DEFS {argv[1]}: {e.strerror}\n")
        return 2
    serve(handle, stdin, stdout)
    return 0


if __name__ == "__main__":
    sys.exit(command(sys.argv[1:], sys.stdin, sys.stdout, sys.stderr))
