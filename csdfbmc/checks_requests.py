"""The requests of the evaluator protocol about the checks module
(csdfbmc.protocol): a glue's handler and a checks module together answer
what a walk run outside Python asks of both, as the walk in Python
computes it (csdfbmc.explore).
"""
from __future__ import annotations

from typing import Iterable

from csdfbmc.checks import Checks, broken_invariants, ghosts_after, reads
from csdfbmc.environment import over
from csdfbmc.meaning import applied_value
from csdfbmc.protocol import Handle
from csdfbmc.values import OnDemandRecord, Sample, beyond_samples, freeze, listable, record_parts, samples_in

# The requests about the checks module, in the order hello lists them.
REQUESTS = ("checks", "decide", "apply", "ghosts", "invariants")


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


def checks_handler(glue: Handle, checks: Checks) -> Handle:
    """The Handle of glue that also answers the requests about checks."""
    greeted: list[bool] = []
    # What ENVIRONMENT gives; a function it leaves to --env is decided by
    # nothing here, and the walk gives it.
    decide = over(checks.environment, {}).decide

    def handle(request: dict) -> dict:
        op = request.get("op")
        if op not in REQUESTS:
            answer = glue(request)
            if op == "hello" and "error" not in answer:
                greeted[:] = [True]
                return dict(answer, supports=list(answer.get("supports", [])) + list(REQUESTS))
            return answer
        if not greeted:
            return {"error": "say hello first: the protocol is agreed on by hello"}
        try:
            if op == "checks":
                return describe(checks)
            if op == "decide":
                return {"results": [decide(request["function"], tuple(vs)) for vs in request["values"]]}
            if op == "apply":
                return {"results": [applied_value(checks.environment, request["function"], tuple(vs)) for vs in request["values"]]}
            if op == "ghosts":
                return {"results": [list(ghosts_after(checks, request["event"], env)) for env in request["envs"]]}
            if op == "invariants":
                return {"results": [broken_invariants(checks, env) for env in request["envs"]]}
        except Exception as e:  # what the checks module raised is the answer, reported with it
            return {"error": f"{type(e).__name__}: {e}"}
        return {"error": f"no request {op!r}"}
    return handle
