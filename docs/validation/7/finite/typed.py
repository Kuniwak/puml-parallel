"""A finite-mode model with the types its diagram declares, the DEFS definitions a driver links, and the JSON of
events and states (DRIVER_JSON_ja.md's VisibleEvent and State).

A driver reaches DEFS through a Defs only, by the names of DEFS_ja.md's name table (to_json_<T>, from_json_<T>,
is_symmetric_<T>) and of DRIVER_ja.md's for the model extension file (csdf_monitor_init, csdf_monitor, csdf_monitor_reads, csdf_objective), so
that a test sees which names it needs.

A type is a type name or a builtin type with type arguments, ("tuple", a, b) or ("dict", k, v). A value is serialized
and deserialized by the definitions of its declared type: those DEFS names for a type name, and for a builtin type
those made of the definitions of its type arguments, which have no name (BUILTIN_ja.md#組み込み型の-json).
"""
from dataclasses import dataclass

import load  # noqa: F401  (the import path)
from builtin_json import ordered, repeated
from model import TAU, TICK, Hidden, Model


class Missing(Exception):
    """A definition the driver needs is neither in DEFS nor in the model extension file: the build that links them fails."""


class Defs:
    """The definitions of DEFS and of the model extension file linked with a driver; it records the names the driver asks for."""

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


def serializer(defs, ty):
    """The serialize of the type ty."""
    if isinstance(ty, tuple) and ty[0] == "tuple":
        a, b = serializer(defs, ty[1]), serializer(defs, ty[2])
        return lambda v: [a(v[0]), b(v[1])]
    if isinstance(ty, tuple) and ty[0] == "dict":
        k, x = serializer(defs, ty[1]), serializer(defs, ty[2])
        return lambda v: ordered([[k(key), x(val)] for key, val in v.items()])
    return defs("to_json_" + ty)


def deserializer(defs, ty):
    """The deserialize of the type ty."""
    if isinstance(ty, tuple) and ty[0] == "tuple":
        a, b = deserializer(defs, ty[1]), deserializer(defs, ty[2])
        return lambda j: (a(j[0]), b(j[1]))
    if isinstance(ty, tuple) and ty[0] == "dict":
        k, x = deserializer(defs, ty[1]), deserializer(defs, ty[2])

        def from_pairs(j):
            if repeated(j):
                raise ValueError("no JSON of a dict: two pairs of one key")
            return {k(key): x(val) for key, val in j}
        return from_pairs
    return defs("from_json_" + ty)


def type_names(ty):
    """The type names in the type ty."""
    if isinstance(ty, tuple):
        return type_names(ty[1]) | type_names(ty[2])
    return {ty}


def event_json(t, defs, b):
    if b == TICK:
        return {"type": "TICK"}
    if len(b) == 1:
        return {"type": "EVENT", "name": b[0]}
    return {"type": "CHANNEL", "name": b[0], "value": serializer(defs, t.channel_types[b[0]])(b[1])}


def event_of(t, defs, j):
    if j["type"] == "TICK":
        return TICK
    if j["type"] == "EVENT":
        return (j["name"],)
    return (j["name"], deserializer(defs, t.channel_types[j["name"]])(j["value"]))


def any_event_json(t, defs, b):
    """The JSON of the event b, internal or not (DIFFTEST_JSON_ja.md's Event)."""
    if b == TAU:
        return {"type": "TAU"}
    return {"type": "TAU", "original": event_json(t, defs, b.event)} if isinstance(b, Hidden) else event_json(t, defs, b)


def any_event_of(t, defs, j):
    if j["type"] != "TAU":
        return event_of(t, defs, j)
    return Hidden(event_of(t, defs, j["original"])) if "original" in j else TAU


def state_json(t, defs, s):
    sid, vs = t.model.state_id(s), t.vars_of(s)
    return {"state_id": sid, "vars": {v: serializer(defs, ty)(vs[v]) for v, ty in t.var_types[sid].items()}}


def state_of(t, defs, j):
    sid = j["state_id"]
    return t.make_state(sid, {v: deserializer(defs, ty)(j["vars"][v]) for v, ty in t.var_types[sid].items()})


def unbound(t, s):
    """The state variables of the state's state ID that the state has no value for (MODEL_ja.md#意味論), in the order
    the state declares them."""
    has = t.vars_of(s)
    return [v for v in t.var_types[t.model.state_id(s)] if v not in has]
