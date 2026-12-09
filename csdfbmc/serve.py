"""python -m csdfbmc.serve [--checks CHECKS] MODULE [ARGS...]
python -m csdfbmc.serve --checks CHECKS

Runs the glue MODULE's evaluator(ARGS) gives, the one --evaluator-module
loads in-process, as a command of the evaluator protocol: one JSON request
per line on standard input, one JSON answer per line on standard output
(csdfbmc.protocol). A tool that cannot load Python in-process, such as
csdflint -evaluator-module, runs a module glue so. With --checks, it also
answers the requests about the checks module CHECKS
(csdfbmc.checks_requests), for a walk run outside Python; without MODULE,
it answers those alone, beside a glue run on its own.
"""
import sys

from csdfbmc.checks import load_checks
from csdfbmc.checks_requests import checks_handle
from csdfbmc.checks_data import types_given
from csdfbmc.protocol import PROTOCOL, combined, module_handle, serve

USAGE = "usage: python -m csdfbmc.serve [--checks CHECKS] MODULE [ARGS...] | --checks CHECKS"


def typed(glue, types: dict):
    """glue given types, those of the checks module, by the checks request
    when it answers it, so that its type_values reads them."""
    hello = glue({"op": "hello", "protocol": PROTOCOL})
    if "checks" in hello.get("supports", []):
        answer = glue({"op": "checks", "data": types_given(types)})
        if "error" in answer:
            raise SystemExit(f"the glue refuses the types of the checks module: {answer['error']}")
    return glue


def main(argv: list[str], stdin, stdout) -> None:
    if argv[:1] == ["--checks"]:
        if len(argv) < 2:
            raise SystemExit(USAGE)
        loaded = load_checks(argv[1])
        checks = checks_handle(loaded)
        handle = checks if len(argv) == 2 else combined(typed(module_handle(argv[2], argv[3:]), loaded.types), checks)
        serve(handle, stdin, stdout)
        return
    elif argv:
        handle = module_handle(argv[0], argv[1:])
    else:
        raise SystemExit(USAGE)
    serve(handle, stdin, stdout)


if __name__ == "__main__":
    main(sys.argv[1:], sys.stdin, sys.stdout)
