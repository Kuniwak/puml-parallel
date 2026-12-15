"""The parts a finite-mode model gives (MODEL_ja.md), and the built-in binding.

A model gives parts only; the drivers in ../../<n>/finite assemble them.
A state is a tuple whose first element is its state ID here; a model says so by state_id.
"""
from dataclasses import dataclass
from typing import Callable, Hashable

TAU = "tau"
TICK = "tick"

# An unbound event is TAU, TICK, (c,) for an event without a value,
# (c, "?") for a receive, or (c, "!", v) for a send of a literal or a DEFS constant.
# A bound event is TAU, TICK, (c,) or (c, v).


@dataclass(frozen=True)
class And:
    operands: tuple


@dataclass(frozen=True)
class Or:
    operands: tuple


@dataclass(frozen=True)
class Not:
    operand: object


@dataclass(frozen=True)
class Leaf:
    index: int


@dataclass
class Model:
    init: Callable[[], list]                         # init_finite: [s]
    states: list                                     # states: [state ID]
    decl: Callable[[Hashable], list]                 # decl: state ID -> [(name, type)]
    state_id: Callable[[Hashable], Hashable]         # state_id: s -> state ID
    edges: list                                      # edges: [(state ID, edge, state ID or None)]
    label: Callable[[Hashable], tuple]               # label: edge -> ([edge name], unbound event)
    inputs: dict                                     # input_finite_c: [v], one per channel, no pre-state
    guard: Callable[[Hashable, Hashable, object], bool]       # guard_finite: e -> s -> bound -> bool
    leaves: Callable[[Hashable, Hashable, object], list]      # leaves_finite
    guard_tree: Callable[[Hashable], object]                  # the connective tree of an edge's guard
    guard_json: Callable[[Hashable, list], bool]              # guard_json_finite: e -> [json] -> bool
    trans: Callable[[Hashable, Hashable, object], list]       # trans_finite: e -> s -> bound -> [s']


def out_edges(m: Model, s) -> list:
    """The edges leaving s, from the graph API."""
    sid = m.state_id(s)
    return [e for src, e, _ in m.edges if src == sid]


def bind(m: Model, u) -> list:
    """The built-in binding: the bound events an unbound event stands for (it needs no state)."""
    if u in (TAU, TICK) or len(u) == 1:
        return [u]
    if u[1] == "?":
        return [(u[0], v) for v in m.inputs[u[0]]]
    return [(u[0], u[2])]
