"""The environment: what a diagram takes from outside (docs/CLAUSE_DESIGN.md,
P15 and P16). Besides the types of the checks module, it holds the pure
functions that atoms not formalised denote: a truth value for each
valuation of the atom's arguments, fixed for the whole run.

Which atoms are functions of the environment is declared, by the checks
module alone: every key of its ENVIRONMENT declares one, and every other
atom is read through the glue, which answers an atom it cannot read with
an error. A key gives the function True, False or a pure function of the
arguments in order, or None, which declares it and gives nothing. A
declared function nothing gives is refused before the walk, listing every
one, and
so is a declared name that names no function of the diagram. A function a
term applies (App) is a function of the environment too: given in
ENVIRONMENT as a pure function of its arguments, refused in the same list
when nothing gives it, and refused when given a truth value. A function is
given, never chosen: nothing approximates an undecided one
(docs/CLAUSE_DESIGN.md, P16). A run that wants a pseudo-random function
writes it in ENVIRONMENT, where it stays visible and reviewable.

A function is named as the diagram's JSON names it (an atom's "function",
clause.FunctionOf): the atom's text with each hole written $_N, N the
position of the argument it reads, so `$在庫 が 十分` is the function
`$_0 が 十分`; atoms with the same text are the same function. A checks
module names a function so, and csdfirbmc never reads an atom's
text itself.

The report names the given functions, which with the checks module and
the command line is all a run needs to be reproduced: a value is changed
in ENVIRONMENT (or the DEFS), never on the command line.

What decides is a function (Decide) built from combinators - nothing,
given_over - and an Environment is that function together with
what it declares and what reproduces it.
"""
from __future__ import annotations

from collections.abc import Iterable, Mapping
from dataclasses import dataclass
from typing import Callable


Given = bool | Callable[..., bool]
# A key of ENVIRONMENT whose value is None declares the function and gives
# nothing.

# Decide is the value of the function named name for the values of its
# arguments, in order, or None when it decides nothing for that name.
Decide = Callable[[str, tuple], "bool | None"]


def nothing(name: str, args: tuple) -> bool | None:
    """Decides no function."""
    return None


def given_over(given: Mapping[str, Given], inner: Decide) -> Decide:
    """The functions given by name, a truth value or a pure function of the
    arguments in order, and inner for the rest."""
    return _given_over_named(given, inner)


def _given_over_named(given: Mapping[str, Given], inner: Decide) -> Decide:
    def decide(name: str, args: tuple) -> bool | None:
        if name not in given:
            return inner(name, args)
        g = given[name]
        if isinstance(g, bool):
            return g
        value = g(*args)
        if not isinstance(value, bool):
            raise ValueError(f"the environment's {name!r} gave {value!r}; it gives True or False")
        return value
    return decide


def recording(decide: Decide, seen: dict[str, None]) -> Decide:
    """decide, noting in seen, in order, each name it decided."""
    def recorded(name: str, args: tuple) -> bool | None:
        value = decide(name, args)
        if value is not None:
            seen.setdefault(name)
        return value
    return recorded


@dataclass(frozen=True)
class Environment:
    """What decides the functions, and what reproduces it: the functions
    declared, by name, and the functions given, by name. The checks module
    gives the given functions again when the run is reproduced."""
    decide: Decide
    declared: frozenset[str]
    given: Mapping[str, Given]

    def check_decided(self, applied: Iterable[str]) -> None:
        """Refuses a function nothing gives, listing every one: a declared
        one, or one a term applies (applied, csdfbmc.model.Diagram.applied);
        nothing approximates an undecided function, so the walk does not
        start. Then refuses a function a term applies given a truth value:
        a term needs a value of its arguments, not a truth value."""
        applied = set(applied)
        undecided = sorted(n for n in self.declared | applied if n not in self.given)
        if undecided:
            raise ValueError(f"nothing decides the environment's functions {', '.join(map(repr, undecided))}; "
                             "give each in ENVIRONMENT")
        for n in sorted(applied):
            if not callable(self.given[n]):
                raise ValueError(f"the environment function {n!r} is applied in a term, so it needs a function of its arguments, "
                                 f"not {self.given[n]!r}; give it as a function in ENVIRONMENT")

    def to_json(self) -> dict:
        return {"given": sorted(self.given)}


# NONE declares nothing: every atom is the glue's.
NONE = Environment(decide=nothing, declared=frozenset(), given={})


def over(module: Mapping[str, "Given | None"]) -> Environment:
    """The environment of a run: the functions the checks module's
    ENVIRONMENT (module) declares, given by it where it gives one, and
    undecided for the rest."""
    given = {n: g for n, g in module.items() if g is not None}
    return Environment(decide=_given_over_named(given, nothing), declared=frozenset(module), given=given)
