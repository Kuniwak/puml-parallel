"""The walk over the product of control states and valuations."""
from __future__ import annotations

import dataclasses
import functools
import inspect
import itertools
import math
import sys
from collections.abc import Callable, Iterable, Iterator, Mapping
from contextlib import contextmanager
from dataclasses import dataclass, field

from csdfbmc.checks import ANY, CheckError, Checks, broken_invariants_each, ghosts_after_each
from csdfbmc.environment import Environment
from csdfbmc.formula import Evaluator, GuardTally, Missing, PostError, Tally, solve
from csdfbmc.meaning import Answers, AtomMeaning, apply_given
from csdfbmc.model import AnyValue, Bound, Builtin, Diagram, Edge, Exists, Free, Index, Lit, conjuncts, free_names, family_of_state, input_functions, observed_by_state, show
from csdfbmc.determine import Keyed, Witness, blocked, decides_early, determine, draws, keyed, part_reads, place, unasked, witness
from csdfbmc.product import entry_levels, joined, keys_among, pruned_product
from csdfbmc.progress import unsaid
from csdfbmc.protocol import ClientLike, EvaluatorError
from csdfbmc.stopping import interrupted, never
from csdfbmc.values import LEFT_OUT, FrozenMap, Rec, UnlistableType, Interner, Strict, kind_key, samples_in, beyond_samples, decode, encode, freeze, is_value_of, listable, record_parts, same_value, visible

# (state id, values of its variables in declaration order, values of the ghosts),
# a Strict, so that states holding 1 and True are two states.
State = Strict

# The transitions of a state the walk takes, chosen from those enabled:
# (state, its transitions, whether a state was met) -> the transitions taken.
Ample = Callable[[State, list, Callable[[State], bool]], list]


# The state a state is stored by, the same for every state the walk takes
# as one.
Canonical = Callable[[State], State]


@contextmanager
def answering_for(where: str):
    """What the glue or the checks module cannot answer while the walk
    asks of where, said as where's."""
    try:
        yield
    except (EvaluatorError, CheckError) as err:
        raise type(err)(f"{where}: {err}") from err


def as_met(state: State) -> State:
    """The state itself: the walk stores every state apart."""
    return state


def every_transition(state: State, transitions: list, known: Callable[[State], bool]) -> list:
    """Takes every transition: the walk unreduced."""
    return transitions


@dataclass
class Result:
    states: list[State]
    # parents: state -> (previous state, event as taken, the edge) or None for
    # an initial state.
    parents: dict[State, tuple[State, str, "Edge"] | None]
    deadlocks: list[State]
    tau_cycles: list[list[State]]
    truncated: bool
    bound: int
    # environment: the given functions of the environment, and
    # the functions it decided an atom by (csdfbmc.environment); what a run
    # needs to be reproduced.
    environment: dict
    violations: list[tuple[str, State]] = field(default_factory=list)
    avoiding_cycles: list[list[State]] = field(default_factory=list)
    avoid: str | None = None
    ghost_names: tuple[str, ...] = ()
    # empty_posts: (state, event as taken) where the guard held but the post
    # admitted no successor: a clause that cannot be satisfied from this
    # state, or clauses that disagree.
    empty_posts: list[tuple[State, str]] = field(default_factory=list)
    # stopped_early: the walk stopped at the first finding (first=True).
    stopped_early: bool = False
    # stopped_by: the signal the walk was stopped by (csdfbmc.stopping),
    # what it found until then reported; None when it was not.
    stopped_by: str | None = None
    # bound_reached: states with no way out that a value beyond a sample
    # (csdfbmc.values.sample) gives one, with the witness, the step it
    # enables or "the end edge": the bound, not the diagram, ends them, so
    # they are not deadlocks.
    bound_reached: list[tuple[State, str]] = field(default_factory=list)
    # left_out: the variables the cone of influence left out, each kept
    # at csdfbmc.values.LEFT_OUT.
    left_out: tuple[str, ...] = ()
    # removed: the variables each pass removed from the diagram, by its
    # name (Diagram.removed): not in the model, rather than absent.
    removed: dict[str, list[str]] = field(default_factory=dict)
    # stats: per edge, what the walk took (EdgeStats.to_json), the most
    # valuations checked first; None unless asked for.
    stats: list[dict] | None = None
    # stuck: for the first deadlock of each shape (groups), why each edge
    # out of it takes no step (Explorer.why_stuck); none when a signal
    # stopped the walk, which asks the glue nothing more.
    stuck: dict[State, list[dict]] = field(default_factory=dict)

    def trace_to(self, state: State) -> list[str]:
        """The events from the start state to state, as the walk first reached it."""
        events: list[str] = []
        while self.parents[state] is not None:
            state, event, _ = self.parents[state]
            events.append(event)
        return list(reversed(events))

    def replay_to(self, state: State) -> dict:
        """What a REPL needs to walk to state: the initial values and, per
        step, the edge taken (its event text, source, destination and line)
        and the values of the state it leads to, as JSON."""
        steps = []
        while self.parents[state] is not None:
            prev, _, edge = self.parents[state]
            steps.append({"event": edge.event, "src": edge.src, "dst": edge.dst, "line": edge.line,
                          "values": [encode(v) for v in state[1]]})
            state = prev
        steps.reverse()
        return {"initial": [encode(v) for v in state[1]], "steps": steps}

    def to_json(self) -> dict:
        def st(s: State) -> dict:
            d = {"state": s[0], "values": [encode(v) for v in s[1]]}
            if self.ghost_names:
                d["ghosts"] = dict(zip(self.ghost_names, s[2]))
            return d

        def at(s: State) -> dict:
            return {"at": st(s), "trace": self.trace_to(s), "replay": self.replay_to(s)}
        return {
            "states": len(self.states),
            "truncated": self.truncated,
            "bound": self.bound,
            "deadlocks": [{**at(s), **({"stuck": self.stuck[s]} if s in self.stuck else {})} for s in self.deadlocks],
            "bound_reached": [{"witness": w, **at(s)} for s, w in self.bound_reached],
            "tau_cycles": [{"cycle": [st(s) for s in cycle], **at(cycle[0])} for cycle in self.tau_cycles],
            "violations": [{"invariant": name, **at(s)} for name, s in self.violations],
            "avoid": self.avoid,
            "avoiding_cycles": [{"cycle": [st(s) for s in cycle], **at(cycle[0])} for cycle in self.avoiding_cycles],
            "empty_posts": [{"event": label, **at(s)} for s, label in self.empty_posts],
            "environment": self.environment,
            "groups": self.groups(),
            "stopped_early": self.stopped_early,
            "stopped_by": self.stopped_by,
            "left_out": list(self.left_out),
            **({"removed": self.removed} if self.removed else {}),
            **({"stats": self.stats} if self.stats is not None else {}),
        }

    def groups(self) -> list[dict]:
        """The findings folded by shape, each with its count and the first
        (shortest) representative: deadlocks, and the states where the bound
        was reached, by (control state, the event that led there), broken invariants by (invariant, control state),
        empty posts by event, cycles by the set of control states they run
        through. In the order the first of each was met."""
        groups: dict[tuple, dict] = {}

        def add(key: tuple, make):
            g = groups.get(key)
            if g is None:
                g = make()
                g["count"] = 0
                groups[key] = g
            g["count"] += 1

        def last_event(s: State) -> str:
            p = self.parents[s]
            return p[2].name if p is not None else ""

        for s in self.deadlocks:
            add(("deadlock", s[0], last_event(s)), lambda s=s: {"kind": "deadlock", "at": s[0], "after": last_event(s), "trace": self.trace_to(s), "example": self.describe(s),
                                                                "stuck": self.stuck.get(s, [])})
        for s, w in self.bound_reached:
            add(("bound_reached", s[0], last_event(s)), lambda s=s, w=w: {"kind": "bound_reached", "at": s[0], "after": last_event(s), "witness": w,
                                                                          "trace": self.trace_to(s), "example": self.describe(s)})
        for name, s in self.violations:
            add(("violation", name, s[0]), lambda name=name, s=s: {"kind": "violation", "invariant": name, "at": s[0], "trace": self.trace_to(s), "example": self.describe(s)})
        for cycle in self.tau_cycles:
            states = tuple(sorted({c[0] for c in cycle}))
            add(("tau_cycle", states), lambda cycle=cycle, states=states: {"kind": "tau_cycle", "through": list(states), "trace": self.trace_to(cycle[0])})
        for cycle in self.avoiding_cycles:
            states = tuple(sorted({c[0] for c in cycle}))
            add(("avoiding_cycle", states), lambda cycle=cycle, states=states: {"kind": "avoiding_cycle", "avoid": self.avoid, "through": list(states), "trace": self.trace_to(cycle[0])})
        for s, label in self.empty_posts:
            event = label.split("(")[0]
            add(("empty_post", event, s[0]), lambda s=s, event=event: {"kind": "empty_post", "event": event, "at": s[0], "trace": self.trace_to(s)})
        return list(groups.values())

    def describe(self, s: State) -> str:
        text = f"{s[0]} {[encode(v) for v in s[1]]}"
        if self.ghost_names:
            text += " " + str(dict(zip(self.ghost_names, s[2])))
        return text


@dataclass(frozen=True)
class _Plan:
    """How the fields an event receives take their values
    (Explorer._field_plan). levels: (the field, or (field, key, …) for a
    part of one, the values it ranges over), in the event's order. steps: (the
    depth of the levels it reads, the place of its conjunct in the guard,
    the Bind it makes or None), in the guard's order. inside: how many
    leading steps the product asks. rest: the conjuncts of the guard none
    of those steps asks, in the guard's order, the caller's. shapes: the
    shape of the records of each field equalities bind parts of, a tuple of (key, the shape of the
    part when it is a record whose parts range or are bound one by one,
    None otherwise), in the order of the keys. last_part: the place of the last
    equality binding a part of each such field. ranged: each field that
    ranges, as ?name. records: for each field whose parts range though no
    equality binds one, its shape, of which its record is made from the
    values its parts take. draws: the map term each level a leading
    membership decides is drawn from, by its place in levels (draws).
    witness: the ∃ that draws levels from the entries of a map, or None
    (witness). keyed: the conjunct that draws the parts of a field from
    the keys of a map, or None (keyed). given: per @inputs of the guard,
    it and the levels of the fields it gives, in its order, which a state
    draws from its function's valuations (_input_levels); their levels in
    levels are empty. reads: the levels of the fields the inputs of an
    input function read, first among the levels."""
    levels: list
    steps: list
    inside: int
    rest: tuple
    shapes: dict
    last_part: dict
    ranged: frozenset
    records: dict
    draws: dict
    witness: Witness | None
    keyed: Keyed | None
    given: tuple
    reads: tuple

    def size(self, depth: int) -> int:
        """How many values the levels from depth on give in all, but those
        of the fields an input function gives, which a state draws, and
        those its inputs read, which the count of its valuations sums
        over."""
        drawn = {d for _, ds in self.given for d in ds} | set(self.reads)
        return math.prod(len(vs) for d, (_, vs) in enumerate(self.levels) if d >= depth and d not in drawn)


def _without_drawn(drawn: set[int], found_draws: dict, found_witness: Witness | None,
                   found_keyed: Keyed | None) -> tuple[dict, Witness | None, Keyed | None]:
    """The draws, the witness and the keyed conjunct of a plan, each left
    out where it would draw a level in drawn, which an input function's
    valuations draw instead."""
    return ({d: m for d, m in found_draws.items() if d not in drawn},
            None if found_witness is None or drawn & set(found_witness.levels) else found_witness,
            None if found_keyed is None or drawn & set(found_keyed.levels) else found_keyed)


def _any_shape(determined: set) -> tuple:
    """The shape of records of the type any whose parts at the paths
    determined are determined: the keys those paths go through, in their
    order."""
    shape: dict = {}
    for path in sorted(determined, key=len):
        if len(path) == 1:
            shape[path[0]] = None
        else:
            shape.setdefault(path[0], set()).add(path[1:])
    return tuple((k, None if below is None else _any_shape(below)) for k, below in shape.items())


def _assemble(name: tuple, shape: tuple, ranging: dict, bound: dict, so_far: bool = False) -> FrozenMap:
    """The record at name, (field, key, …), of its parts in shape that
    range, in ranging, or are bound, in bound, by their names, in the
    order of the keys of shape; a part whose shape is a record is
    assembled the same way. so_far: whether the steps are still binding
    the parts, so that a part whose shape is a record and that holds no
    part yet is left out."""
    items = []
    for k, sub in shape:
        n = name + (k,)
        if sub is not None:
            record = _assemble(n, sub, ranging, bound, so_far)
            if record or not so_far:
                items.append((k, record))
        elif n in ranging or n in bound:
            items.append((k, ranging[n] if n in ranging else bound[n]))
    return FrozenMap(items)


@dataclass
class EdgeStats:
    """What the walk took at one edge (csdfirbmc --stats).

    tried: the values of its fields in the full product the walk ranges
    over, enumerated or not. pruned: those of them dropped without being
    enumerated, because the guard's leading conjuncts rejected the values
    of the fields before them (Explorer._guarded_offers). pruned_by: how
    many of pruned each kind of pruning step dropped, by its kind: "edge",
    the edge dropped as a whole, before its fields range, by a test of the
    state no value of them passes (Explorer._dead); the kind of the
    conjunct that rejected them (conjunct_kind); "drawn", the values a
    level drawn from the keys or entries of a map
    leaves out. They add up to pruned. guard_evaluated:
    the conjuncts of the guard evaluated, of the values of some fields or
    of all of them. guard_held: the
    values the whole guard held of. checked: the valuations after the step
    checked against its post. successors: the successors they gave.
    ranged: what nothing determined, which ranged over its type, a field as
    ?name, a value after the step as the post names it."""
    tried: int = 0
    pruned: int = 0
    guard_evaluated: int = 0
    guard_held: int = 0
    checked: int = 0
    successors: int = 0
    ranged: set[str] = field(default_factory=set)
    # what each kind of pruning step dropped (pruned_by)
    pruned_by: dict[str, int] = field(default_factory=dict)

    def add(self, other: "EdgeStats") -> None:
        self.tried += other.tried
        self.pruned += other.pruned
        for k, n in other.pruned_by.items():
            self.pruned_by[k] = self.pruned_by.get(k, 0) + n
        self.guard_evaluated += other.guard_evaluated
        self.guard_held += other.guard_held
        self.checked += other.checked
        self.successors += other.successors
        self.ranged |= other.ranged

    def to_json(self, edge: Edge, index: int) -> dict:
        """What the edge took, the edge named and by its place among the
        diagram's edges, from 0, which tells apart edges named alike."""
        by = {k: n for k, n in self.pruned_by.items() if n > 0}
        if self.pruned != sum(by.values()):
            raise AssertionError(f"internal error: {edge.describe()} pruned {self.pruned}, but its kinds of pruning step {by} add up to {sum(by.values())}")
        return {"edge": edge.describe(), "index": index, "tried": self.tried, "pruned": self.pruned, "pruned_by": dict(sorted(by.items())), "guard_evaluated": self.guard_evaluated, "guard_held": self.guard_held, "checked": self.checked,
                "successors": self.successors, "ranged": sorted(self.ranged)}



def conjunct_kind(c, b) -> str:
    """The kind of the conjunct c of a guard, which b binds a field by or
    not, as EdgeStats.pruned_by counts what it rejected: "bound" for an
    equality binding a field, "atom", "exists", or the builtin's word
    without @."""
    if b is not None:
        return "bound"
    if isinstance(c, Builtin):
        return c.op
    if isinstance(c, Exists):
        return "exists"
    return "atom"


@dataclass
class _InputDraw:
    """What the input functions of a plan gave in a state
    (Explorer._input_levels): by the values of the fields their inputs
    read, at the levels reads, those values and the entries of the join."""
    reads: tuple
    cache: dict

    def count(self) -> int:
        """How many valuations they gave in all, summed over the values of
        the fields their inputs read."""
        return sum(len(entries) for _, _, _, entries in self.cache.values())

    def agreeing(self, prefix: tuple) -> int:
        """How many of the valuations agree with prefix on the levels it
        gives: of the fields the inputs read and those the valuations
        give."""
        n = 0
        for _, _, read, entries in self.cache.values():
            if any(r < len(prefix) and kind_key(v) != kind_key(prefix[r]) for r, v in zip(self.reads, read)):
                continue
            n += sum(1 for x in entries if all(kind_key(v) == kind_key(prefix[d]) for d, v in x.items() if d < len(prefix)))
        return n
@dataclass
class Expansion:
    """A state expanded (Explorer.expand). can_end is true when the state
    has a transition, so that a state with none is asked whether it can
    end only then; witness is the bound's (Explorer.bound_witness) of a
    state with no way out."""
    # (event name, event as taken, next state, edge, the values of its received fields)
    transitions: list[tuple[str, str, State, Edge, dict]]
    can_end: bool
    witness: str | None
    # The events as taken whose post admitted no successor.
    empty_posts: list[str]
    # The functions the environment decided, in order.
    decided: list[str]
    # What each edge took, by its index in the diagram; None unless asked for.
    stats: dict[int, EdgeStats] | None = None
    # The field values tried, those pruned and the valuations checked
    # (Explorer.tried, Explorer.pruned, Explorer.checked).
    tried: int = 0
    checked: int = 0
    pruned: int = 0


@dataclass
class Walk:
    """What the walk (Explorer.run) learnt so far: the states it met and in
    which order, how it reached each, its queue and how far it expanded it,
    and what it found."""
    # parents: state -> (previous state, event as taken, the edge) or None for
    # a start state.
    parents: dict[State, tuple[State, str, Edge] | None] = field(default_factory=dict)
    order: list[State] = field(default_factory=list)
    queue: list[State] = field(default_factory=list)
    # i: the states of the queue expanded.
    i: int = 0
    tau_next: dict[State, list[State]] = field(default_factory=dict)
    avoid_next: dict[State, list[State]] = field(default_factory=dict)
    deadlocks: list[State] = field(default_factory=list)
    bound_reached: list[tuple[State, str]] = field(default_factory=list)
    violations: list[tuple[str, State]] = field(default_factory=list)
    truncated: bool = False
    # met: a state as stored (its representative under symmetry) -> the
    # state the walk met first and expands.
    met: dict[State, State] = field(default_factory=dict)
    depth: dict[State, int] = field(default_factory=dict)
    # The posts that admitted no successor (Explorer.empty_posts).
    empty_posts: list[tuple[State, str]] = field(default_factory=list)
    stats: dict[int, EdgeStats] | None = None
    # The functions the environment decided, in order, and the values tried,
    # pruned and checked (Explorer.tried, Explorer.pruned, Explorer.checked),
    # when it was saved.
    decided: list[str] = field(default_factory=list)
    tried: int = 0
    checked: int = 0
    pruned: int = 0


class Explorer:
    """Enumerates the states a diagram can reach (docs/CLAUSE_DESIGN.md, O7).

    A step from a state takes an edge out of its control state: the fields
    the event receives range over their types in TYPES, except a field an
    equality builtin of the guard determines from the state and the fields
    determined before it, which is computed (Q5); the guard must hold; and
    the post gives the values after the step (csdfbmc.formula.solve). A sent
    field sends the value the step has bound.

    client is the glue every atom the environment does not declare is read
    through (csdfbmc.protocol.checked gives it); environment declares and
    decides the others (csdfbmc.environment). Before the walk, a declared
    function nothing gives is refused, listing every
    one, and so is a declared name that names no function of the diagram.

    avoid names an event; the walk then also reports every cycle among the
    reachable states that performs no transition of that event. Under a
    fairness assumption written as a finite bound (a resend count in the
    types), such a cycle is a livelock: a run that never gets to the event.
    within narrows those cycles to the control states named.

    checks is the checks module (csdfbmc.checks): the types, ghosts and
    invariants. A ghost update and an invariant see each instance as the map
    of its fields.

    left_out are the variables to leave out, those outside the cone of
    influence (csdfbmc.cone.left_out) or none: the walk keeps each at
    csdfbmc.values.LEFT_OUT.

    ample chooses, from the transitions of a state, those the walk takes
    (csdfbmc.por.PartialOrder.ample), or every_transition takes them all;
    it is given the state, its transitions and whether a state was met.

    canonical gives the state a state is stored by: one representative of
    its renamings of the symmetric IDs (csdfbmc.symmetry.Symmetry.canonical),
    which may refuse it, or as_met, the state itself.

    answers keeps the glue's answers (csdfbmc.meaning.Answers): a walk of
    the same diagram over other values shares them.
    """

    def __init__(self, diagram: Diagram, checks: Checks, client: ClientLike, *, environment: Environment,
                 max_states: int = 100_000, avoid: str | None = None, within: list[str] | None = None,
                 first: bool = False, left_out: tuple[str, ...],
                 ample: Ample, canonical: Canonical, stats: bool = False, answers: Answers | None = None):
        # Every keyword option as given, so that with_types passes each on,
        # one added later too.
        self._options = {k: v for k, v in locals().items() if k not in ("self", "diagram", "checks", "client")}
        self.d = diagram
        self.checks = checks
        self.environment = environment
        seen = observed_by_state(diagram.families)
        self.meaning = AtomMeaning(client, environment, checks.carrier, seen, answers)
        self.ev = Evaluator(self.meaning, checks.carrier, apply_given(environment.given, seen, self.meaning.answers),
                            family_of_state(diagram.families))
        self.max_states = max_states
        self.avoid = avoid
        self.within = set(within) if within else None
        # first stops the walk at the first deadlock or broken invariant;
        # cycles need the whole space and are not checked then.
        self.first = first
        self.ghost_names = tuple(checks.ghosts)
        self.empty_posts: list[tuple[State, str]] = []
        self.left_out = tuple(left_out)
        self.ample = ample
        self.canonical = canonical
        # stats: what each edge took, by its index, when asked for (EdgeStats).
        self.stats: dict[int, EdgeStats] | None = {} if stats else None
        # tried, pruned, checked: the field values the walk tried (EdgeStats),
        # those of them it pruned, and the valuations after a step it checked
        # against a post, summed over its edges (--progress).
        self.tried = self.pruned = self.checked = 0
        self._edge_index = {id(e): i for i, e in enumerate(diagram.edges)}
        # The plans of the edges' fields, by (state id, id of the edge).
        self._plans: dict = {}
        self._check_fields()
        # An any_value is read as an ∃, so _check_any_value says first what an any_value over
        # the type any is.
        self._check_any_value()
        self._check_exists()
        self._check_literals()
        self._check_environment()

    # -- before the walk ----------------------------------------------------------

    def _check_fields(self) -> None:
        """Refuses an edge that receives a field named like a variable of its
        states, over which it would bind, and one that sends a name its step
        does not bind: c!y sends a state variable before the step or a field
        the event receives."""
        for e in self.d.edges:
            for n in e.params:
                if n in self.d.vars[e.src] or n in self.d.vars[e.dst]:
                    raise KeyError(f"{e.event} at line {e.line} receives {n!r}, which names a state variable of {e.src} or {e.dst}")
            bound = set(self.d.vars[e.src]) | set(e.params)
            for n in e.sent:
                if n not in bound:
                    raise KeyError(f"{e.event} at line {e.line} sends {n!r}, which the step does not bind; it may send {sorted(bound)}")

    def _check_exists(self) -> None:
        """Refuses an ∃ over the type any, whose values the walk would have
        to enumerate (docs/CLAUSE_DESIGN.md, Types)."""
        clauses = [("the start edge", self.d.start_post)] + [(e.describe(), c) for e in self.d.edges for c in (e.guard, e.post)]
        clauses += [(f"the end edge from {x.src}", x.guard) for x in self.d.ends]
        for where, clause in clauses:
            for _, types in conjuncts(clause):
                if ANY in types:
                    raise PostError(f"{where}: an ∃ ranges over the type any, which constrains nothing and has no values "
                                    "to range over; bind it over a type TYPES gives")

    def _check_any_value(self) -> None:
        """Refuses an any_value over a type the walk cannot enumerate: one TYPES
        does not give, the type any, one never listed, and one that is or is
        built of a sample, which the walk never ranges an any_value over."""
        clauses = [("the start edge", self.d.start_post)] + [(e.describe(), c) for e in self.d.edges for c in (e.guard, e.post)]
        clauses += [(f"the end edge from {x.src}", x.guard) for x in self.d.ends]

        def within(where, clause):
            for c in clause:
                if not isinstance(c, Exists):
                    continue
                if isinstance(c, AnyValue):
                    t = c.type
                    reason = None
                    if t == ANY:
                        reason = "the type any has no values to range over"
                    elif t not in self.checks.types:
                        reason = f"no type {t!r} in TYPES; add it to TYPES"
                    elif not listable(self.checks.types[t]):
                        reason = f"{t} is an on_demand_record, whose records are never listed"
                    elif t in self.checks.samples:
                        reason = "TYPES gives a sample of it, and the walk does not range an any_value over a sample"
                    if reason:
                        raise PostError(f"{where}: an any_value ranges {show(c.var)} over the type {t!r}, whose values the walk cannot enumerate: {reason}")
                within(where, c.body)

        for where, clause in clauses:
            within(where, clause)

    def _check_literals(self) -> None:
        """Refuses @eq or @ne of a literal and a variable whose type cannot
        hold it: a state variable or a field, of the type the diagram
        declares of it, or a variable an ∃ binds, of its type, when the type
        lists every value it has and the literal is none of them. Such a
        comparison is a slip - 1.0 for 1, "1" for 1 - that would make the
        clause constant unnoticed. A type that is a sample may hold the
        literal beyond it, any holds every value, and a type TYPES does not
        declare is refused where it is needed."""
        clauses = [("the start edge", self.d.start_post, {})]
        clauses += [(e.describe(), c, {n: self.d.field_type(e, n) for _, n in e.fields}) for e in self.d.edges for c in (e.guard, e.post)]
        clauses += [(f"the end edge from {x.src}", x.guard, {}) for x in self.d.ends]
        samples = self.checks.samples
        for where, clause, fields in clauses:
            for c, types in conjuncts(clause):
                if not isinstance(c, Builtin) or c.op not in ("eq", "ne") or len(c.args) != 2:
                    continue
                for lit, other in (c.args, c.args[::-1]):
                    if not isinstance(lit, Lit):
                        continue
                    if isinstance(other, Free):
                        typed = self.d.types if other.primed or other.name not in fields else fields
                        name, t = other.name + ("'" if other.primed else ""), typed.get(other.name)
                    elif isinstance(other, Bound):
                        name, t = "the variable an ∃ binds", types[len(types) - 1 - other.index]
                    else:
                        continue
                    if t not in self.checks.types or t in samples:
                        continue
                    value = lit.value
                    if not is_value_of(self.checks.types[t], value):
                        raise ValueError(f"{where}: @{c.op} compares {name} with the literal {lit.text}, which no value of its type "
                                         f"{t!r} in TYPES is; write a value of the type, or add the value to it")

    def _check_environment(self) -> None:
        """Refuses what the environment cannot decide: a declared function
        nothing gives or a term applies, listing every one; a declared name
        that names no function of the diagram; and a function given as Python
        that does not take the atom's arguments."""
        applied = self.d.applied()
        arity = {**applied, **{a.function: len(a.args) for a, _, _ in self.d.atoms()}}
        unknown = [n for n in self.environment.declared if n not in arity]
        if unknown:
            raise ValueError(f"the environment declares {', '.join(map(repr, sorted(unknown)))}, which names no function of the diagram")
        for name, g in self.environment.given.items():
            if callable(g) and not _takes(g, arity[name]):
                n = arity[name]
                raise ValueError(f"{name!r} has {n} argument{'' if n == 1 else 's'}, but the function given takes other arguments; "
                                 "give a function of the arguments, in order")
        self.environment.check_decided(applied)

    # -- values ----------------------------------------------------------------

    def _before(self, state: State, params: dict | None = None) -> dict:
        sid, values, _ = state
        return {**dict(zip(self.d.vars[sid], values)), **(params or {})}

    def _ghost_env(self, state: State, params: dict | None = None) -> dict:
        env = dict(zip(self.ghost_names, state[2]))
        env.update((k, visible(v)) for k, v in self._before(state, params).items())
        return env

    def _ghosts_after_each(self, state: State, name: str, params: list[dict]) -> list[tuple]:
        """The ghosts after each step of the event name from state, one per
        valuation of params, asked of a glue in one request."""
        return ghosts_after_each(self.checks, name, [self._ghost_env(state, p) for p in params])

    def check_invariants(self, state: State) -> list[str]:
        return self.check_invariants_each([state])[0]

    def check_invariants_each(self, states: list[State]) -> list[list[str]]:
        """The invariants each of states breaks, asked of the code at once;
        what it cannot answer is said as the states'."""
        named = ", ".join(dict.fromkeys(s[0] for s in states))
        with answering_for(f"the state{'s' if len(states) > 1 else ''} {named}"):
            return broken_invariants_each(self.checks, [self._ghost_env(s) for s in states])

    # -- transitions ------------------------------------------------------------

    def _successor_values(self, post: tuple, before: dict, dst: str, where: str, tally: Tally | None = None) -> list[tuple]:
        names = self.d.vars[dst]
        out: dict = {}
        for a in solve(self.ev, post, names, before, self.d.types, where, self.d.families, frozenset(self.left_out), tally):
            v = tuple(LEFT_OUT if n in self.left_out else freeze(a[n]) for n in names)
            out.setdefault(kind_key(v), v)
        return list(out.values())

    def initial(self) -> list[State]:
        ghosts = tuple(freeze(init) for init, _ in self.checks.ghosts.values())
        with answering_for("the start edge"):
            vals = self._successor_values(self.d.start_post, {}, self.d.start, "the start edge")
        return [Strict((self.d.start, v, ghosts)) for v in vals]

    def _on_demand(self, e: Edge, p: str) -> bool:
        """Whether the type of the field p of e is an on_demand_record,
        whose records are made from their parts, so p always ranges by its
        parts, never over the type as a whole."""
        t = self.d.field_type(e, p)
        return t in self.checks.types and not listable(self.checks.types[t])

    def _record_parts(self, e: Edge, p: str, determined) -> tuple[tuple, dict] | None:
        """The shape of the records the field p ranges over (_Plan), and
        the values each part at a path no equality determines ranges over,
        by its path; None when its type does not say them. determined: the
        paths of the parts equalities determine."""
        t = self.d.field_type(e, p)
        if t == ANY:
            return _any_shape(set(determined)), {}
        return self._shape(e, p, t, self.checks.types.get(t), set(determined), ())

    def _shape(self, e: Edge, p: str, t: str, values, determined: set, at: tuple) -> tuple[tuple, dict] | None:
        """The shape of the records of values, the type t of the field p
        or of its part at the path at, and the values each part at a path
        not in determined ranges over, by its path; None when the type does
        not say them. A type record(…) says the values of each part, and the
        shape of a part some path in determined goes below; a list of
        records that all have the keys determined, each one key long, says
        those keys, all determined."""
        heads = [path[0] for path in determined]
        where = p + "".join(f'["{k}"]' for k in at)
        parts = record_parts(values)
        if parts is not None:
            if not set(heads) <= set(parts):
                if not listable(values):
                    z = next(k for k in heads if k not in parts)
                    raise PostError(f"{e.describe()}: the guard determines the part {z} of the field {where}, which its type {t}, "
                                    f"an on_demand_record of the parts {', '.join(map(str, parts))}, has not; "
                                    "determine a part the type has, or add the part to the type")
                return None
            shape, ranging = [], {}
            for k, v in parts.items():
                below = {path[1:] for path in determined if path[0] == k and len(path) > 1}
                if below:
                    found = self._shape(e, p, t, v, below, at + (k,))
                    if found is None:
                        return None
                    shape.append((k, found[0]))
                    ranging.update(((k,) + path, vs) for path, vs in found[1].items())
                    continue
                shape.append((k, None))
                if k in heads:
                    continue
                if not listable(v):
                    raise PostError(f"{e.describe()}: nothing determines the part {k} of the field {where}, of the type {t}, whose values are "
                                    f"an on_demand_record; let an equality of the guard determine it, @eq({where}[\"{k}\"], …), or give the "
                                    f"part a type that lists its values, such as record(…){self._blocked_hint(e, p, at + (k,), f'{where}[\"{k}\"]')}")
                ranging[(k,)] = list(v)
            return tuple(shape), ranging
        if values and all(len(path) == 1 for path in determined) and all(isinstance(v, FrozenMap) and set(v) == set(heads) for v in values):
            return tuple((k, None) for k in values[0]), {}
        return None

    def _blocked_hint(self, e: Edge, p: str, path: tuple, part: str) -> str:
        """The hint that an equality of e's guard would bind the part at
        path of p, written part, but for an equality before it binding by a
        term that reads the part; empty when none would."""
        c = blocked(e.guard, list(e.params), set(self.d.vars[e.src]), p, path)
        return "" if c is None else (f"; the equality {show(c)} does not, as an equality before it binds by a term that reads "
                                     f"{part}: move the equality before that one")

    def _field_plan(self, state: State, e: Edge, ranged: set[str] | None = None) -> "_Plan":
        """The plan of e from the state state is at (_make_plan), made once
        for each; ranged, when given, is told each field that ranges, as
        ?name."""
        key = (state[0], id(e))
        if key not in self._plans:
            self._plans[key] = self._make_plan(state[0], e)
        plan = self._plans[key]
        if ranged is not None:
            ranged |= plan.ranged
        return plan

    def _make_plan(self, sid: str, e: Edge) -> "_Plan":
        """How the fields e receives take their values (Q5): those no
        equality of the guard binds range over their types, in the event's
        order, and so do the parts of a record no equality binds; each
        conjunct of the guard is a step, at the depth where what it reads
        is bound, in the guard's order. The parts of a field are bound only
        when its type says the keys of its records (_record_parts);
        otherwise the field ranges. The parts of a record no equality binds
        range one by one when a conjunct the product asks reads only some of
        them, r.k, before the last, so that it is decided before the rest
        range, or when an ∃ draws some of them from the entries of a map
        (witness)."""
        known = set(self.d.vars[sid])
        inputs = input_functions(e)
        given = {f.name for b in inputs for f in b.outs}
        # The fields the inputs of an input function read range first,
        # whole, so that it is asked per value of them.
        read = [p for p in e.params if any(p in free_names(b.ins) for b in inputs)]
        order = read + [p for p in e.params if p not in read]
        forced: frozenset = frozenset(given) | frozenset(read)
        while True:
            binds = determine(e.guard, list(e.params), known, forced)
            parts: dict = {}
            for b in binds.values():
                if b.path:
                    parts.setdefault(b.field, {})[b.path] = b.term
            shapes = {f: self._record_parts(e, f, ks) for f, ks in parts.items()}
            unshaped = {f for f, shape in shapes.items() if shape is None}
            if not unshaped:
                break
            forced |= unshaped
        whole = {b.field for b in binds.values() if not b.path}
        split = {}
        for p in e.params:
            if p not in whole and p not in shapes and p not in given:
                shape = self._record_parts(e, p, {})
                if shape and shape[1] and (self._on_demand(e, p) or any(isinstance(n, tuple) for n in part_reads(e.guard, {(p,) + path for path in shape[1]}))):
                    split[p] = shape

        def levels_of(shapes: dict) -> tuple[list, set]:
            levels: list = []
            ranged = set()
            for p in order:
                if p in whole:
                    continue
                if p in shapes:
                    levels += [((p,) + path, list(vs)) for path, vs in shapes[p][1].items()]
                    ranges = bool(shapes[p][1])
                elif p in given:
                    levels.append((p, []))
                    ranges = False
                else:
                    levels.append((p, self._field_values(e, p)))
                    ranges = True
                if ranges:
                    ranged.add(f"?{p}")
            return levels, ranged

        levels, ranged = levels_of(shapes | split)
        names = [name for name, _ in levels]
        steps, inside = place(e.guard, binds, names)
        # The ∃ that would draw parts were every candidate record split.
        candidate = witness(e.guard, names, known)
        drawn = {names[d][0] for d in candidate.levels if isinstance(names[d], tuple)} if candidate else set()
        useful = {f: shape for f, shape in split.items()
                  if self._on_demand(e, f) or f in drawn or decides_early(e.guard, names, steps[:inside], f)}
        if useful != split:
            split = useful
            levels, ranged = levels_of(shapes | split)
            names = [name for name, _ in levels]
            steps, inside = place(e.guard, binds, names)
        shapes = shapes | split
        last_part = {b.field: i for i, b in binds.items() if b.path}
        records = {f: shape[0] for f, shape in split.items()}
        drawn = {names.index(p) for p in given}
        found_draws, found_witness, found_keyed = _without_drawn(drawn, draws(e.guard, names, known), witness(e.guard, names, known),
                                                                 keyed(e.guard, names, known))
        return _Plan(levels, steps, inside, unasked(e.guard, steps[:inside]), {f: shape[0] for f, shape in shapes.items()}, last_part, frozenset(ranged), records,
                     found_draws, found_witness, found_keyed, tuple((b, tuple(names.index(f.name) for f in b.outs)) for b in inputs),
                     tuple(names.index(p) for p in read))

    def _params(self, e: Edge, plan: "_Plan", prefix: tuple, bound: dict) -> dict:
        """The values of the fields of e the prefix of the levels and the
        steps have bound, in the event's order."""
        ranging = {name: v for (name, _), v in zip(plan.levels, prefix)}
        if plan.records:
            for f, shape in plan.records.items():
                ranging[f] = _assemble((f,), shape, ranging, {})
        return {p: ranging[p] if p in ranging else bound[p] for p in e.params if p in ranging or p in bound}

    def _step(self, e: Edge, plan: "_Plan", i: int, b, prefix: tuple, bound: dict, before: dict) -> bool:
        """Whether the i-th conjunct of e's guard holds of before, the
        state with the fields the prefix and the steps before bound: an
        equality that binds computes its term and adds what it binds to
        bound, and the field to before; one whose term reads an entry its
        map does not have is false, and so is one whose value lies outside
        the type of what it binds (_in_type), as no value of the full
        product holds of it."""
        if b is None:
            return self.ev.holds((e.guard[i],), before)
        try:
            value = self.ev.value(b.term, before, {}, ())
        except Missing:
            return False  # the guard reads an entry its map does not have: false
        if not self._in_type(e, b.field, value, b.path):
            return False
        if not b.path:
            bound[b.field] = before[b.field] = value
            return True
        bound[(b.field,) + b.path] = value
        ranging = {name: v for (name, _), v in zip(plan.levels, prefix)}
        before[b.field] = self._parts_so_far(plan, b.field, ranging, bound)
        if plan.last_part[b.field] == i:
            if not self._in_type(e, b.field, before[b.field]):
                return False
            bound[b.field] = before[b.field]
        return True

    def _in_type(self, e: Edge, f: str, value, path: tuple = ()) -> bool:
        """Whether value is one of the type e's channel declares of the
        field f, or, given a path, of the part at path of that type; an
        on_demand_record tells it by its parts, unlisted (is_value_of).
        True when the type has no values to tell it by: any, or, for a
        part, a type that does not say its parts, whose record is told whole
        once its parts are bound. A part a type of records lacks is never
        bound (_record_parts). A type TYPES has not is refused, as it is
        where the field ranges over it."""
        t = self.d.field_type(e, f)
        if t == ANY:
            return True
        if t not in self.checks.types:
            try:
                self.checks.carrier(t)
            except KeyError as err:
                raise PostError(f"{e.describe()}: an equality of the guard binds the field {f}, of the type {t}: {err.args[0]}") from None
        values = self.checks.types[t]
        for k in path:
            parts = record_parts(values)
            if parts is None:
                return True
            values = parts[k]
        return is_value_of(values, value)

    @staticmethod
    def _parts_so_far(plan: "_Plan", f: str, ranging: dict, bound: dict) -> FrozenMap:
        """The record f holds of the parts that range in the prefix,
        ranging, and those the steps have bound, in the order of its keys,
        so that a step reads a part bound before the record is whole."""
        return _assemble((f,), plan.shapes[f], ranging, bound, so_far=True)

    def _guarded_offers(self, state: State, e: Edge, plan: "_Plan", tally: GuardTally, given: dict,
                        drawn: "_InputDraw | None" = None, pruned_by: dict | None = None):
        """The values of the fields e receives that the steps the product
        asks hold of, in the order of the product of the values the fields
        range over (plan). The steps of the conjuncts that read only the levels before the last,
        and those up to the last that binds, are asked as pruned_product
        asks them; values they reject are dropped with every value of the
        later levels. The rest of the guard, plan.rest, is the caller's.
        given: the levels input functions draw (_input_levels). An edge
        no value passes the leading tests of the state of (_dead) offers
        nothing. pruned_by, when given, counts what each kind of step
        dropped of the values of the full product (EdgeStats.pruned_by), of
        whose valuations drawn says how many agree with a prefix."""
        groups: dict[int, list] = {}
        for d, i, b in plan.steps[:plan.inside]:
            groups.setdefault(d, []).append((i, b))

        def step(group: list) -> Callable[[tuple, dict], dict | str]:
            def run(prefix: tuple, bound: dict) -> dict | str:
                params = self._params(e, plan, prefix, bound)
                ranging = {name: v for (name, _), v in zip(plan.levels, prefix)}
                partial = {f: self._parts_so_far(plan, f, ranging, bound) for f in plan.last_part if f not in params}
                before = self._before(state, params | partial)
                for i, b in group:
                    tally.evaluated += 1
                    if not self._step(e, plan, i, b, prefix, bound, before):
                        return conjunct_kind(e.guard[i], b)
                return bound
            return run

        levels = [lambda prefix, vs=vs: vs for _, vs in plan.levels]
        if plan.keyed is not None:
            for d, level in self._keyed(state, plan, plan.keyed).items():
                levels[d] = level
        for d, m in plan.draws.items():
            levels[d] = self._drawn(state, plan, d, m)
        if plan.witness is not None:
            for d, level in self._witnessed(state, plan, plan.witness).items():
                levels[d] = level
        for d, level in given.items():
            levels[d] = level
        steps = [step(groups[d]) if d in groups else None for d in range(len(levels) + 1)]
        if self._dead(state, e, plan):
            if pruned_by is not None:
                full = plan.size(0) * (drawn.count() if drawn else 1)
                if full:
                    pruned_by["edge"] = pruned_by.get("edge", 0) + full
            return

        def on_prune(prefix: tuple, kind: str) -> None:
            if pruned_by is not None:
                n = plan.size(len(prefix)) * (drawn.agreeing(prefix) if drawn else 1)
                if n:
                    pruned_by[kind] = pruned_by.get(kind, 0) + n
        ranges = [d not in {g for _, ds in plan.given for g in ds} | set(plan.reads) for d in range(len(levels))]

        def on_level(prefix: tuple, values: list) -> None:
            d = len(prefix)
            if pruned_by is not None and ranges[d]:
                n = (len(plan.levels[d][1]) - len(values)) * plan.size(d + 1) * (drawn.agreeing(prefix) if drawn else 1)
                if n:
                    pruned_by["drawn"] = pruned_by.get("drawn", 0) + n
        for prefix, bound in pruned_product(levels, steps, on_prune, on_level):
            yield self._params(e, plan, prefix, bound)

    def _dead(self, state: State, e: Edge, plan: "_Plan") -> bool:
        """Whether no value of the fields e receives passes the guard in
        state, told before they range by the leading steps that test a
        field against a map of the state, which no step before fails with
        an error: @at(m[f], …), whose entries are instances at none of its
        states, f ∈ m, of whose keys f has no value, f ∉ m, of whose keys
        f has every value (_passes). An input function whose inputs read
        the fields would be asked before a step deeper than their levels,
        so such a step tells nothing."""
        last = max(plan.reads) if plan.reads else -1
        for d, i, b in plan.steps[:plan.inside]:
            alive = self._passes(state, e, plan, i, b)
            if alive is None:
                return False
            if not alive:
                return last < 0 or d <= last + 1
        return False

    def _passes(self, state: State, e: Edge, plan: "_Plan", i: int, b) -> bool | None:
        """Whether some value of its field passes the i-th conjunct of e's
        guard, when it tests a whole field that ranges against a map of
        the state by @at, ∈ or ∉, and no value fails it with an error;
        None otherwise."""
        c = e.guard[i]
        if b is not None or not isinstance(c, Builtin):
            return None
        if c.op == "at":
            if not isinstance(c.args[0], Index):
                return None
            key, m = c.args[0].key, c.args[0].map
        elif c.op in ("in", "notin"):
            key, m = c.args
        else:
            return None
        if not isinstance(key, Free) or not isinstance(m, Free) or key.primed or m.primed or any(n == m.name for _, n in e.fields):
            return None
        values = next((vs for name, vs in plan.levels if name == key.name), None)
        before = self._before(state)
        if not values or m.name not in before or not isinstance(before[m.name], Mapping):
            return None
        mv = before[m.name]
        alive = False
        for v in values:
            if c.op == "in":
                alive = alive or v in mv
            elif c.op == "notin":
                alive = alive or v not in mv
            elif v in mv:
                if not isinstance(mv[v], Rec):
                    return None
                alive = alive or mv[v].state in c.states
        return alive

    def _map_at(self, state: State, m) -> Mapping | None:
        """The value of the term m, over the state only, in state when it is
        a map; None when it is not one or reading it fails, so that nothing
        is drawn from it and the guard evaluates m where it reads it."""
        try:
            mv = self.ev.value(m, self._before(state), {}, ())
        except (ValueError, Missing):
            return None
        return mv if isinstance(mv, Mapping) else None

    def _drawn(self, state: State, plan: "_Plan", d: int, m) -> Callable[[tuple], list]:
        """The level d of plan drawn from the map m is at in state: its
        values m has as keys, in its order; the first of its values when m
        has none, so that the membership is still asked and rejects it. The
        whole level when m is no map (_map_at), for the guard to say so."""
        vs = plan.levels[d][1]
        mv = self._map_at(state, m)
        if mv is None:
            return lambda prefix: vs
        kept = keys_among(vs, mv)
        return lambda prefix: kept

    def _keyed(self, state: State, plan: "_Plan", k: Keyed) -> dict[int, Callable[[tuple], list]]:
        """The levels of the parts of k's field drawn from the keys of its
        map in state: at each, the values the keys give there, with the
        levels before it the values those keys give; the first of its
        values when no key gives one, so that the conjunct is still asked
        and rejects it. A key that is no record of those parts gives none.
        Nothing is drawn when the map is no map (_map_at), for the guard to
        say so where it reads it."""
        mv = self._map_at(state, k.map)
        if mv is None:
            return {}
        entries = [dict(zip(k.levels, (key[p] for p in k.keys))) for key in mv
                   if isinstance(key, Mapping) and all(p in key for p in k.keys)]
        return entry_levels({d: plan.levels[d][1] for d in k.levels}, entries)

    def _witnessed(self, state: State, plan: "_Plan", w: Witness) -> dict[int, Callable[[tuple], list]]:
        """The levels w binds drawn from the entries of its map in state:
        at each, the values of its type that some entry j gives, with the
        levels before it the values j gives there, in the type's order; the
        first of its values when no entry gives one, so that the ∃ is still
        asked and rejects it. A value an entry gives outside the type is no
        value of the full product, so that entry gives none. Nothing is
        drawn when the map is no map (_map_at), the type has no carrier, or
        a term fails other than by reading an entry its map does not have,
        for the guard to say so where it reads it."""
        before = self._before(state)
        mv = self._map_at(state, w.map)
        try:
            js = self.ev.carrier(w.type) if mv is not None else None
        except KeyError:
            return {}
        if js is None:
            return {}
        entries = []
        for j in js:
            if j not in mv:
                continue
            try:
                entries.append(dict(zip(w.levels, (self.ev.value(t, before, {}, (j,)) for t in w.terms))))
            except Missing:
                continue
            except ValueError:
                return {}
        return entry_levels({d: plan.levels[d][1] for d in w.levels}, entries)

    def _input_levels(self, state: State, e: Edge, plan: "_Plan") -> tuple[dict[int, Callable[[tuple], list]], "_InputDraw"]:
        """The levels of the fields the @inputs of e's guard give, drawn from
        the valuations their functions return of state, joined on the
        fields more than one gives (docs/NEXT_STATE_FUNCTIONS.md, Input
        functions), and how many valuations the join holds, asked after the
        walk of the levels. An input function whose inputs read received
        fields, as a promoted one reads m[k], is asked per value of them,
        whose levels come first, and only once the steps at their depths,
        the @at of the instance among them, held of it; the count is then
        summed over the values it was asked of (_InputDraw)."""
        drawn = sorted({d for _, ds in plan.given for d in ds})
        cache: dict = {}

        def at(read: tuple) -> tuple[dict, int]:
            key = kind_key(read)
            if key not in cache:
                params = {plan.levels[d][0]: v for d, v in zip(plan.reads, read)}
                entries = joined([(depths, self._valuations(state, e, b, params)) for b, depths in plan.given])
                values = {d: list({kind_key(x[d]): x[d] for x in entries}.values()) for d in drawn}
                cache[key] = (entry_levels(values, entries), len(entries), read, entries)
            return cache[key]

        if not plan.reads:
            levels = at(())[0]
            return levels, _InputDraw(plan.reads, cache)
        last = max(plan.reads)
        first = [(i, b) for d, i, b in plan.steps[:plan.inside] if d <= last + 1]

        def level(prefix: tuple, d: int) -> list:
            head, bound = prefix[:last + 1], {}
            before = self._before(state, self._params(e, plan, head, bound))
            if not all(self._step(e, plan, i, b, head, bound, before) for i, b in first):
                return []
            return at(tuple(prefix[r] for r in plan.reads))[0][d](prefix)
        return {d: (lambda prefix, d=d: level(prefix, d)) for d in drawn}, _InputDraw(plan.reads, cache)

    def _valuations(self, state: State, e: Edge, b: Builtin, params: dict) -> list[tuple]:
        """The valuations the input function of b returns of state and the
        received fields params its inputs read; each
        of a value of its field's type; a value outside it, or a valuation
        of another number of values, breaches the precondition an input
        function is under (docs/NEXT_STATE_FUNCTIONS.md, Precondition), and
        stops the walk."""
        before = self._before(state, params)
        got = self.meaning.inputs(b.function, [self.ev.value(t, before, {}, ()) for t in b.ins])
        for v in got:
            if len(v) != len(b.outs):
                raise PostError(f"{e.describe()}: the input function {b.function} returned {list(map(encode, v))!r}, "
                                f"{len(v)} values for the {len(b.outs)} fields {', '.join(f.name for f in b.outs)}")
            for f, x in zip(b.outs, v):
                if not self._in_type(e, f.name, x):
                    raise PostError(f"{e.describe()}: the input function {b.function} returned the value {encode(x)!r} of the field {f.name}, "
                                    f"which is no value of its type {self.d.field_type(e, f.name)}; an input function returns values of its fields' types")
        return got

    def _first_false(self, state: State, e: Edge) -> Iterator[int | None]:
        """For every value of the full product of the fields e receives, in
        order, the place of the conjunct of its guard first false, evaluated
        in the order the steps of its plan ask them; None when the guard
        holds."""
        plan = self._field_plan(state, e)
        levels = [lambda prefix, vs=vs: vs for _, vs in plan.levels]
        for d, level in self._input_levels(state, e, plan)[0].items():
            levels[d] = level
        for prefix, _ in pruned_product(levels, [None] * (len(levels) + 1)):
            bound: dict = {}
            before = self._before(state, self._params(e, plan, prefix, bound))
            yield next((i for _, i, b in plan.steps if not self._step(e, plan, i, b, prefix, bound, before)), None)

    def _field_values(self, e: Edge, p: str) -> list:
        """The values the field p of e ranges over: those of the type its
        channel declares of it."""
        t = self.d.field_type(e, p)
        try:
            return self.checks.carrier(t)
        except (KeyError, UnlistableType) as err:
            raise PostError(f"{e.describe()}: nothing determines the field {p}, so it ranges over its type {t}: {err.args[0]}") from None

    def _label(self, e: Edge, before: dict) -> str:
        """The event as taken: each field, in the event's order, with the
        value received or sent."""
        if not e.fields:
            return e.name
        return e.name + "(" + ", ".join(f"{n}={encode(before[n])}" for _, n in e.fields) + ")"

    def _edge_successors(self, state: State, e: Edge, record: bool = True):
        """(params, event as taken, next states) for every value of the fields
        of e enabled from state. With record, an empty post is kept."""
        out = []
        where = e.describe()
        stats = self.stats.setdefault(self._edge_index[id(e)], EdgeStats()) if record and self.stats is not None else None
        tried = 0
        guards = GuardTally()
        # The steps taken, whose ghosts are asked together once all are.
        taken: list[tuple[dict, str, list]] = []
        plan = self._field_plan(state, e, stats.ranged if stats else None)
        given, drawn = self._input_levels(state, e, plan)
        valuations = drawn.count
        for params in self._guarded_offers(state, e, plan, guards, given, drawn if plan.given else None,
                                           stats.pruned_by if stats else None):
            tried += 1
            before = self._before(state, params)
            if not self.ev.holds(plan.rest, before, tally=guards):
                continue
            label = self._label(e, before)
            tally = Tally()
            vals = self._successor_values(e.post, before, e.dst, where, tally)
            if record:
                self.checked += tally.checked
            if stats:
                stats.guard_held += 1
                stats.checked += tally.checked
                stats.successors += len(vals)
                stats.ranged |= tally.ranged
            if not vals:
                if record:
                    self.empty_posts.append((state, label))
                continue
            taken.append((params, label, vals))
        for (params, label, vals), ghosts in zip(taken, self._ghosts_after_each(state, e.name, [p for p, _, _ in taken])):
            out.append((params, label, [Strict((e.dst, v, ghosts)) for v in vals]))
        # Every value of the full product is offered or dropped under a prefix the guard rejects.
        full = plan.size(0) * valuations()
        if record:
            self.tried += full
            self.pruned += full - tried
        if stats:
            stats.tried += full
            stats.pruned += full - tried
            stats.guard_evaluated += guards.evaluated
        return out

    def transitions(self, state: State) -> list[tuple[str, str, State, Edge, dict]]:
        """(event name, event as taken, next state, edge, the values of its
        received fields) for every enabled transition. A transition of an
        edge whose post admits no successor is kept among the empty posts."""
        out = []
        for e in self.d.out_edges(state[0]):
            with answering_for(e.describe()):
                taken = self._edge_successors(state, e)
            for params, label, nexts in taken:
                for t in nexts:
                    out.append((e.name, label, t, e, params))
        return out

    def successors(self, state: State) -> list[tuple[str, str, State, Edge]]:
        """(event name, event as taken, next state, edge) for every enabled
        transition (transitions, without the fields)."""
        return [tr[:4] for tr in self.transitions(state)]

    def _enabling(self, state: State, e: Edge) -> str | None:
        """The first transition of e from state, as taken, its ghosts left
        aside; None when it has none."""
        where = e.describe()
        plan = self._field_plan(state, e)
        for params in self._guarded_offers(state, e, plan, GuardTally(), self._input_levels(state, e, plan)[0]):
            before = self._before(state, params)
            if self.ev.holds(plan.rest, before) and self._successor_values(e.post, before, e.dst, where):
                return self._label(e, before)
        return None

    def with_types(self, types: dict, **options) -> "Explorer":
        """This walk with the types ranging over other values: the same
        diagram, glue, environment and options, but those given."""
        return Explorer(self.d, dataclasses.replace(self.checks, types=types), self.meaning.client,
                        **{**self._options, "answers": self.meaning.answers, **options})

    @functools.cached_property
    def _wider(self) -> "Explorer":
        """This walk with each sample extended by the values beyond it, all
        at once; a type built of a sample takes them too
        (csdfbmc.values.beyond_samples). Built once, at the first state with
        no way out. It keeps every option: it only tries the state the walk
        met, a run of the diagram, and stores none, so it neither chooses
        ample sets nor asks for a representative."""
        return self.with_types(beyond_samples(self.checks.types))

    def bound_witness(self, state: State) -> str | None:
        """For a state with no way out, the step the values beyond the
        samples enable, as taken, or "the end edge" when they enable it:
        a witness that a value of the real type gives the state a way out,
        so the bound ends it, not the diagram. None when they enable
        nothing, and the state is a deadlock. The values are only tried; no
        state is added for them."""
        if not self.checks.samples:
            return None
        wider = self._wider
        if wider.can_end(state):
            return "the end edge"
        for e in self.d.out_edges(state[0]):
            with answering_for(e.describe()):
                taken = wider._enabling(state, e)
            if taken:
                return taken
        return None

    def why_stuck(self, state: State) -> list[dict]:
        """Why each edge out of state takes no step, as JSON: the conjunct of
        its guard first false on the state, when it reads no field
        ("state"); else the conjunct first false for the most values of the
        fields tried ("fields"), with a hint for a field whose type is a
        plain list, which no value beyond a sample widens; or that the
        guard holds and the post admits nothing ("post"). The conjuncts are
        evaluated in their order, each up to the first false, as a step
        evaluates them."""
        out = []
        for e in self.d.out_edges(state[0]):
            first_false: dict[int, int] = {}
            held = False
            tried = 0
            for i in self._first_false(state, e):
                tried += 1
                if i is None:
                    held = True
                else:
                    first_false[i] = first_false.get(i, 0) + 1
            why: dict = {"edge": e.describe()}
            if held:
                why["reason"] = "post"
            elif first_false:
                i = max(first_false, key=lambda i: (first_false[i], -i))
                c = e.guard[i]
                fields = [p for p in e.params if p in free_names(c, primed=False)]
                if fields:
                    why.update(reason="fields", fields=fields)
                else:
                    why["reason"] = "state"
                why["conjunct"] = show(c)
            else:
                why.update(reason="fields", fields=list(e.params), conjunct=None)
            why["tried"] = tried
            given = {f.name for b in input_functions(e) for f in b.outs}
            hint = self._plain_list_hint(e, [f for f in why.get("fields", []) if f not in given])
            if hint:
                why["hint"] = hint
            out.append(why)
        return out

    def _plain_list_hint(self, e: Edge, fields: list[str]) -> str:
        """For the fields of e whose types are plain lists, which a value
        beyond a sample never widens: how to tell the bound from a deadlock."""
        plain = []
        for p in fields:
            t = self.d.field_type(e, p)
            if t != ANY and t in self.checks.types and not samples_in(self.checks.types[t]) and t not in plain:
                plain.append(t)
        if not plain:
            return ""
        return (f"{', '.join(plain)} {'is a plain list' if len(plain) == 1 else 'are plain lists'}: give it as "
                "sample(values, beyond=[...]) for a value outside it to tell the bound from a deadlock")

    def can_end(self, state: State) -> bool:
        return any(end.src == state[0] and self.ev.holds(end.guard, self._before(state)) for end in self.d.ends)

    # -- what a REPL asks at a value prompt ------------------------------------

    def initial_candidates(self) -> list[list]:
        """The values of the start state the start post admits, as JSON."""
        return [[encode(v) for v in s[1]] for s in self.initial()]

    def candidates(self, state_id: str, values: list, edge_index: int) -> list[dict]:
        """The values the clauses admit after the edge_index-th outgoing edge of
        state_id (in the diagram's order) from the given values, per value of
        the fields: [{"params": {...}, "values": [...]}, ...]. The ghosts are
        taken at their initial values, since a REPL does not keep them."""
        edges = self.d.out_edges(state_id)
        if edge_index < 0 or edge_index >= len(edges):
            raise IndexError(f"state {state_id!r} has {len(edges)} outgoing edge(s); no edge {edge_index}")
        if len(values) != len(self.d.vars[state_id]):
            raise ValueError(f"state {state_id!r} has {len(self.d.vars[state_id])} variable(s), got {len(values)} value(s)")
        ghosts = tuple(freeze(init) for init, _ in self.checks.ghosts.values())
        state = Strict((state_id, tuple(self._decoded(n, v) for n, v in zip(self.d.vars[state_id], values)), ghosts))
        out = []
        with answering_for(edges[edge_index].describe()):
            taken = self._edge_successors(state, edges[edge_index], record=False)
        for params, _, nexts in taken:
            for t in nexts:
                out.append({"params": {k: encode(v) for k, v in params.items()}, "values": [encode(v) for v in t[1]]})
        return out

    def _decoded(self, name: str, value):
        """value, given as JSON, read back as a value of the type of the
        variable name, when TYPES lists it."""
        values = self.checks.types.get(self.d.types.get(name, name))
        return decode(value, values)

    # -- the walk ----------------------------------------------------------------

    def _expand_queue(self, queue: list[State], start: int) -> Iterator[Expansion]:
        j = start
        while j < len(queue):
            yield self.expand(queue[j])
            j += 1

    def expand(self, state: State) -> Expansion:
        """What the walk learns of state apart from the states it met: its
        transitions, the empty posts and the functions the environment
        decided on the way, and, when it has no transition, whether it can
        end and, if not, the bound's witness. Asked in the order the walk
        asks them, so the same functions are decided."""
        decided, empty_posts, stats = self.meaning.decided, self.empty_posts, self.stats
        tried, pruned, checked = self.tried, self.pruned, self.checked
        self.meaning.decided, self.empty_posts = {}, []
        if stats is not None:
            self.stats = {}
        try:
            transitions = self.transitions(state)
            can_end = bool(transitions) or self.can_end(state)
            witness = None if can_end else self.bound_witness(state)
            return Expansion(transitions, can_end, witness, [label for _, label in self.empty_posts], list(self.meaning.decided),
                             self.stats, self.tried - tried, self.checked - checked, self.pruned - pruned)
        finally:
            self.meaning.decided, self.empty_posts, self.stats = decided, empty_posts, stats

    def initial_deciding(self) -> tuple[list[State], list[str]]:
        """The start states (initial) and the functions the environment
        decided on the way, apart from those it decided before, as expand
        gives them for a state."""
        decided = self.meaning.decided
        self.meaning.decided = {}
        try:
            return self.initial(), list(self.meaning.decided)
        finally:
            self.meaning.decided = decided

    def note_decided(self, names: Iterable[str]) -> None:
        """Takes the functions the environment decided apart (expand,
        initial_deciding) into those the result names, in order."""
        for name in names:
            self.meaning.decided.setdefault(name)

    def environment_report(self) -> dict:
        """What reproduces the walk (Result.environment): the functions of
        the environment given, and those it decided an atom by, in order."""
        return {**self.environment.to_json(), "decided": list(self.meaning.decided)}

    def stuck(self, deadlocks: list[State], parents: dict) -> dict[State, list[dict]]:
        """Why each edge out of the first deadlock of each shape (Result.groups)
        takes no step (why_stuck)."""
        firsts: dict[tuple, State] = {}
        for s in deadlocks:
            p = parents[s]
            firsts.setdefault((s[0], p[2].name if p is not None else ""), s)
        return {s: self.why_stuck(s) for s in firsts.values()}

    def run(self, expand_all: Callable[[list[State], int], Iterable[Expansion]] | None = None, progress: Callable[..., None] = unsaid,
            resume: Walk | None = None, checkpoint: Callable[[Walk], None] | None = None,
            stop: Callable[[], str | None] = never) -> Result:
        """The walk. expand_all(queue, start) expands the states of the
        queue from start on, in order, as the walk adds to it, and ends when
        it gives the last state the walk added (Explorer.expand, one at a
        time by default); the walk may stop before taking them all. progress is
        told the counts after each state expanded (Progress.update). resume is a walk to take up, as
        checkpoint was given it after a state of a walk of the same inputs:
        checkpoint is given the walk after each state, as it is then; it
        is the same Walk, changed as the walk goes on (csdfbmc.checkpoint).
        stop is asked before each state: the walk ends there when it names a
        signal (csdfbmc.stopping), and reports what it found until then; a
        signal ends a state being expanded too (csdfbmc.stopping.interrupted)."""
        # Workers count the values they try and check apart; this walk counts
        # them as it tries them, so that a state it is stuck in shows.
        workers = expand_all is not None
        if expand_all is None:
            expand_all = self._expand_queue
        w = resume if resume is not None else Walk()
        self.tried, self.pruned, self.checked = w.tried, w.pruned, w.checked
        self.empty_posts = w.empty_posts
        self.meaning.decided.clear()
        self.meaning.decided.update(dict.fromkeys(w.decided))
        if self.stats is not None:
            if w.stats is None:
                w.stats = {}
            self.stats = w.stats

        key = self.canonical
        intern = Interner()

        def known(s: State) -> bool:
            return key(s) in w.met

        def visit(s: State, d: int, parent: tuple[State, str, Edge] | None = None):
            s = intern(s)
            w.met[key(s)] = s
            w.depth[s] = d
            w.parents[s] = parent
            w.order.append(s)
            w.queue.append(s)
            return s

        def check(states: list[State]) -> None:
            """Notes the invariants each of states, just visited, breaks, in
            order: asked together of a glue giving the code."""
            for s, broken in zip(states, self.check_invariants_each(states)):
                for name in broken:
                    w.violations.append((name, s))

        if resume is None:
            visited = []
            for s in self.initial():
                if not known(s):
                    visited.append(visit(s, 0))
            check(visited)

        # What expand sets aside while it expands a state, and puts back
        # unless a signal cuts it short.
        kept = self.meaning.decided, self.empty_posts, self.stats

        stopped = False
        stopped_by = None
        # A signal ends the expansion of a state where it is; the state
        # stays in the queue, unexpanded, and the walk as it was before it.
        for x in interrupted(expand_all(w.queue, w.i)):
            stopped_by = stop()
            if stopped_by is not None:
                break
            s = w.queue[w.i]
            w.i += 1
            if workers:
                self.tried += x.tried
                self.pruned += x.pruned
                self.checked += x.checked
            if self.first and w.violations:
                stopped = True
                break
            self.empty_posts.extend((s, label) for label in x.empty_posts)
            self.note_decided(x.decided)
            if x.stats is not None:
                for edge, edge_stats in x.stats.items():
                    self.stats.setdefault(edge, EdgeStats()).add(edge_stats)
            succ = self.ample(s, x.transitions, known)
            end = dead_end(succ, x)
            if end == DEADLOCK:
                w.deadlocks.append(s)
                if self.first:
                    stopped = True
                    break
            elif end is not None:
                w.bound_reached.append((s, end[1]))
            visited = []
            for _, label, t, edge, _ in succ:
                if known(t):
                    continue
                if len(w.order) >= self.max_states:
                    w.truncated = True
                    continue
                visited.append(visit(t, w.depth[s] + 1, (s, label, edge)))
            check(visited)
            w.tau_next[s] = [w.met[key(t)] for _, _, t, edge, _ in succ if edge.is_tau and known(t)]
            if self.avoid is not None and (self.within is None or s[0] in self.within):
                w.avoid_next[s] = [w.met[key(t)] for name, _, t, _, _ in succ if name != self.avoid and known(t) and (self.within is None or t[0] in self.within)]
            progress(visited=len(w.order), frontier=len(w.queue) - w.i, depth=w.depth[s], tried=self.tried, pruned=self.pruned, checked=self.checked)
            if checkpoint is not None:
                w.decided, w.tried, w.pruned, w.checked = list(self.meaning.decided), self.tried, self.pruned, self.checked
                checkpoint(w)

        self.meaning.decided, self.empty_posts, self.stats = kept
        if stopped_by is None:
            # A signal ends the loop early (csdfbmc.stopping.interrupted).
            stopped_by = stop()

        return Result(
            stuck=self.stuck(w.deadlocks, w.parents) if stopped_by is None else {},
            states=w.order, parents=w.parents, deadlocks=w.deadlocks,
            tau_cycles=_cycles(w.order, w.tau_next) if not stopped else [],
            truncated=w.truncated, bound=self.max_states,
            environment=self.environment_report(),
            violations=w.violations,
            avoiding_cycles=_cycles(w.order, w.avoid_next) if self.avoid is not None and not stopped else [],
            avoid=self.avoid, ghost_names=self.ghost_names,
            empty_posts=self.empty_posts, stopped_early=stopped, stopped_by=stopped_by, bound_reached=w.bound_reached,
            left_out=self.left_out, removed=self.d.removed(),
            stats=None if self.stats is None else [
                self.stats[i].to_json(self.d.edges[i], i) for i in sorted(self.stats, key=lambda i: (-self.stats[i].checked, i))],
        )


DEADLOCK = ("deadlock", None)


def dead_end(succ: list[tuple[str, str, State, Edge, dict]], x: Expansion) -> tuple[str, str | None] | None:
    """What a state is with only succ of its expansion x to take: DEADLOCK,
    ("bound_reached", witness) when a value beyond a sample would take it
    on, or None when it has a way out or can end."""
    if succ or x.can_end:
        return None
    return ("bound_reached", x.witness) if x.witness is not None else DEADLOCK


def _cycles(states: list[State], next_: dict[State, list[State]]) -> list[list[State]]:
    """One cycle per strongly connected component of the given graph that has
    a cycle, in the order the states were met."""
    index: dict[State, int] = {}
    low: dict[State, int] = {}
    on_stack: set[State] = set()
    stack: list[State] = []
    cycles: list[list[State]] = []
    counter = itertools.count()

    def connect(v: State):
        index[v] = low[v] = next(counter)
        stack.append(v)
        on_stack.add(v)
        for w in next_.get(v, ()):
            if w not in index:
                connect(w)
                low[v] = min(low[v], low[w])
            elif w in on_stack:
                low[v] = min(low[v], index[w])
        if low[v] == index[v]:
            comp = []
            while True:
                w = stack.pop()
                on_stack.discard(w)
                comp.append(w)
                if w == v:
                    break
            comp.reverse()
            if len(comp) > 1 or v in next_.get(v, ()):
                cycles.append(comp)

    sys.setrecursionlimit(max(sys.getrecursionlimit(), len(states) + 1000))
    for s in states:
        if s not in index:
            connect(s)
    return cycles


def _takes(g, n: int) -> bool:
    """Whether g can be called with n arguments in order."""
    try:
        inspect.signature(g).bind(*range(n))
    except TypeError:
        return False
    except ValueError:
        return True
    return True
