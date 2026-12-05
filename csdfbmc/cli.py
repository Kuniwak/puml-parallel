"""What csdfirbmc and csdfirbmc next read alike: the diagram, the checks module,
the environment, and the glue the atoms are read through."""
from __future__ import annotations

import argparse
import shlex
from contextlib import contextmanager
from typing import Callable, Iterator

from csdfbmc import cone as cones
from csdfbmc.explore import Explorer, as_met, every_transition
from csdfbmc.por import PartialOrder
from csdfbmc.symmetry import Symmetry
from csdfbmc import lifting
from csdfbmc.model import Diagram
from csdfbmc.formula import PostError
from csdfbmc.values import given_types
from csdfbmc.protocol import EvaluatorError, checked, start_command, start_module
from csdfbmc import checks_data
from csdfbmc.checks import CheckError, PurityError, Checks, load_checks
from csdfbmc import environment as environments
from csdfbmc.environment import Environment

# What reading the inputs may raise; each command reports it and exits 2.
LOADING_ERRORS = (OSError, ValueError, KeyError, PurityError, EvaluatorError, PostError, CheckError)


def loading_message(e: BaseException) -> str:
    """What a loading error says: a KeyError its message, not its quoted
    repr."""
    return e.args[0] if isinstance(e, KeyError) and len(e.args) == 1 and isinstance(e.args[0], str) else str(e)


def add_inputs(ap: argparse.ArgumentParser) -> None:
    ap.add_argument("diagram", help="the diagram as JSON (csdfpromote -format json's output)")
    ap.add_argument("checks", help="the checks data, a JSON file told by its content, its functions given by the DEFS of the glue "
                    "(docs/GLUE_COMMANDS.md, Checks data and checks code); or the Python module holding TYPES (the values of the "
                    "types the diagram declares) and, when wanted, ENVIRONMENT, GHOSTS and INVARIANTS")
    ap.add_argument("--env", action="append", default=[], metavar="NAME=true|false",
                    help="give the function of the environment NAME, which the checks module's ENVIRONMENT declares, the value true or false (repeatable)")
    glue = ap.add_mutually_exclusive_group()
    glue.add_argument("--evaluator", metavar="CMD", help="read every atom the environment does not declare through the glue this command line starts (the evaluator protocol)")
    glue.add_argument("--evaluator-module", metavar="MODULE", help="read every atom the environment does not declare through the glue this Python module and its arguments load in-process")


def environment(a: argparse.Namespace, checks: Checks) -> Environment:
    """The environment the arguments and the checks module give: --env over
    ENVIRONMENT; nothing decides the rest."""
    given = {}
    for word in a.env:
        name, sep, value = word.rpartition("=")
        if not sep or not name or value not in ("true", "false"):
            raise ValueError(f"--env expects NAME=true or NAME=false, not {word!r}")
        given[name] = value == "true"
    return environments.over(checks.environment, given)


@contextmanager
def opened(a: argparse.Namespace) -> Iterator[tuple[Diagram, Checks, object, Environment]]:
    """The diagram, the checks, the glue (checked) and the environment, as
    the parsed arguments name them; the glue started for them is closed on
    leaving."""
    if a.evaluator is None and a.evaluator_module is None:
        raise ValueError("a walk needs a glue: csdfirbmc reads every clause through one; pass --evaluator CMD or "
                         "--evaluator-module MODULE (csdfbmc.python_glue reads Python)")
    if a.evaluator is not None:
        client = start_command(shlex.split(a.evaluator))
    else:
        words = shlex.split(a.evaluator_module)
        if not words:
            raise ValueError("--evaluator-module expects MODULE [ARGS...]")
        client = start_module(words[0], words[1:])
    try:
        diagram = lifting.load(a.diagram, client)
        # A glue loaded in-process gives type_values the data's types when
        # asked the checks; the run leaves type_values as it found it.
        with given_types(None):
            checks = loaded_checks(a.checks, client)
        with given_types(checks.types):
            yield diagram, checks, checked(client), environment(a, checks)
    finally:
        client.close()


def loaded_checks(path: str, client) -> Checks:
    """The checks at path: the checks data when it looks like JSON
    (checks_data.looks_like_json), its code asked of the glue client, else
    the checks module."""
    with open(path, "rb") as f:
        raw = f.read()
    if checks_data.looks_like_json(raw):
        return checks_data.checks_through(checks_data.load(path), client)
    return load_checks(path)


def reductions(diagram: Diagram, checks: Checks, client, environment: Environment, *, cone: bool,
               por: bool, avoid: str | None, symmetry: bool) -> dict:
    """The options of a walk (csdfbmc.explore.Explorer) the reductions asked
    for give: with cone, the variables outside the cone of influence to
    leave out (csdfbmc.cone), none without; with por, the ample sets of
    partial-order reduction, which keep avoid's transitions
    (csdfbmc.por), every transition without; with symmetry, the
    representative of a state's renamings of the symmetric IDs, which the
    glue client and the environment are asked about (csdfbmc.symmetry), the
    state itself without."""
    return {"left_out": cones.left_out(diagram, checks) if cone else (),
            "ample": PartialOrder(diagram, checks, avoid).ample if por else every_transition,
            "canonical": Symmetry(diagram, checks, client, environment).canonical if symmetry else as_met}


def explorer(a: argparse.Namespace, diagram: Diagram, checks: Checks, client, environment: Environment) -> Explorer:
    """The walk csdfirbmc's parsed arguments ask for, of what opened gives."""
    return Explorer(diagram, checks, client, environment=environment, max_states=a.max_states, avoid=a.avoid,
                    within=a.within, first=a.first, stats=a.stats,
                    **reductions(diagram, checks, client, environment, cone=a.cone, por=a.por,
                                 avoid=a.avoid, symmetry=a.symmetry))


def random_walks(a: argparse.Namespace, explorer: Explorer, stepped: Callable[[], None]):
    """The random walks csdfirbmc --random-walk's parsed arguments ask for,
    over explorer's states, telling stepped each step they take."""
    from csdfbmc.randomwalk import RandomWalks, load_weights
    weights = load_weights(a.weight_tsv, explorer.d) if a.weight_tsv else {}
    return RandomWalks(explorer, max_depth=a.max_depth, weights=weights, seed=a.seed, stepped=stepped)
