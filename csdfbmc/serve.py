"""python -m csdfbmc.serve [--checks CHECKS] MODULE [ARGS...]

Runs the glue MODULE's evaluator(ARGS) gives, the one --evaluator-module
loads in-process, as a command of the evaluator protocol: one JSON request
per line on standard input, one JSON answer per line on standard output
(csdfbmc.protocol). A tool that cannot load Python in-process, such as
csdflint -evaluator-module, runs a module glue so. With --checks, the glue
also answers the requests about the checks module CHECKS
(csdfbmc.checks_requests), for a walk run outside Python.
"""
import sys

from csdfbmc.checks import load_checks
from csdfbmc.checks_requests import checks_handle
from csdfbmc.protocol import combined, module_handle, serve

USAGE = "usage: python -m csdfbmc.serve [--checks CHECKS] MODULE [ARGS...]"


def main(argv: list[str], stdin, stdout) -> None:
    path = None
    if argv[:1] == ["--checks"]:
        path, argv = (argv + [None])[1], argv[2:]
    if not argv:
        raise SystemExit(USAGE)
    checks = None if path is None else load_checks(path)
    handle = module_handle(argv[0], argv[1:])
    serve(handle if checks is None else combined(handle, checks_handle(checks)), stdin, stdout)


if __name__ == "__main__":
    main(sys.argv[1:], sys.stdin, sys.stdout)
