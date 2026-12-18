"""The parts a finite-mode model gives (MODEL_ja.md), and the built-in binding.

A model gives parts only; the drivers in ../../<n>/finite assemble them.
A state is a tuple whose first element is its state ID here; a model says so by state_id.
"""
from dataclasses import dataclass, field
from typing import Callable, Hashable

TAU = "tau"
TICK = "tick"

# An event pattern is TAU, TICK, (c,) for an event without a field,
# (c, "?") for a receive field, (c, "!", v) for a send field of a literal or a DEFS constant,
# (c, "!") for a send field whose value the model's send gives, Hidden(u) for a hidden u,
# or PInst(d, u) for the event pattern u of an instance of the dictionary d.
# An event (FDR's Event) is TAU, TICK, (c,), (c, v), Hidden(b) or Inst(k, b).


@dataclass(frozen=True)
class Hidden:
    """PTau (Some u) and Tau (Some b) of Model_Spec: an internal event pattern or event that keeps its original."""
    event: object


@dataclass(frozen=True)
class PInst:
    """PInst d u of Model_Spec: the event pattern u of an instance of the dictionary d."""
    dict: str
    event: object


@dataclass(frozen=True)
class Inst:
    """Inst k b of Model_Spec: the event b of the instance with the key k."""
    key: object
    event: object


def internal(b) -> bool:
    """An event is internal when its outermost constructor is a tau, whatever it holds."""
    return b == TAU or isinstance(b, Hidden)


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
    state_id: Callable[[Hashable], Hashable]         # state_id: s -> state ID
    edges: list                                      # edges: [(state ID, edge, state ID or None)]
    label: Callable[[Hashable], tuple]               # label: edge -> (edge name, event pattern)
    inputs: dict                                     # input_finite_c: [v], one per channel, no pre-state
    guard: Callable[[Hashable, Hashable, object], bool]       # guard_finite: e -> s -> bound -> bool
    leaves: Callable[[Hashable, Hashable, object], list]      # leaves_finite
    guard_tree: Callable[[Hashable], object]                  # the connective tree of an edge's guard
    trans: Callable[[Hashable, Hashable, object], list]       # trans_finite: e -> s -> bound -> [s']
    send: Callable[[Hashable, Hashable, tuple], object] = None  # send_finite: e -> s -> keys -> v
    keys: dict = field(default_factory=dict)                  # keys_finite_d: [k], one per dictionary


def out_edges(m: Model, s) -> list:
    """The edges leaving s: the edges whose source is the state ID of s."""
    sid = m.state_id(s)
    return [e for src, e, _ in m.edges if src == sid]


def pattern_events_finite(m: Model, u, send, ks=()) -> list:
    """The built-in binding (Model_Spec's pattern_events_finite): the events an event pattern stands for, ks being the keys bound
    so far, the outer instance's key first. A send is bound to the value send gives from ks."""
    if isinstance(u, Hidden):
        return [Hidden(b) for b in pattern_events_finite(m, u.event, send, ks)]
    if isinstance(u, PInst):
        return [Inst(k, b) for k in m.keys[u.dict] for b in pattern_events_finite(m, u.event, send, ks + (k,))]
    if u in (TAU, TICK) or len(u) == 1:
        return [u]
    if u[1] == "?":
        return [(u[0], v) for v in m.inputs[u[0]]]
    if len(u) == 2:
        return [(u[0], send(ks))]
    return [(u[0], u[2])]
