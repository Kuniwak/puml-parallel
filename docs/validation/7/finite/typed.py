"""A finite-mode model with the types its diagram declares, the DEFS definitions a driver links, and the JSON of
events and states (GUARD_JUDGE_JSON_ja.md's VisibleEvent, DRIVER_ja.md's state object).

A driver reaches DEFS through a Defs only, by the names of DEFS_ja.md's name table (to_json_<T>, from_json_<T>,
monitor_<m>, monitor_reads_<m>, is_symmetric_<T>, objective_<o>), so that a test sees which names it needs.
"""
from dataclasses import dataclass

import load  # noqa: F401  (the import path)
from model import TICK, Model


class Missing(Exception):
    """A definition the driver needs is not in DEFS: the build that links them fails."""


class Defs:
    """The DEFS definitions linked with a driver; it records the names the driver asks for."""

    def __init__(self, table):
        self.table, self.used = dict(table), set()

    def __call__(self, name):
        self.used.add(name)
        if name not in self.table:
            raise Missing(name)
        return self.table[name]

    def has(self, name):
        """Whether an optional definition is there; asking counts as using its name."""
        self.used.add(name)
        return name in self.table


@dataclass
class Typed:
    model: Model
    channel_types: dict   # channel -> type name
    var_types: dict       # state ID -> {state variable: type name}
    vars_of: object       # state -> {state variable: value}, the variables the state has a value for
    make_state: object    # (state ID, {state variable: value}) -> state


def event_json(t, defs, b):
    if b == TICK:
        return {"end": True}
    if len(b) == 1:
        return {"event": b[0]}
    return {"channel": b[0], "value": defs("to_json_" + t.channel_types[b[0]])(b[1])}


def event_of(t, defs, j):
    if j.get("end"):
        return TICK
    if "event" in j:
        return (j["event"],)
    return (j["channel"], defs("from_json_" + t.channel_types[j["channel"]])(j["value"]))


def state_json(t, defs, s):
    sid, vs = t.model.state_id(s), t.vars_of(s)
    return {"state_id": sid, "vars": {v: defs("to_json_" + ty)(vs[v]) for v, ty in t.var_types[sid].items()}}


def state_of(t, defs, j):
    sid = j["state_id"]
    return t.make_state(sid, {v: defs("from_json_" + ty)(j["vars"][v]) for v, ty in t.var_types[sid].items()})


def unbound(t, s):
    """The state variables of the state's state ID that the state has no value for (MODEL_ja.md#意味論), in the order
    the state declares them."""
    has = t.vars_of(s)
    return [v for v in t.var_types[t.model.state_id(s)] if v not in has]
