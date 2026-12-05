"""The requests of the evaluator protocol about the checks module
(csdfbmc.protocol), answered as the walk in Python computes them
(csdfbmc.explore), alone or combined with a glue (csdfbmc.protocol.combined).
"""
from __future__ import annotations

from typing import Callable, Iterable, Mapping

from csdfbmc import checks_data
from csdfbmc.checks import Checks, broken_invariants, ghosts_after, reads
from csdfbmc.environment import over
from csdfbmc.meaning import applied_value
from csdfbmc.protocol import PROTOCOL, Handle, MalformedRequest, field, request_handler
from csdfbmc.protocol import HOLDING
from csdfbmc.symmetry import module_tells_apart
from csdfbmc.values import give_types
from csdfbmc.values import OnDemandRecord, Sample, beyond_samples, freeze, listable, record_parts, samples_in

def domain(values: Iterable) -> dict:
    """The values of a type of TYPES as the checks request describes them:
    the values it lists, those beyond a sample, and the domains of the parts
    of a type of records; an on_demand_record lists none."""
    parts = record_parts(values)
    out: dict = {}
    if listable(values):
        out["values"] = [freeze(v) for v in values]
    if isinstance(values, Sample):
        out["beyond"] = [freeze(v) for v in values.beyond]
    if parts is not None:
        out["on_demand_record" if isinstance(values, OnDemandRecord) else "record"] = {k: domain(v) for k, v in parts.items()}
    return out


def describe_types(types: dict[str, Iterable]) -> dict:
    """Each type of TYPES by name: its domain, and, when it is or is built
    of a sample, the domain of its values with those beyond the samples."""
    wider = beyond_samples(types)
    return {t: {"domain": domain(vs), **({"wider": domain(wider[t])} if samples_in(vs) else {})} for t, vs in types.items()}


def _sorted_reads(fn) -> list[str] | None:
    names = reads(fn)
    return None if names is None else sorted(names)


def describe(checks: Checks) -> dict:
    """The answer to checks: the types, the symmetric types, the ghosts in
    order with their initial values and what each update reads, the
    invariants in order with what each reads, and how ENVIRONMENT gives each
    function it declares."""
    return {
        "types": describe_types(checks.types),
        "symmetric": list(checks.symmetric),
        "ghosts": [{"name": g, "initial": freeze(init), "updates": {e: _sorted_reads(fn) for e, fn in updates.items()}}
                   for g, (init, updates) in checks.ghosts.items()],
        "invariants": [{"name": n, "reads": _sorted_reads(fn)} for n, fn in checks.invariants.items()],
        "environment": {n: "function" if callable(g) else g for n, g in checks.environment.items()},
    }


def ghost_reads(checks: Checks, event: str) -> set[str]:
    """The names a binding of a step of event gives the ghosts: every ghost,
    and what each update of event reads, as far as its signature says."""
    names = set(checks.ghosts)
    for _, updates in checks.ghosts.values():
        if event in updates:
            names |= reads(updates[event]) or set()
    return names


def checks_handle(checks: Checks) -> Handle:
    """The Handle that answers the requests about checks alone; its hello
    names no language, since it reads no atom."""
    # What ENVIRONMENT gives; a function it leaves to --env is decided by
    # nothing here, and the walk gives it.
    environment = over(checks.environment, {})

    def decide(name: str, args: tuple) -> bool | None:
        if name not in environment.declared:
            raise ValueError(f"the checks module's ENVIRONMENT does not declare {name!r}, so the glue reads its atoms")
        return environment.decide(name, args)
    def ghosts(r: dict) -> dict:
        event, envs = field(r, "event"), field(r, "envs")
        needed = ghost_reads(checks, event)
        for i, env in enumerate(envs):
            missing = sorted(needed - set(env))
            if missing:
                raise MalformedRequest(f"binding {i} of ghosts binds no {', '.join(map(repr, missing))}")
        return {"results": [list(ghosts_after(checks, event, env)) for env in envs]}

    def module_symmetric(r: dict) -> dict:
        why = module_tells_apart(checks, set(field(r, "names")), set(field(r, "maps")), [frozenset(g) for g in field(r, "groups")],
                                 {k: r[k] for k in HOLDING if k in r})
        return {"symmetric": True} if why is None else {"symmetric": False, "why": why}

    requests = {
        "checks": lambda r: describe(checks),
        "decide": lambda r: {"results": [decide(field(r, "function"), tuple(vs)) for vs in field(r, "values")]},
        "apply": lambda r: {"results": [applied_value(checks.environment, field(r, "function"), tuple(vs)) for vs in field(r, "values")]},
        "ghosts": ghosts,
        "invariants": lambda r: {"results": [broken_invariants(checks, env) for env in field(r, "envs")]},
        "module_symmetric": module_symmetric,
    }
    return request_handler(None, requests, list(requests),
                           lambda r: {"error": f"protocol {PROTOCOL} has no request {r.get('op')!r} about the checks module"}, {})


# The requests about the checks a glue answers once checks has carried the
# checks data.
CHECKS_REQUESTS = ("decide", "apply", "ghosts", "invariants", "module_symmetric")


def described_code(checks: Checks) -> dict:
    """The answer to checks carrying the checks data: what each update of a
    ghost and each invariant reads, in order, and the functions of the
    environment the code gives."""
    return {
        "ghosts": [{"name": g, "updates": {e: _sorted_reads(fn) for e, fn in updates.items()}} for g, (_, updates) in checks.ghosts.items()],
        "invariants": [{"name": n, "reads": _sorted_reads(fn)} for n, fn in checks.invariants.items()],
        "environment": {n: "function" for n, g in checks.environment.items() if callable(g)},
    }


def checks_code_handle(namespace: Mapping[str, object], sources: list[tuple[str, str]]) -> Handle:
    """The Handle a glue answers the checks code by (docs/GLUE_COMMANDS.md,
    Checks data and checks code): checks carrying the checks data, each
    FUNCTION of it a function of namespace, the glue's DEFS, whose sources
    are sources; then the requests about the checks, as checks_handle, and
    type_values reads the data's types. Its hello names no language."""
    answering: list[Handle] = []

    def code(function: str, where) -> Callable:
        f = namespace.get(function)
        if not callable(f):
            raise ValueError(f"the checks data names the function {function!r}, which the glue's DEFS do not define")
        return f

    def checks(r: dict) -> dict:
        loaded = checks_data.checks_of(field(r, "data"), code, sources)
        give_types(loaded.types)
        handle = checks_handle(loaded)
        handle({"op": "hello", "protocol": PROTOCOL})
        answering[:] = [handle]
        return described_code(loaded)

    def after_checks(op: str):
        def answer(r: dict) -> dict:
            if not answering:
                raise MalformedRequest(f"{op} asks about the checks; send checks first, carrying the checks data")
            return answering[0](r)
        return answer

    requests = {"checks": checks, **{op: after_checks(op) for op in CHECKS_REQUESTS}}
    return request_handler(None, requests, list(requests),
                           lambda r: {"error": f"protocol {PROTOCOL} has no request {r.get('op')!r} about the checks"}, {})
