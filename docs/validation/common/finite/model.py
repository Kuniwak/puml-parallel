"""The parts a finite-mode model gives, and an example model.

A model gives parts only; the drivers in ../../<n>/finite assemble them.
"""
from dataclasses import dataclass
from typing import Callable, Hashable

TAU = "tau"
TICK = "tick"

# An unbound event is TAU, TICK, (c,) for an event without a value,
# (c, "?") for a receive, or (c, "!", v) / (c, ".", v) for a send.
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
    init: Callable[[], list]                      # init_finite
    events: Callable[[Hashable], list]            # events_finite: s -> [(edge, unbound)]
    inputs: dict                                  # input_finite_c: s -> [v], one per channel
    guard: Callable[[str, Hashable, object], bool]          # guard_finite
    leaves: Callable[[str, Hashable, object], list]         # leaves_finite
    guard_tree: Callable[[str], object]           # the connective tree of an edge's guard
    trans: Callable[[str, Hashable, object], list]          # trans_finite: e -> s -> b -> [s']


def bind(m: Model, s, u) -> list:
    """The bound events an unbound event stands for in s."""
    if u in (TAU, TICK) or len(u) == 1:
        return [u]
    if u[1] == "?":
        return [(u[0], v) for v in m.inputs[u[0]](s)]
    return [(u[0], u[2])]


# ---- An example: a coin box ------------------------------------------------
# Idle(n) --coin?x [x > 0 and n + x <= 3] / n' = n + x--> Idle
# Idle(n) --vend [n >= 2] / n' = n - 2--> Done
# Idle(n) --tau [n == 3] / n' = 0--> Idle          (an internal refund)
# Done(n) --tick--> (end)

def _events(s):
    loc, _ = s
    if loc == "Idle":
        return [("e_coin", ("coin", "?")), ("e_vend", ("vend",)), ("e_refund", TAU)]
    return [("e_end", TICK)]


def _leaves(e, s, b):
    _, n = s
    if e == "e_coin":
        x = b[1]
        return [x > 0, n + x <= 3]
    if e == "e_vend":
        return [n >= 2]
    if e == "e_refund":
        return [n == 3]
    return []


_TREES = {"e_coin": And((Leaf(0), Leaf(1))), "e_vend": Leaf(0),
          "e_refund": Leaf(0), "e_end": And(())}


def _guard(e, s, b):
    _, n = s
    if e == "e_coin":
        x = b[1]
        return x > 0 and n + x <= 3
    if e == "e_vend":
        return n >= 2
    if e == "e_refund":
        return n == 3
    return True


def _trans(e, s, b):
    _, n = s
    if e == "e_coin":
        return [("Idle", n + b[1])]
    if e == "e_vend":
        return [("Done", n - 2)]
    if e == "e_refund":
        return [("Idle", 0)]
    return []  # tick has no post-state


coin_box = Model(
    init=lambda: [("Idle", 0)],
    events=_events,
    inputs={"coin": lambda s: [1, 2]},
    guard=_guard,
    leaves=_leaves,
    guard_tree=lambda e: _TREES[e],
    trans=_trans,
)
