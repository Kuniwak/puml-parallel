"""The checks module: the environment of the diagram, and what the walk
checks besides the clauses.

A checks module is ordinary Python restricted to a pure subset. It defines
TYPES (a type -> iterable of its values, its carrier set, or a sample of
them, csdfbmc.values.sample) and, when wanted, ENVIRONMENT (declares the
atoms that are functions of the environment, and gives them; see
csdfbmc.environment), GHOSTS and INVARIANTS. The diagram declares the
type of each variable and field (docs/SYNTAX.md); TYPES gives the values
of the types it names. An earlier csdfirbmc read DOMAINS and TYPEOF; a
module defining either is refused. The clauses themselves are read through a glue of
the evaluator protocol (csdfbmc.protocol), so a module defining CLAUSES, which an
earlier csdfirbmc read, is refused: write the clauses in the glue's language
instead.

A ghost is a value the diagram does not keep - a running total, a count -
that follows the events; an invariant is a predicate over the state
variables and ghosts it reads. Values must be hashable (tuples, FrozenSet,
FrozenMap); dicts, lists and sets are frozen into those, but a dict or set
Python builds has already taken 1, True and 1.0 for one key, so one that
holds keys of those kinds is built as a FrozenMap or FrozenSet. Nothing in the
module may assign inside a function, loop with a statement, raise, read or
write the outside world, or use floats, so that a check is deterministic;
comprehensions are expressions and are allowed. SYMMETRIC lists the types
whose values --symmetry may rename (csdfbmc.symmetry).
"""
from __future__ import annotations

import ast
import inspect
import types
from dataclasses import dataclass, field
from typing import TYPE_CHECKING, Callable, Iterable, Mapping, Protocol

from csdfbmc import formal
from csdfbmc.values import UnlistableType, freeze, listable, samples_in

if TYPE_CHECKING:
    from csdfbmc.environment import Given


class CheckError(Exception):
    """What a function of the checks module raised, said as the function
    it is: a ghost update or an invariant."""


class PurityError(Exception):
    """The checks module steps outside the pure subset, or lacks its tables."""


_FORBIDDEN_NODES = {
    ast.For: "a for loop", ast.AsyncFor: "an async for loop", ast.While: "a while loop",
    ast.Try: "a try statement", ast.TryStar: "a try statement", ast.Raise: "a raise statement",
    ast.Global: "a global statement", ast.Nonlocal: "a nonlocal statement", ast.Delete: "a delete statement",
    ast.AugAssign: "an augmented assignment", ast.Await: "await", ast.Yield: "yield", ast.YieldFrom: "yield from",
    ast.With: "a with statement", ast.AsyncWith: "a with statement",
}
_FORBIDDEN_MODULES = {"random", "os", "sys", "io", "subprocess", "time", "datetime", "socket", "secrets", "uuid"}
_FORBIDDEN_CALLS = {"print", "input", "open", "exec", "eval", "compile", "globals", "locals", "setattr", "delattr", "__import__"}


def check_pure(source: str, path: str = "<checks>") -> None:
    tree = ast.parse(source, filename=path)
    for node in ast.walk(tree):
        for kind, what in _FORBIDDEN_NODES.items():
            if isinstance(node, kind):
                raise PurityError(f"{path}:{node.lineno}: {what} is not allowed in a checks module")
        if isinstance(node, ast.Constant) and isinstance(node.value, float):
            raise PurityError(f"{path}:{node.lineno}: a float literal is not allowed; use integers or fractions")
        if isinstance(node, (ast.Import, ast.ImportFrom)):
            names = [a.name for a in node.names] if isinstance(node, ast.Import) else [node.module or ""]
            for name in names:
                if name.split(".")[0] in _FORBIDDEN_MODULES:
                    raise PurityError(f"{path}:{node.lineno}: importing {name} is not allowed in a checks module")
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id in _FORBIDDEN_CALLS:
            raise PurityError(f"{path}:{node.lineno}: calling {node.func.id} is not allowed in a checks module")
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.Lambda)):
            body = node.body if isinstance(node.body, list) else [node.body]
            for stmt in body:
                if isinstance(stmt, (ast.Assign, ast.AnnAssign)):
                    raise PurityError(f"{path}:{stmt.lineno}: an assignment inside a function is not allowed; a clause is one expression")


# ANY is the type that constrains nothing (csdf/types.AnyName).
ANY = "any"


# Reads: the names a ghost update or an invariant reads, or None when it
# takes any keyword, and so may read anything.
Reads = "frozenset[str] | None"


class Code(Protocol):
    """What computes the functions of the checks: the module's own
    (LocalCode), a glue's (csdfbmc.checks_data.GlueCode), or none
    (NO_CODE). Each binding holds the names the functions read
    (bound)."""

    def ghosts(self, event: str, envs: list[dict]) -> list[tuple]:
        """Per binding of a step of event, the value of every ghost after it."""

    def invariants(self, envs: list[dict]) -> list[list[str]]:
        """Per binding of a state, the invariants it binds every name of and
        breaks, in order."""

    def tells_apart(self, params: set[str], maps: set[str], groups: list[frozenset], holding: dict) -> "str | None":
        """Where and how the code tells two IDs of a group apart, the names
        params holding them and the maps keyed by them, holding saying more
        of what may hold one (the protocol's module_symmetric request), or
        None."""


class _NoCode:
    """The code of checks that name no function: it is never asked a ghost
    or an invariant, since there is none to compute, and tells no IDs
    apart, since nothing of it reads one (docs/GLUE_COMMANDS.md, Checks
    data and checks code)."""

    def ghosts(self, event: str, envs: list[dict]) -> list[tuple]:
        raise ValueError(f"no code gives the updates of the ghosts on {event}")

    def invariants(self, envs: list[dict]) -> list[list[str]]:
        raise ValueError("no code gives the invariants")

    def tells_apart(self, params, maps, groups, holding) -> str | None:
        return None


# NO_CODE: the code of checks naming no function.
NO_CODE = _NoCode()


@dataclass
class Checks:
    # types: a type -> the finite values it ranges over (its carrier set).
    types: dict[str, Iterable]
    # invariants: name -> what the predicate reads, over the state variables
    # and ghosts, checked at every reachable state that binds all of them.
    invariants: dict[str, Reads] = field(default_factory=dict)
    # ghosts: name -> (initial value, {event name: what its update reads}).
    # A ghost is a value the diagram does not keep - a running total, a
    # count - that follows the events; an update reads the ghosts, the
    # event's parameters and the state variables before the step, and
    # returns the new value. A ghost with no update for an event keeps its
    # value.
    ghosts: dict[str, tuple[object, dict[str, Reads]]] = field(default_factory=dict)
    # sources: (path, source) of the module, which the symmetry check reads.
    sources: list[tuple[str, str]] = field(default_factory=list)
    # environment: the functions of the environment it declares, each by
    # its name or an atom of it -> its value, True or False, a pure function
    # of its arguments in order (csdfbmc.environment).
    environment: dict[str, Given] = field(default_factory=dict)
    # symmetric: the types whose values, IDs, --symmetry may rename.
    symmetric: tuple[str, ...] = ()
    # code: what computes the updates and the invariants; NO_CODE when the
    # checks have none.
    code: Code = field(kw_only=True)

    @property
    def samples(self) -> frozenset[str]:
        """The types whose values are a sample of the type, which has more
        (csdfbmc.values.sample), or are built of one by record or
        partial_map (csdfbmc.values.samples_in); computed from types, so it
        follows them."""
        return frozenset(t for t, vs in self.types.items() if samples_in(vs))

    def carrier(self, type_: str) -> list:
        """The values of the type type_, as the diagram writes it (a map
        type K ⇸ V too), which a variable, a field or an ∃ of the type
        ranges over; any, which constrains nothing, has none to range over
        (docs/CLAUSE_DESIGN.md, Types)."""
        if type_ == ANY:
            raise KeyError("the type any constrains nothing and has no values to range over; let a clause give the value "
                           "(@eq(n', 0)), or declare a type that TYPES gives")
        if type_ in self.types and not listable(self.types[type_]):
            raise UnlistableType(f"{type_} is an on_demand_record, whose records are made from their parts and never listed; "
                           "let an equality of the guard or of the post determine the value, or each of its parts")
        if type_ in self.types:
            return list(self.types[type_])
        raise KeyError(f"no type {type_!r} in TYPES, which it ranges over; add it to TYPES")


def reads(fn: Callable) -> Reads:
    """The names a Python invariant or ghost update reads: what its
    signature asks for; None when it takes any keyword, and so may read
    anything."""
    params = inspect.signature(fn).parameters.values()
    if any(p.kind is inspect.Parameter.VAR_KEYWORD for p in params):
        return None
    return frozenset(p.name for p in params)


def union(each: Iterable[Reads]) -> Reads:
    """The names all of each read together; None when one reads any."""
    out: set[str] = set()
    for names in each:
        if names is None:
            return None
        out |= names
    return frozenset(out)


def bound(names: Reads, env: dict) -> dict:
    """The binding env gives the names, those of them it binds; all of it
    when names is None. Both the module's code and a glue's are given so."""
    return dict(env) if names is None else {n: env[n] for n in names if n in env}


def binds(names: Reads, env: dict) -> bool:
    """Whether env binds every one of names; a function reading any name
    is bound by any env."""
    return names is None or all(n in env for n in names)


def ghost_reads(checks: Checks, event: str) -> Reads:
    """The names a binding of a step of event gives the ghosts: every ghost,
    and what each update of event reads."""
    each = [updates[event] for _, updates in checks.ghosts.values() if event in updates]
    names = union(each)
    return None if names is None else names | frozenset(checks.ghosts)


def property_reads(checks: Checks, why: str) -> set[str]:
    """The names the invariants and the ghost updates read; refused when one
    takes any keyword, since what it reads cannot be told."""
    out: set[str] = set()
    what = [(f"the invariant {name!r}", names) for name, names in checks.invariants.items()]
    what += [(f"the update of ghost {g!r} on {event}", names) for g, (_, updates) in checks.ghosts.items() for event, names in updates.items()]
    for name, names in what:
        if names is None:
            raise ValueError(f"{why} needs to know what {name} reads, but it takes any keyword; name its parameters")
        out |= names
    return out


def apply(fn: Callable, env: dict, *, what: str):
    """Calls fn with the names its signature asks for, taken from env."""
    params = inspect.signature(fn).parameters
    missing = [p for p in params if p not in env]
    if missing:
        raise KeyError(f"{what} reads {missing}, which this step does not bind; it may read {sorted(env)}")
    try:
        return fn(**{p: env[p] for p in params})
    except Exception as e:
        raise CheckError(f"{what}: {type(e).__name__}: {e}") from e


def ghosts_after_each(checks: Checks, event: str, envs: list[dict]) -> list[tuple]:
    """The values of the ghosts after each step of event, in order, from its
    binding of envs: the ghosts, the event's parameters and the state
    variables before the step, as an update sees them. The code is asked
    them all at once, and only when an update of event is."""
    if not any(event in updates for _, updates in checks.ghosts.values()) or not envs:
        return [tuple(env[g] for g in checks.ghosts) for env in envs]
    names = ghost_reads(checks, event)
    return [tuple(freeze(v) for v in after) for after in checks.code.ghosts(event, [bound(names, env) for env in envs])]


def broken_invariants_each(checks: Checks, envs: list[dict]) -> list[list[str]]:
    """The names of the invariants each binding of envs, the ghosts and the
    state variables of a state, binds every name of and breaks, in order.
    The code is asked them all at once, and only when there is one."""
    if not checks.invariants or not envs:
        return [[] for _ in envs]
    names = union(checks.invariants.values())
    return checks.code.invariants([bound(names, env) for env in envs])


def ghosts_after(checks: Checks, event: str, env: dict) -> tuple:
    """ghosts_after_each of one binding."""
    return ghosts_after_each(checks, event, [env])[0]


def broken_invariants(checks: Checks, env: dict) -> list[str]:
    """broken_invariants_each of one binding."""
    return broken_invariants_each(checks, [env])[0]


def _maybe_set(names):
    return None if names is None else set(names)


@dataclass(frozen=True)
class LocalCode:
    """The code of the checks module, or of a glue's DEFS, called here:
    updates by ghost and event, invariants by name, and the sources the
    symmetry check reads."""
    updates: dict[str, dict[str, Callable]]
    predicates: dict[str, Callable]
    sources: list[tuple[str, str]]

    def ghosts(self, event: str, envs: list[dict]) -> list[tuple]:
        return [tuple(freeze(apply(updates[event], env, what=f"the update of ghost {ghost!r} on {event}")) if event in updates
                      else env[ghost] for ghost, updates in self.updates.items()) for env in envs]

    def invariants(self, envs: list[dict]) -> list[list[str]]:
        return [[name for name, fn in self.predicates.items()
                 if binds(reads(fn), env) and not apply(fn, env, what=f"the invariant {name!r}")] for env in envs]

    def tells_apart(self, params: set[str], maps: set[str], groups: list[frozenset], holding: dict) -> str | None:
        """Where and how the sources tell two IDs of a group apart
        (csdfbmc.formal.tells_apart). Code given no source is refused:
        nothing could be read of it."""
        if not self.sources:
            raise ValueError("--symmetry reads the checks module to check SYMMETRIC, and none was given as source")
        trees = [(path, ast.parse(source, filename=path)) for path, source in self.sources]
        defs = formal.definitions(tree for _, tree in trees)
        for path, tree in trees:
            found = formal.tells_apart(tree, params, maps, groups, defs, fields=holding.get("fields"),
                                       valued=_maybe_set(holding.get("valued")), scalars=_maybe_set(holding.get("scalars")),
                                       scalar_fields=holding.get("scalar_fields"), records=_maybe_set(holding.get("records")))
            if found is not None:
                line, how = found
                return f"{path}:{line}: {how}, so the IDs are not interchangeable"
        return None


def local(types: dict[str, Iterable], *, invariants: Mapping[str, Callable], ghosts: Mapping[str, tuple[object, Mapping[str, Callable]]],
          sources: list[tuple[str, str]], environment: Mapping[str, "Given"], symmetric: tuple[str, ...]) -> Checks:
    """The checks whose functions are the Python functions given, called
    here: what each reads is its signature's. Checks of no update and no
    invariant have no code (NO_CODE), and so tell no IDs apart, as the
    checks data naming no function."""
    return Checks(types=types, invariants={n: reads(fn) for n, fn in invariants.items()},
                  ghosts={g: (init, {e: reads(fn) for e, fn in updates.items()}) for g, (init, updates) in ghosts.items()},
                  sources=list(sources), environment=environment, symmetric=symmetric,
                  code=LocalCode({g: updates for g, (_, updates) in ghosts.items()}, dict(invariants), list(sources))
                  if invariants or any(updates for _, updates in ghosts.values()) else NO_CODE)


def _executed(path: str, source: str):
    """The module of source, the Python file at path, executed: read once,
    whatever its name, the content telling a checks module from the checks
    data (csdfbmc.checks_data.looks_like_json)."""
    module = types.ModuleType("csdf_checks")
    module.__file__ = path
    exec(compile(source, path, "exec"), module.__dict__)
    return module


def load_checks(path: str) -> Checks:
    """The checks of the checks module at path."""
    with open(path, encoding="utf-8") as f:
        return module_checks(path, f.read())


def module_checks(path: str, source: str) -> Checks:
    """The checks of the checks module source, read from path."""
    check_pure(source, path)
    module = _executed(path, source)
    if hasattr(module, "DOMAINS"):
        raise PurityError(f"{path}: DOMAINS is no longer read; declare the values as TYPES (a type -> its values), "
                          "and the type of each variable and field in the diagram")
    if hasattr(module, "TYPEOF"):
        raise PurityError(f"{path}: TYPEOF is no longer read; declare the type of each variable on its state line "
                          "(s : v ; T) and of each field in a channel note (channel c : T), the types TYPES gives the values of")
    if not isinstance(getattr(module, "TYPES", None), dict):
        raise PurityError(f"{path}: the module must define TYPES as a dict (a type -> its values)")
    if ANY in module.TYPES:
        raise PurityError(f"{path}: TYPES declares {ANY!r}, the type that constrains nothing, which has no values")
    symmetric = getattr(module, "SYMMETRIC", ())
    if not isinstance(symmetric, (list, tuple, set, frozenset)) or not all(isinstance(t, str) for t in symmetric):
        raise PurityError(f"{path}: SYMMETRIC must list the names of types when defined")
    if hasattr(module, "CLAUSES"):
        raise PurityError(f"{path}: CLAUSES is no longer read; write the clauses in the "
                          "language of a glue (csdfbmc.python_glue reads Python) and read them with --evaluator-module")
    for table in ("INVARIANTS", "GHOSTS", "ENVIRONMENT"):
        if not isinstance(getattr(module, table, {}), dict):
            raise PurityError(f"{path}: {table} must be a dict when defined")
    environment = dict(getattr(module, "ENVIRONMENT", {}))
    for name, value in environment.items():
        if not isinstance(name, str):
            raise PurityError(f"{path}: ENVIRONMENT names a function by {name!r}; name it by an atom of it, as text")
        if value is None:
            raise PurityError(f"{path}: ENVIRONMENT gives {name!r} None, which left it to --env; --env is removed, so give it True, False "
                              "or a function of its arguments in order, or define it in the DEFS of the glue and leave the key out")
        if not isinstance(value, bool) and not callable(value):
            raise PurityError(f"{path}: ENVIRONMENT gives {name!r} the value {value!r}; give True, False or a function of its arguments in order")
    return local(dict(module.TYPES), environment=environment, invariants=dict(getattr(module, "INVARIANTS", {})),
                 ghosts=dict(getattr(module, "GHOSTS", {})), sources=[(path, source)], symmetric=tuple(sorted(symmetric)))
