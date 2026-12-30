"""The components a finite-mode model gives (MODEL_ja.md), and the event patterns they are written from.

A model gives parts only; the drivers in ../../<n>/finite assemble them.
A state is a tuple whose first element is its state ID here; a model says so by state_id.
"""
import copy
from dataclasses import dataclass
from types import SimpleNamespace
from typing import Callable, Hashable

TAU = "tau"
TICK = "tick"

# An event pattern is TAU, TICK, (c,) for an event without a field,
# (c, "?") for a receive field, (c, "!", v) for a send field of a literal or a DEFS constant,
# (c, "!") for a send field whose value the model's send gives, or Hidden(u) for a hidden u.
# An event (FDR's Event) is TAU, TICK, (c,), (c, v) or Hidden(b).


@dataclass(frozen=True)
class Hidden:
    """An event pattern tau with an original, and Tau (Some b) of Model_Spec: both internal, keeping the original."""
    event: object


def internal(b) -> bool:
    """An event is internal when its outermost constructor is a tau, whatever its original."""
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


def _implication(bs):
    return not bs[0] or bs[1]


def And(operands: tuple) -> Op:
    return Op(all, operands)


def Or(operands: tuple) -> Op:
    return Op(any, operands)


def Not(operand) -> Op:
    return Op(_negation, (operand,))


def Implies(premise, conclusion) -> Op:
    return Op(_implication, (premise, conclusion))


@dataclass
class Model:
    """The components of a finite-mode model. The fields pattern, inputs and send are no components: is_event and events
    are written from them, as a glue writes these from the diagram and DEFS. Nor is leaf_texts, which only reports show."""
    init: Callable[[], list]                         # init_finite: [s]
    state_id: Callable[[Hashable], Hashable]         # state_id: s -> state ID
    edges: list                                      # edges: [(state ID, edge, state ID or None)]
    name: Callable[[Hashable], str]                  # name: edge -> edge name
    pattern: Callable[[Hashable], object]            # edge -> event pattern
    inputs: dict                                     # the input enumerators of DEFS: channel -> [v]
    guard: Callable[[Hashable, Hashable, object], bool]       # guard_finite: e -> s -> bound -> bool
    leaves: Callable[[Hashable, Hashable, object], list]      # leaves_finite
    guard_tree: Callable[[Hashable], object]                  # the tree of the operators on booleans of an edge's guard
    leaf_texts: Callable[[Hashable], list]                    # what emit embeds: e -> the texts of the leaves of its guard
    trans: Callable[[Hashable, Hashable, object], list]       # trans_finite: e -> s -> bound -> [s']
    send: Callable[[Hashable, Hashable], object] = None       # the value of the send expression: e -> s -> v
    start_edge: Hashable = None                               # start_edge: the start edge, not in edges
    hints: Callable[[Hashable], tuple] = None                 # reads_finite and writes_finite: e -> ([x], [x])
    var_of: Callable[[Hashable], dict] = lambda s: {"state": s}
    # var_of: s -> the state variables with a value -> the value. By default the whole state is the value of one variable
    dict_of: Callable[[object], dict] = lambda v: None        # dict_of: v -> the entries of a dictionary, None for another value
    local_id: Callable[[object], str] = lambda v: None        # local_id: v -> the local state ID of a local state, None for another value
    put_entry: Callable[[str, object, object, Hashable], Hashable] = lambda x, k, y, s: None
    # put_entry_finite: x -> k -> y, None to remove the entry -> s -> s', None when there is no such state

    def is_event(self, e, s, b) -> bool:
        """The event judge (is_event): whether b is an event of the edge e at the pre-state s."""
        return stands_for(self.pattern(e), b, lambda: self.send(e, s))

    def vars(self, s) -> list:
        """The variable enumerator (vars_finite): the state variables of s."""
        return list(self.var_of(s))

    def keys(self, d) -> list:
        """The key enumerator (keys_finite): the keys of the entries of the dictionary d."""
        return list(self.dict_of(d))

    def events(self, e, s) -> list:
        """The event enumerator (events_finite): the events of e at s that the finite mode tries."""
        return tried_events(self.pattern(e), self.inputs, lambda: self.send(e, s))


def no_leaf_texts(e) -> list:
    """The leaf_texts of a model whose guards no report shows."""
    return []


def names_distinct(m: Model) -> bool:
    """Model_Spec's names_distinct: the start edge and the edges of the edge enumerator have distinct names."""
    names = [m.name(m.start_edge)] + [m.name(e) for _, e, _ in m.edges]
    return len(names) == len(set(names))


def out_edges(m: Model, s) -> list:
    """The edges leaving s: the edges whose source is the state ID of s."""
    sid = m.state_id(s)
    return [e for src, e, _ in m.edges if src == sid]


def stands_for(u, b, send) -> bool:
    """Whether the event pattern u stands for the event b (the table of MODEL_ja.md). send() gives the value of the
    send expression in the pre-state, and is called for a send whose value is no literal alone."""
    if isinstance(u, Hidden):
        return isinstance(b, Hidden) and stands_for(u.event, b.event, send)
    if u in (TAU, TICK) or len(u) == 1:
        return b == u
    if not isinstance(b, tuple) or len(b) != 2 or b[0] != u[0]:
        return False
    return u[1] == "?" or b[1] == (send() if len(u) == 2 else u[2])


def tried_events(u, inputs, send) -> list:
    """The events of the event pattern u that the finite mode tries: for a receive, one per value of the input
    enumerator of its channel, in its order, and else the only event u stands for."""
    if isinstance(u, Hidden):
        return [Hidden(b) for b in tried_events(u.event, inputs, send)]
    if u in (TAU, TICK) or len(u) == 1:
        return [u]
    if u[1] == "?":
        return [(u[0], v) for v in inputs[u[0]]]
    return [(u[0], send() if len(u) == 2 else u[2])]


def trying(m, given):
    """The model m whose event enumerator gives the given events too, each at the edges and the pre-states where the event
    judge says it is an event of the edge. The finite mode with them stays within the infinite mode
    (Model_Proofs.thy: trying_within_infinite)."""
    out, given = copy.copy(m), list(dict.fromkeys(given))

    def events(e, s):
        tried = m.events(e, s)
        return tried + [b for b in given if b not in tried and m.is_event(e, s, b)]
    out.events = events
    return out


COMPONENTS = ("init", "state_id", "edges", "start_edge", "name", "is_event", "events", "guard", "leaves", "guard_tree",
              "trans", "hints", "var_of", "dict_of", "local_id", "vars", "keys", "put_entry")
EMBEDDED = ("leaf_texts",)  # what emit embeds in the model beside its components


def components(m: Model) -> SimpleNamespace:
    """The components of m and what emit embeds alone, as a driver gets them: without the event patterns, the input
    enumerators and the send expressions m writes its event judge and its event enumerator from."""
    return SimpleNamespace(**{c: getattr(m, c) for c in COMPONENTS + EMBEDDED})
