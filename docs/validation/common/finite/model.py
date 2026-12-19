"""The parts a finite-mode model gives (MODEL_ja.md), and the built-in binding.

A model gives parts only; the drivers in ../../<n>/finite assemble them.
A state is a tuple whose first element is its state ID here; a model says so by state_id.
"""
from dataclasses import dataclass
from typing import Callable, Hashable

TAU = "tau"
TICK = "tick"

# An event pattern is TAU, TICK, (c,) for an event without a field,
# (c, "?") for a receive field, (c, "!", v) for a send field of a literal or a DEFS constant,
# (c, "!") for a send field whose value the model's send gives, or Hidden(u) for a hidden u.
# An event (FDR's Event) is TAU, TICK, (c,), (c, v) or Hidden(b).


@dataclass(frozen=True)
class Hidden:
    """PTau (Some u) and ETau (Some b) of Model_Spec: an internal event pattern or event that keeps its original."""
    event: object


def internal(b) -> bool:
    """An event is internal when its outermost constructor is a tau, whatever it holds."""
    return b == TAU or isinstance(b, Hidden)


@dataclass(frozen=True)
class Leaf:
    """Model_Spec's Leaf: a part of a guard that no operator on booleans makes, by its position in the leaves."""
    index: int


@dataclass(frozen=True)
class Op:
    """Model_Spec's Op: a use of an operator on booleans; value gives its value from the list of those of its operands."""
    value: Callable[[list], bool]
    operands: tuple


def _negation(bs):
    return not bs[0]


def And(operands: tuple) -> Op:
    return Op(all, operands)


def Or(operands: tuple) -> Op:
    return Op(any, operands)


def Not(operand) -> Op:
    return Op(_negation, (operand,))


@dataclass
class Model:
    init: Callable[[], list]                         # init_finite: [s]
    state_id: Callable[[Hashable], Hashable]         # state_id: s -> state ID
    edges: list                                      # edges: [(state ID, edge, state ID or None)]
    name: Callable[[Hashable], str]                  # name: edge -> edge name
    pattern: Callable[[Hashable], object]            # pattern: edge -> event pattern
    inputs: dict                                     # input_finite_c: [v], one per channel, no pre-state
    guard: Callable[[Hashable, Hashable, object], bool]       # guard_finite: e -> s -> bound -> bool
    leaves: Callable[[Hashable, Hashable, object], list]      # leaves_finite
    guard_tree: Callable[[Hashable], object]                  # the tree of the operators on booleans of an edge's guard
    trans: Callable[[Hashable, Hashable, object], list]       # trans_finite: e -> s -> bound -> [s']
    send: Callable[[Hashable, Hashable], object] = None       # send_finite: e -> s -> v
    start_edge: Hashable = None                               # start_edge: the start edge, not in edges


def names_distinct(m: Model) -> bool:
    """Model_Spec's names_distinct: the start edge and the edges of the edge enumerator have distinct names."""
    names = [m.name(m.start_edge)] + [m.name(e) for _, e, _ in m.edges]
    return len(names) == len(set(names))


def out_edges(m: Model, s) -> list:
    """The edges leaving s: the edges whose source is the state ID of s."""
    sid = m.state_id(s)
    return [e for src, e, _ in m.edges if src == sid]


def pattern_events_finite(m: Model, u, send) -> list:
    """The built-in binding (Model_Spec's pattern_events_finite): the events an event pattern stands for.
    A send is bound to the value send() gives, which is called for a send alone."""
    if isinstance(u, Hidden):
        return [Hidden(b) for b in pattern_events_finite(m, u.event, send)]
    if u in (TAU, TICK) or len(u) == 1:
        return [u]
    if u[1] == "?":
        return [(u[0], v) for v in m.inputs[u[0]]]
    if len(u) == 2:
        return [(u[0], send())]
    return [(u[0], u[2])]
