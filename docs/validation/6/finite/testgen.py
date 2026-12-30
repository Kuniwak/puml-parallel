"""6. The test generation driver (DRIVER_ja.md#テスト生成ドライバー) and the objective functions CSDF gives
(DRIVER_ja.md#目的関数), finite mode.

A step is FIRE(b) for a visible event b or ✓, or OBSERVE. Replaying steps from the τ closure of the initial
states keeps the set of states the model may be in, and records the evaluations it makes: (edge, leaves) and
(edge, state, event) for every guard it evaluates, (edge, state, event) for the transitions it follows, and the states.
What every run matching the steps records is certain, and what the replay records is possible. The record also has the
wrong implementations the test driver would tell from the spec by the steps, from what it sees from outside alone.

The driver explores the places (the sets of states the model may be in) up to a limit, then plans sequences on the part
explored, each from the initial states, their events up to another limit; a sequence observes at every place, as the test
driver does, which counts for nothing. It knows nothing of the score of the objective
but its order, and nothing of the items it reports but whether a record covers one.
"""
import json
from collections import Counter
from functools import lru_cache, reduce
from heapq import merge
from itertools import islice, product
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from dataclasses import dataclass
from typing import NamedTuple
from operator import and_
from types import MappingProxyType
from model import TICK, internal, out_edges
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "3", "finite"))
from guard import denotes_guard_tree, leaf_ids  # noqa: E402

OBSERVE = "observe"


@dataclass(frozen=True)
class Fire:
    event: object  # a visible event, or TICK


@dataclass
class Replay:
    states: frozenset   # the states the model may be in
    evaluations: set    # (edge, leaves as a tuple)
    points: set         # (edge, state, event) of the same guards
    taken: set          # (edge, state, event) of the transitions followed
    visited: set        # the states the model may have been in
    met: set            # Meetings of the transitions followed
    ended: bool         # ✓ was fired


NO_STATE = "no state"  # what an entry is in when it is no local state


class Meeting(NamedTuple):
    """A transition that changes an entry of a dictionary while another entry is there."""
    edge: object
    dict: str
    alike: bool  # whether the other entry is in the state the changed one is in before the transition


def dicts(m, s):
    """The state variables of s that hold a dictionary, each with its entries."""
    return {x: d for x in m.vars(s) for d in [m.dict_of(m.var_of(s)[x])] if d is not None}


def in_state(m, y):
    """The local state ID of the entry y, None for no entry; NO_STATE when y is no local state."""
    if y is None:
        return None
    q = m.local_id(y)
    return NO_STATE if q is None else q


def changed(m, s, s2):
    """The entries a transition from s to s2 changes: (dictionary, key)."""
    a, b = dicts(m, s), dicts(m, s2)
    return tuple((x, k) for x in a if x in b and a[x] != b[x] for k in {**a[x], **b[x]} if a[x].get(k) != b[x].get(k))


def meetings(m, e, s, posts):
    """The Meetings of the transitions by the edge e from the state s to the states posts."""
    here = dicts(m, s)
    return {Meeting(e, x, in_state(m, y) == in_state(m, here[x].get(k)))
            for s2 in posts if s2 is not None for x, k in changed(m, s, s2) for j, y in here[x].items() if j != k}


def bound_out(m, s):
    """(edge, event) of each out-edge of s and each event the event enumerator gives for it."""
    return [(e, b) for e in out_edges(m, s) for b in m.events(e, s)]


def evaluate_at(m, r, s, e, b):
    """Evaluates the guard of e at s and b, records it, and gives the post-states it allows."""
    r.evaluations.add((e, tuple(m.leaves(e, s, b))))
    r.points.add((e, s, b))
    if not m.guard(e, s, b):
        return []
    if b == TICK:
        return [None]
    return m.trans(e, s, b)


def close(m, r, ss):
    """The τ closure of ss, recording the internal edges' evaluations and transitions."""
    out, frontier = set(ss), list(ss)
    while frontier:
        s = frontier.pop()
        for e, b in bound_out(m, s):
            if internal(b):
                posts = evaluate_at(m, r, s, e, b)
                if posts:
                    r.taken.add((e, s, b))
                    r.met |= meetings(m, e, s, posts)
                for s2 in posts:
                    if s2 not in out:
                        out.add(s2)
                        frontier.append(s2)
    r.visited |= out
    return frozenset(out)


def start(m):
    r = Replay(frozenset(), set(), set(), set(), set(), set(), False)
    r.states = close(m, r, m.init())
    return r


def apply(m, r, step):
    """The replay r after step, a copy."""
    r = Replay(r.states, set(r.evaluations), set(r.points), set(r.taken), set(r.visited), set(r.met), r.ended)
    if step == OBSERVE:
        for s in r.states:
            for e, b in bound_out(m, s):
                evaluate_at(m, r, s, e, b)
        return r
    posts = set()
    for s in r.states:
        for e, b in bound_out(m, s):
            if b == step.event:
                ps = evaluate_at(m, r, s, e, b)
                if ps:
                    r.taken.add((e, s, b))
                    r.met |= meetings(m, e, s, ps)
                posts |= {p for p in ps if p is not None}
    if step.event == TICK:
        r.ended, r.states = True, frozenset()
    else:
        r.states = close(m, r, posts)
    return r


def replay(m, steps):
    r = start(m)
    for st in steps:
        r = apply(m, r, st)
    return r


def model_text(b):
    """What orders the visible events, for one output of one input: the JSON of the model's own event."""
    return json.dumps(b, default=repr)


def fires(m, r):
    """The fires the driver may take next: the visible events some state may take (guard true and a post-state), then ✓. None after ✓."""
    if r.ended:
        return []
    found = set()
    for s in r.states:
        for e, b in bound_out(m, s):
            if not internal(b) and m.guard(e, s, b) and (b == TICK or m.trans(e, s, b)):
                found.add(b)
    visible = sorted((b for b in found if b != TICK), key=model_text)
    return [Fire(b) for b in visible] + ([Fire(TICK)] if TICK in found else [])


def candidates(m, r):
    """The steps a sequence may go on with."""
    return [] if r.ended else fires(m, r) + [OBSERVE]


def observed(steps):
    """The fires steps, with an observation at every place: at the first, and after each fire but ✓."""
    return [OBSERVE] + [c for f in steps for c in ([f] if f == Fire(TICK) else [f, OBSERVE])]


def covered_leaves(guard_tree, r):
    """The (edge, leaf) pairs some two evaluations of the edge show to decide its guard alone."""
    return deciding_pairs(guard_tree, r).keys()


def deciding_pairs(guard_tree, r):
    """Of each (edge, leaf) that covered_leaves gives, the pairs of evaluations that show it: of the leaves known in both,
    they differ in that leaf only, and the guard is true in the first and false in the second. So the leaves the target
    language did not evaluate are not compared: this is the MC/DC of a short-circuit evaluation where the language has
    one, and the unique-cause MC/DC where every leaf is known."""
    return _deciding_pairs(guard_tree, frozenset(r.evaluations))


@lru_cache(4096)
def _deciding_pairs(guard_tree, evaluations):
    of = {}  # of each edge, the evaluations with which the guard is false and those with which it is true
    for e, v in evaluations:
        of.setdefault(e, ([], []))[denotes_guard_tree(guard_tree(e), v)].append(v)
    pairs = {}
    for e, (false, true) in of.items():
        for v, w in product(true, false):
            differ = [i for i, (x, y) in enumerate(zip(v, w)) if x != y and x is not None and y is not None]
            if len(differ) == 1:
                pairs.setdefault((e, *differ), []).append((v, w))
    return MappingProxyType({leaf: tuple(vws) for leaf, vws in pairs.items()})  # kept, so that no caller may change it


# What CSDF gives a model extension file

def mcdc(guard_tree, r):
    """The guard MC/DC of a record: the number of its covered leaves."""
    return len(covered_leaves(guard_tree, r))


def edge_coverage(guard_tree, r):
    """The number of edges whose transitions the record has."""
    return len({e for e, _, _ in r.taken})


def breadth(guard_tree, r):
    """How wide the search is: the number of the guards evaluated and of the transitions followed, each state and event
    apart."""
    return len(r.points) + len(r.taken)


def objective(guard_tree, certain, possible):
    """The standard objective: what is covered for certain, then what may be, then how wide the search is with the number
    of the wrong implementations told and of the meetings."""
    both = lambda r: mcdc(guard_tree, r) + edge_coverage(guard_tree, r)
    return both(certain), both(possible), breadth(guard_tree, possible) + len(possible.told) + len(possible.met)


class Pair(NamedTuple):
    """An implementation to tell from the spec, by what is seen from outside: after the trace it goes on as the spec does
    after the other trace."""
    trace: tuple  # of events
    other: tuple


class Misplaced(NamedTuple):
    """An implementation to tell from the spec, of a diagram with dictionaries: having taken the edge, it goes on as if an
    entry the edge changes were another one, in the state."""
    edge: object
    dict: str
    state: object  # as in_state


class Misled(NamedTuple):
    """An implementation to tell from the spec, of a diagram with dictionaries: having taken the edge, it goes on with
    every dictionary right, as if in another state, of the state ID."""
    edge: object
    state: object


def items(edges, guard_tree, explored):
    """The standard items: each edge as (edge, None), then each leaf of its guard as (edge, its number), then each
    meeting, then each wrong implementation the places explored can tell, the shorter traces first."""
    for _, e, _ in edges:
        yield e, None
        for i in leaf_ids(guard_tree(e)):
            yield e, i
    number = {e: n for n, (_, e, _) in enumerate(edges)}
    yield from sorted(explored.met, key=lambda i: (number[i.edge], *i[1:]))
    yield from sorted(explored.told, key=lambda i: (len(i.trace), len(i.other), model_text(i)) if isinstance(i, Pair) else
                      (number[i.edge], 0, i.dict, i.state is not None, i.state != NO_STATE, str(i.state)) if isinstance(i, Misplaced) else
                      (number[i.edge], 1, str(i.state)))


def covers(guard_tree, r, item):
    if isinstance(item, (Pair, Misplaced, Misled)):
        return item in r.told
    if isinstance(item, Meeting):
        return item in r.met
    e, leaf = item
    return any(e == e2 for e2, _, _ in r.taken) if leaf is None else item in covered_leaves(guard_tree, r)


def item_json(edge_name, leaf_texts, event_json, item):
    if isinstance(item, Pair):
        return {"type": "BEHAVIOR", "trace": [event_json(b) for b in item.trace], "as": [event_json(b) for b in item.other]}
    if isinstance(item, Misplaced):
        return {"type": "ENTRY", "edge": edge_name(item.edge), "dict": item.dict, "as": {"type": "ABSENT"} if item.state is None else
                {"type": "VALUE"} if item.state == NO_STATE else {"type": "STATE", "state": item.state}}
    if isinstance(item, Misled):
        return {"type": "STATE", "edge": edge_name(item.edge), "as": item.state}
    if isinstance(item, Meeting):
        return {"type": "MEETING", "edge": edge_name(item.edge), "dict": item.dict, "alike": item.alike}
    e, leaf = item
    if leaf is None:
        return {"type": "EDGE", "edge": edge_name(e)}
    return {"type": "LEAF", "edge": edge_name(e), "leaf": leaf, "text": leaf_texts(e)[leaf]}


@dataclass(frozen=True)
class Items:
    """What the model extension file says of the items: the driver looks into none."""
    every: object = items    # edges -> guard_tree -> the record of all the places explored -> the items in order,
                             # perhaps without an end
    covers: object = covers  # guard_tree -> record -> item -> bool, a larger record covering no fewer


# The exploration

@dataclass(frozen=True)
class Record:
    """What a replay records, or a part of it: a Replay's evaluations, points, taken and visited, immutable, and what the
    sequence tells apart, which the driver adds."""
    evaluations: frozenset = frozenset()
    points: frozenset = frozenset()
    taken: frozenset = frozenset()
    visited: frozenset = frozenset()
    met: frozenset = frozenset()   # Meetings
    told: frozenset = frozenset()  # Pairs, or Misplaced and Misled for a model with dictionaries: see Tell

    def _parts(self):
        return self.evaluations, self.points, self.taken, self.visited, self.met, self.told

    def __or__(self, other):
        return Record(*(a | b for a, b in zip(self._parts(), other._parts())))

    def __and__(self, other):
        return Record(*(a & b for a, b in zip(self._parts(), other._parts())))

    def __sub__(self, other):
        return Record(*(a - b for a, b in zip(self._parts(), other._parts())))

    def __le__(self, other):
        return all(a <= b for a, b in zip(self._parts(), other._parts()))

    def __len__(self):
        return sum(map(len, self._parts()))


def record_of(r):
    return Record(frozenset(r.evaluations), frozenset(r.points), frozenset(r.taken), frozenset(r.visited), frozenset(r.met))


@dataclass
class Explored:
    first: frozenset  # the first place, the tau closure of the initial states
    base: Record      # what finding and observing the first place records
    steps: dict       # explored place -> [(fire, the next place or None after a tick, what the fire and observing the
                      # next place record)]
    pending: list     # the places found and not explored, in the order they were found

    def record(self):
        """The record of all the steps explored."""
        return union([self.base] * (self.first in self.steps) + [rec for out in self.steps.values() for _, _, rec in out])


def union(records):
    rs = list(records)
    return Record(*(frozenset().union(*parts) for parts in zip(*(r._parts() for r in rs)))) if rs else Record()


def explore_place(m, x, place):
    x.steps[place] = []
    if place in x.pending:
        x.pending.remove(place)
    for c in fires(m, Replay(place, set(), set(), set(), set(), set(), False)):
        r = apply(m, Replay(place, set(), set(), set(), set(), set(), False), c)
        if not r.ended:
            r = apply(m, r, OBSERVE)
        after = None if r.ended else r.states
        x.steps[place].append((c, after, record_of(r)))
        if after is not None and after not in x.steps and after not in x.pending:
            x.pending.append(after)


class NotReplayable(Exception):
    """The given sequences no replay takes: (line, step) pairs, both from 1, the first such step of each line."""


def explore(m, max_places, given=()):
    """The places explored: those the given sequences pass, then up to max_places others in the order found."""
    r = start(m)
    x = Explored(r.states, record_of(apply(m, r, OBSERVE)), {}, [r.states])
    bad = []
    for line, steps in enumerate(given, 1):
        place = x.first
        for n, c in enumerate(steps, 1):
            if place is not None and place not in x.steps:
                explore_place(m, x, place)
            after = [] if place is None else [place] if c == OBSERVE else [p for c2, p, _ in x.steps[place] if c2 == c]
            if not after:
                bad.append((line, n))
                break
            place = after[0]
    if bad:
        raise NotReplayable(bad)
    for _ in range(max_places):
        if not x.pending:
            break
        explore_place(m, x, x.pending[0])
    return x


# The plan

def paths(x, place):
    """The shortest sequence of steps from place to each explored place, places of fewer steps first."""
    out, queue = {place: ()}, [place]
    for p in queue:
        for c, q, _ in x.steps.get(p, ()):
            if q in x.steps and q not in out:
                out[q] = out[p] + (c,)
                queue.append(q)
    return out


class Tell:
    """What the test driver tells by a sequence, from outside: a Pair when such an implementation is found wrong by what the
    driver observes from the end of the trace on. It looks into the states of the spec alone. A place
    is named by one shortest sequence of events that leads to it, and a trace is such a name with one event more, or
    empty."""

    def __init__(self, m, x):
        self.m, self.x, self.look = m, x, looks(m)
        self.names = {p: tuple(c.event for c in path) for p, path in paths(x, x.first).items() if p in x.steps}
        self.moves = lru_cache(None)(lambda s: [(b, posts) for _, b, _, posts in self.look(s) if posts])
        self.accepted = lru_cache(None)(lambda s: frozenset(b for b, _ in self.moves(s) if not internal(b)))
        self.stable = lru_cache(None)(lambda s: not any(internal(b) for b, _ in self.moves(s)))
        self.close = lru_cache(None)(self._close)
        self.go = lru_cache(None)(lambda ss, b: self.close(frozenset(
            s2 for s in ss for b2, posts in self.moves(s) if b2 == b for s2 in posts if s2 is not None)))
        self.wrong = lru_cache(None)(self._wrong)
        self.arrive = lru_cache(None)(self._arrive_at)
        self.came = lru_cache(None)(self._came)
        self.held = lru_cache(None)(lambda s: tuple((x, frozenset(d.items())) for x, d in dicts(m, s).items()))
        self.others = lru_cache(None)(self._others)
        states = [s for p in x.steps for s in p]
        self.known = {}   # a dictionary -> the entries found in it
        self.beside = {}  # the dictionaries of a state -> the states found with them
        for s in dict.fromkeys(states):
            for x, d in dicts(m, s).items():
                for y in d.values():
                    self.known.setdefault(x, {})[y] = None
            self.beside.setdefault(self.held(s), []).append(s)

    def _close(self, ss):
        out, queue = set(ss), list(ss)
        for s in queue:
            new = {s2 for b, posts in self.moves(s) if internal(b) for s2 in posts} - out
            out |= new
            queue += new
        return frozenset(out)

    def _wrong(self, ss, place):
        """The states of ss where what the test driver observes is no failure of the spec at the place."""
        allowed = frozenset().union(*map(self.accepted, place))
        least = [self.accepted(n) for n in place if self.stable(n)]
        return frozenset(s for s in ss if not self.accepted(s) <= allowed
                         or self.stable(s) and not any(a <= self.accepted(s) for a in least))

    def _came(self, before, event, after):
        """What an arrival at the place after may be made of, by the visible event from the place before, or at the first
        place for None: the edges taken, and the entries changed as (edge, dictionary, key), each with whether every run
        does so."""
        def of(ss, ok):
            return dict.fromkeys((e, changed(self.m, s, s2)) for s in ss or () for e, b, _, posts in self.look(s) if ok(b)
                                 for s2 in posts if s2 is not None)
        edges, entries = {}, {}
        for steps, seen in (of(before, lambda b: b == event), True), (of(after, internal), False):
            for e, cs in steps:
                edges[e] = edges.get(e, False) or seen and len({e2 for e2, _ in steps}) == 1
                for x, k in cs:
                    entries[e, x, k] = entries.get((e, x, k), False) or seen and all(e2 == e and (x, k) in cs2 for e2, cs2 in steps)
        return tuple(edges.items()), tuple(entries.items())

    def _arrive(self, trace, place, came):
        """The implementations to tell from the spec at the place: (its item, the states it may be in with nothing wrong
        seen, whether it may have stopped short of the sequence or not be this one, whether it may have been told)."""
        if not self.known:
            return [(Pair(trace, name), q, False, False) for q, name in self.names.items() if q != place]
        edges, entries = came
        return [(Misplaced(e, x, q), wrong, not sure, False) for (e, x, k), sure in entries for q, wrong in self.others(place, x, k)] + [
                (Misled(e, q), wrong, not sure, False) for e, sure in edges for q, wrong in self._elsewhere(place)]

    def _others(self, place, x, k):
        """The entries found in the dictionary x that none of the states of the place has at the key k, and no entry: what
        each is in, with the place it makes there."""
        now = {s: dicts(self.m, s)[x].get(k) for s in place if x in dicts(self.m, s)}
        out = []
        for y in [None, *self.known.get(x, ())]:
            if y not in now.values():
                wrong = frozenset(s2 for s in now for s2 in [self.m.put_entry(x, k, y, s)] if s2 is not None)
                if wrong:
                    out.append((in_state(self.m, y), self.close(wrong)))
        return out

    def _elsewhere(self, place):
        """The states found with the dictionaries of a state of the place that are not in the place: the state ID of each
        with the place it makes."""
        return [(self.m.state_id(s), self.close(frozenset([s])))
                for here in dict.fromkeys(map(self.held, place)) for s in self.beside.get(here, ()) if s not in place]

    def _observe(self, place, open_, sure, maybe):
        left = []
        for pair, ss, stopped, seen in open_:
            wrong = self.wrong(ss, place)
            if wrong:
                maybe.add(pair)
                if wrong == ss and not stopped:
                    sure.add(pair)
            if ss - wrong and not (stopped and (seen or wrong)):
                left.append((pair, ss - wrong, stopped, seen or bool(wrong)))
        return left

    def _arrive_at(self, trace, place, came):
        """What the observation on the arrival at the place tells: as fire."""
        sure, maybe = set(), set()
        left = self._observe(place, self._arrive(trace, place, came), sure, maybe)
        return tuple(left), frozenset(sure), frozenset(maybe)

    def fire(self, place, open_, c, after):
        """What the fire c from the place to the place after, and the observation there, tell: (the pairs not told yet, those
        told whatever the implementation does, those told if it does so)."""
        if after is None:
            return (), frozenset(), frozenset()
        b, sure, maybe = c.event, set(), set()
        gone = [(pair, self.go(self.close(ss), b), stopped or any(self.stable(s) and b not in self.accepted(s) for s in self.close(ss)), seen)
                for pair, ss, stopped, seen in open_]
        left = self._observe(after, gone, sure, maybe)
        left2, sure2, maybe2 = self.arrive(self.names[place] + (b,), after, self.came(place, b, after))
        return (*left, *left2), sure2 | sure, maybe2 | maybe

    def every(self):
        """The pairs some sequence on the places explored may tell."""
        if self.x.first not in self.x.steps:
            return frozenset()
        arrivals = [((), self.x.first, self.came(None, None, self.x.first))] + [
            (self.names[p] + (c.event,), q, self.came(p, c.event, q)) for p, out in self.x.steps.items() for c, q, _ in out if q is not None]
        pairs = [(pair, (place, ss)) for trace, place, came in arrivals
                 for pair, ss, _, _ in self._arrive(trace, place, came)]
        back, queue = {node: [] for _, node in pairs}, [node for node in dict.fromkeys(node for _, node in pairs)]
        for place, ss in queue:
            for c, q, _ in self.x.steps.get(place, ()):
                more = (q, self.go(ss, c.event)) if q is not None else None
                if more and more[1]:
                    if more not in back:
                        back[more] = []
                        queue.append(more)
                    back[more].append((place, ss))
        told = {(place, ss) for place, ss in back if self.wrong(ss, place)}
        queue = list(told)
        for node in queue:
            new = [n for n in dict.fromkeys(back[node]) if n not in told]
            told.update(new)
            queue += new
        return frozenset(pair for pair, node in pairs if node in told)


class Walk(NamedTuple):
    """Where a sequence is, given by its fires."""
    place: object  # None after a tick
    open: tuple    # the pairs not told yet
    runs: dict     # state -> what every run that came to it by the last fire records, less what all of them do


class Walker:
    """Goes along sequences on the places explored, each place observed, and tells what each fire adds to the records."""

    def __init__(self, m, x):
        self.x, self.tell, self.certain = x, Tell(m, x), Certain(m)
        self.init = {s: Record() for s in m.init()}
        self.out = {p: {c: (q, rec) for c, q, rec in out} for p, out in x.steps.items()}

    def start(self):
        """(the walk of the sequence of no fire, what it adds to what is certain, to what is possible)."""
        open_, sure, maybe = self.tell.arrive((), self.x.first, self.tell.came(None, None, self.x.first))
        return Walk(self.x.first, open_, self.init), Record(told=sure), self.x.base | Record(told=maybe)

    def fire(self, walk, c):
        after, rec = self.out[walk.place][c]
        open_, sure, maybe = self.tell.fire(walk.place, walk.open, c, after)
        runs = self.certain.cross(walk.runs, 1, c.event)
        every = reduce(and_, runs.values())
        return (Walk(after, open_, {s: r - every for s, r in runs.items()}), every | Record(told=sure), rec | Record(told=maybe))

    def ended(self, walk):
        """What is certain, besides, when the sequence ends here."""
        return self.certain.end(walk.runs, 0 if walk.place is None else 1)

    def records(self, steps):
        """(what is certain, what is possible) of a sequence."""
        walk, sure, maybe = self.start()
        sures, maybes = [sure], [maybe]
        for c in steps:
            walk, sure, maybe = self.fire(walk, c)
            sures.append(sure)
            maybes.append(maybe)
        return union(sures + [self.ended(walk)]), union(maybes)


class Totals:
    """The records of the sequences chosen, which grow and shrink in place."""

    def __init__(self, guard_tree, objective):
        self.records = Record(*(set() for _ in range(6))), Record(*(set() for _ in range(6)))
        self.score = lambda: objective(guard_tree, *self.records)

    def add(self, *recs):
        """Adds the records, and gives what they had not: what take needs to undo it."""
        new = []
        for mine, rec in zip(self.records, recs):
            for a, b in zip(mine._parts(), rec._parts()):
                more = b - a
                a |= more
                new.append(more)
        return new

    def take(self, new):
        for a, b in zip((a for r in self.records for a in r._parts()), new):
            a -= b

    def score_with(self, *recs):
        """The score with the records, None if they add nothing."""
        new = self.add(*recs)
        try:
            return self.score() if any(new) else None
        finally:
            self.take(new)


class Node(NamedTuple):
    """A way to go on from the sequences chosen."""
    walk: Walk      # of the last sequence, None when there is none
    moves: tuple    # (whether a new sequence starts, the fires)
    sure: Record    # what the moves add for certain, less what the last sequence adds by ending here
    maybe: Record


class Planner:
    """Chooses the new sequences by the order of the scores alone. A new sequence is here its fires. It goes on from the
    best it finds up to HORIZON events ahead; where no such way raises the score, by the shortest that does. So the
    time grows with the events, not with a power of them."""

    HORIZON = 3

    def __init__(self, m, x, objective, given=()):
        self.x, self.walker = x, Walker(m, x)
        self.near = lru_cache(None)(self._near)
        self.totals = Totals(m.guard_tree, objective)
        for s in given:
            told = self.walker.records([c for c in s if c != OBSERVE])
            self.totals.add(certain(m, s) | Record(told=told[0].told), record_of(replay(m, s)) | Record(told=told[1].told))

    def _near(self, place, most):
        """For each place at most most - 1 fires away, and each of its candidates, the shortest fires to the place and the
        candidate, the fewest fires first."""
        out, seen, queue = [], {place}, [(place, ())]
        for p, path in queue:
            if len(path) >= most:
                break
            for c, q, _ in self.x.steps.get(p, ()):
                out.append(path + (c,))
                if q in self.x.steps and q not in seen:
                    seen.add(q)
                    queue.append((q, path + (c,)))
        return out

    def ways(self, node, most):
        """The nodes one way ahead, of at most most fires: on with the last sequence, or by a new one."""
        starts = []
        if node.walk is not None and node.walk.place is not None:
            starts.append((False, node.walk, node.sure, node.maybe))
        walk, sure, maybe = self.walker.start()
        ended = self.walker.ended(node.walk) if node.walk is not None else Record()
        starts.append((True, walk, node.sure | ended | sure, node.maybe | maybe))
        ways = []
        for new, walk, sure, maybe in starts:
            ways.append(self._along(new, walk, sure, maybe, node.moves, most))
        return merge(*ways, key=lambda n: len(n.moves[-1][1]))

    def _along(self, new, walk, sure, maybe, moves, most):
        done = {(): (walk, sure, maybe)}
        for path in self.near(walk.place, most):
            before, sure, maybe = done[path[:-1]]
            after, more, may = self.walker.fire(before, path[-1])
            done[path] = after, sure | more, maybe | may
            yield Node(after, moves + ((new, path),), sure | more, maybe | may)

    def score(self, node):
        ended = self.walker.ended(node.walk) if node.walk is not None else Record()
        return self.totals.score_with(node.sure | ended, node.maybe)

    def ahead(self, node, most):
        """The best node up to most events ahead, None if none raises the score, the fewest events breaking a tie: for each
        number of events, it goes on from the best alone, the larger record breaking a tie."""
        best, top = None, self.totals.score()
        levels = {0: (top, 0, node)}  # the number of events -> the best node there, after its score and its size
        for n in range(most + 1):
            if n not in levels:
                continue
            value, _, at = levels[n]
            if value > top:
                best, top = at, value
            for more in self.ways(at, most - n) if n < most else ():
                value, k, size = self.score(more), n + len(more.moves[-1][1]), len(more.sure) + len(more.maybe)
                if value is not None and (k not in levels or value > levels[k][0] or value == levels[k][0] and size > levels[k][1]):
                    levels[k] = value, size, more
        return best

    def nearest(self, node, most):
        """The first node one way ahead that raises the score, None if there is none."""
        top = self.totals.score()
        for more in self.ways(node, most):
            value = self.score(more)
            if value is not None and value > top:
                return more
        return None

    def extended(self, new, left):
        """The sequences new, of the totals, with what raises the score and fits left events."""
        new, none = list(new), Record()
        walk, sure, maybe = self.walker.start()
        alone = Node(walk, ((True, ()),), sure, maybe)
        value = self.score(alone)
        at = Node(None, (), none, none)
        if value is not None and value > self.totals.score() and not left:
            at = alone
        while at is not None:
            for starts, path in at.moves:
                if starts:
                    new.append(path)
                else:
                    new[-1] += path
                left -= len(path)
            self.totals.add(at.sure, at.maybe)
            here = Node(at.walk, (), none, none)
            at = (self.ahead(here, min(left, self.HORIZON)) or self.nearest(here, left)) if left else None
            if at is None and here.walk is not None:
                self.totals.add(self.walker.ended(here.walk), none)
        value = self.score(alone)
        if value is not None and value > self.totals.score():
            new.append(())
            self.totals.add(sure | self.walker.ended(walk), maybe)
        return new

    def needed(self, new):
        """The sequences new less each one the score does not need, which leaves the totals."""
        recs = [self.walker.records(s) for s in new]
        count = Counter(e for rec in recs for e in self._elements(rec))
        kept = []
        for s, rec in zip(new, recs):
            alone = [set() for _ in range(12)]
            for i, e in self._elements(rec):
                if count[i, e] == 1 and (i, e) not in self.fixed:
                    alone[i].add(e)
            value = self.totals.score()
            self.totals.take(alone)
            if self.totals.score() < value:
                self.totals.add(Record(*alone[:6]), Record(*alone[6:]))
                kept.append(s)
            else:
                count.subtract(self._elements(rec))
        return kept

    @staticmethod
    def _elements(recs):
        return [(i, e) for i, part in enumerate(p for r in recs for p in r._parts()) for e in part]

    def plan(self, max_events):
        """The sequences chosen, less each one the score does not need, with each trial that raises the score and fits the
        limit; the totals are then theirs."""
        if self.x.first not in self.x.steps:
            return []
        self.fixed = set(self._elements(self.totals.records))
        new = []
        while True:
            more = self.extended(new, max_events - sum(map(len, new)))
            kept = self.needed(more)
            if kept == more:
                return kept
            new = kept


# The report

def looks(m):
    """state -> what a run at the state meets: (edge, event, what evaluating the guard records, the post-states, None for
    a tick), each state looked at once."""
    def look(s):
        return [(e, b, Record(frozenset([(e, tuple(m.leaves(e, s, b)))]), frozenset([(e, s, b)])),
                 [] if not m.guard(e, s, b) else [None] if b == TICK else m.trans(e, s, b)) for e, b in bound_out(m, s)]
    return lru_cache(None)(look)


class Certain:
    """What every run matching a sequence records: the meet over the runs, which may go on with internal events after the
    last step. What the runs have recorded when they come out of a fire depends on the steps so far alone, so that it is
    kept for the sequences that go on."""

    def __init__(self, m):
        self.m, self.look = m, looks(m)
        self.after = lru_cache(None)(self._after)
        self.took = lru_cache(None)(lambda e, s, b, s2: Record(taken=frozenset([(e, s, b)]), met=frozenset(meetings(m, e, s, [s2]))))

    def __call__(self, steps):
        fired, observations = self._split(tuple(steps))
        return self.end(self.after(fired), observations)

    def end(self, entries, observations):
        """The meet of the runs that end after the observations, from the entries."""
        known = self._stay(entries, observations, None)
        finals = [rec for (n, _), rec in known.items() if n == observations]
        return reduce(and_, finals) if finals else Record()

    @staticmethod
    def _split(steps):
        """(the steps up to the last fire, the number of the observations after it)."""
        n = len(steps)
        while n and steps[n - 1] == OBSERVE:
            n -= 1
        return steps[:n], len(steps) - n

    def _after(self, fired):
        """State -> the meet of the runs that come to it by the last fire of fired; None is the end after a tick."""
        if not fired:
            return {s: Record() for s in self.m.init()}
        before, observations = self._split(fired[:-1])
        return self.cross(self.after(before), observations, fired[-1].event)

    def cross(self, entries, observations, event):
        """State -> the meet of the runs that come to it by the fire of the event after the observations, from the entries."""
        out = {}
        for (n, s), rec in self._stay(entries, observations, event).items():
            for e, b, _, posts in self.look(s) if n == observations and s is not None else ():
                if b == event:
                    for s2 in posts:
                        passed = rec | self.took(e, s, b, s2)
                        out[s2] = out[s2] & passed if s2 in out else passed
        return out

    def _stay(self, entries, observations, ahead):
        """(the number of observations made, state) -> the meet of the runs there before the fire of ahead."""
        known, queue = {}, [((0, s), rec) for s, rec in entries.items()]
        while queue:
            (n, s), rec = queue.pop(0)
            looked = self.look(s) if s is not None else []
            rec |= union(new for _, b, new, _ in looked if internal(b) or b == ahead)
            rec |= Record(visited=frozenset([s] if s is not None else []))
            if (n, s) in known:
                met = known[n, s] & rec
                if met == known[n, s]:
                    continue
                rec = met
            known[n, s] = rec
            if n < observations:
                queue.append(((n + 1, s), rec | union(new for _, _, new, _ in looked)))
            queue += [((n, s2), rec | self.took(e, s, b, s2)) for e, b, _, posts in looked if internal(b) for s2 in posts]
        return known


def certain(m, steps):
    return Certain(m)(steps)


def status_of(covers, sure, maybe, explored, otherwise):
    """The status of an item, as the coverage report gives it: covers says whether a record covers the item, sure is what
    every run of the sequences records, maybe what some run may and explored what the places explored give."""
    for name, rec in (("COVERED", sure), ("MAY_BE_COVERED", maybe), ("LEFT", explored)):
        if covers(rec):
            return name
    return otherwise


def report(m, x, its, max_items, sure, maybe, every):
    """([(item, its status)] for the first max_items items, whether there are others)."""
    explored = x.record() | Record(told=every)
    first = list(islice(its.every(m.edges, m.guard_tree, explored), max_items + 1))

    def status(item):
        return status_of(lambda rec: its.covers(m.guard_tree, rec, item), sure, maybe, explored,
                         "UNKNOWN" if x.pending else "UNREACHABLE")

    return [(item, status(item)) for item in first[:max_items]], len(first) > max_items


def generate(m, objective, max_events, max_places, max_items, given=(), its=Items()):
    """(the new sequences, the report), the objective taking the guard trees of m, what is certain and what is possible."""
    x = explore(m, max_places, given)
    p = Planner(m, x, objective, given)
    new = p.plan(max_events)
    return [observed(s) for s in new], report(m, x, its, max_items, *p.totals.records, p.walker.tell.every())
