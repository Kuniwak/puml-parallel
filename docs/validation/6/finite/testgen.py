"""6. The test generation driver (DRIVER_ja.md#テスト生成ドライバー) and the objective functions CSDF gives
(DRIVER_ja.md#目的関数), finite mode.

A step is FIRE(b) for a visible event b or ✓, or OBSERVE. Replaying steps from the τ closure of the initial
states keeps the set of states the model may be in, and records the evaluations it makes: (edge, leaves) and
(edge, state, event) for every guard it evaluates, (edge, state, event) for the transitions it follows, and the states. What every run matching
the steps records is certain, and what the replay records is possible.

The driver explores the places (the sets of states the model may be in) up to a limit, then plans sequences on the part
explored, each from the initial states, their events up to another limit; a sequence observes at every place, as the test
driver does, which counts for nothing. It knows nothing of the score of the objective
but its order, and nothing of the items it reports but whether a record covers one.
"""
import json
from functools import lru_cache, reduce
from itertools import islice
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from dataclasses import dataclass
from operator import and_
from model import TICK, internal, out_edges
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "3", "finite"))
from guard import evaluate, leaf_ids  # noqa: E402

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
    ended: bool         # ✓ was fired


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
                for s2 in posts:
                    if s2 not in out:
                        out.add(s2)
                        frontier.append(s2)
    r.visited |= out
    return frozenset(out)


def start(m):
    r = Replay(frozenset(), set(), set(), set(), set(), False)
    r.states = close(m, r, m.init())
    return r


def apply(m, r, step):
    """The replay r after step, a copy."""
    r = Replay(r.states, set(r.evaluations), set(r.points), set(r.taken), set(r.visited), r.ended)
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
    """The (edge, leaf) pairs some two evaluations of the edge show to decide its guard alone: they differ in that leaf
    only, and the guard's values differ (unique cause)."""
    covered = set()
    by_edge = {}
    for e, ls in r.evaluations:
        by_edge.setdefault(e, set()).add(ls)
    for e, vs in by_edge.items():
        tree = guard_tree(e)
        for v in vs:
            for w in vs:
                diff = [i for i in range(len(v)) if v[i] != w[i]]
                if len(diff) == 1 and evaluate(tree, list(v)) != evaluate(tree, list(w)):
                    covered.add((e, diff[0]))
    return covered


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
    """The standard objective: what is covered for certain, then what may be, then how wide the search is."""
    both = lambda r: mcdc(guard_tree, r) + edge_coverage(guard_tree, r)
    return both(certain), both(possible), breadth(guard_tree, possible)


def items(edges, guard_tree):
    """The standard items: each edge as (edge, None), then each leaf of its guard as (edge, its number)."""
    for _, e, _ in edges:
        yield e, None
        for i in leaf_ids(guard_tree(e)):
            yield e, i


def covers(guard_tree, r, item):
    e, leaf = item
    return any(e == e2 for e2, _, _ in r.taken) if leaf is None else item in covered_leaves(guard_tree, r)


def item_json(edge_name, item):
    e, leaf = item
    return {"type": "EDGE", "edge": edge_name(e)} if leaf is None else {"type": "LEAF", "edge": edge_name(e), "leaf": leaf}


@dataclass(frozen=True)
class Items:
    """What the model extension file says of the items: the driver looks into none."""
    every: object = items    # edges -> guard_tree -> the items in order, perhaps without an end
    covers: object = covers  # guard_tree -> record -> item -> bool, a larger record covering no fewer


# The exploration

@dataclass(frozen=True)
class Record:
    """What a replay records, or a part of it: a Replay's evaluations, points, taken and visited, immutable."""
    evaluations: frozenset = frozenset()
    points: frozenset = frozenset()
    taken: frozenset = frozenset()
    visited: frozenset = frozenset()

    def __or__(self, other):
        return Record(self.evaluations | other.evaluations, self.points | other.points, self.taken | other.taken,
                      self.visited | other.visited)

    def __and__(self, other):
        return Record(self.evaluations & other.evaluations, self.points & other.points, self.taken & other.taken,
                      self.visited & other.visited)

    def __le__(self, other):
        return self.evaluations <= other.evaluations and self.points <= other.points and self.taken <= other.taken \
            and self.visited <= other.visited

    def __len__(self):
        return len(self.evaluations) + len(self.points) + len(self.taken) + len(self.visited)


def record_of(r):
    return Record(frozenset(r.evaluations), frozenset(r.points), frozenset(r.taken), frozenset(r.visited))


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
    return Record(*(frozenset().union(*(getattr(r, part) for r in rs)) for part in ("evaluations", "points", "taken", "visited")))


def explore_place(m, x, place):
    x.steps[place] = []
    if place in x.pending:
        x.pending.remove(place)
    for c in fires(m, Replay(place, set(), set(), set(), set(), False)):
        r = apply(m, Replay(place, set(), set(), set(), set(), False), c)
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

def walk(x, steps):
    """(the place after the fires steps, or None after a tick; the record, every place observed), on the places explored."""
    place, rec = x.first, x.base
    for c in steps:
        place, new = next((p, new) for c2, p, new in x.steps[place] if c2 == c)
        rec |= new
    return place, rec


def paths(x, place):
    """The shortest sequence of steps from place to each explored place, places of fewer steps first."""
    out, queue = {place: ()}, [place]
    for p in queue:
        for c, q, _ in x.steps.get(p, ()):
            if q in x.steps and q not in out:
                out[q] = out[p] + (c,)
                queue.append(q)
    return out


def ways_on(x, place):
    """For each explored place and each of its candidates, the shortest path to the place and the candidate."""
    return [path + (c,) for p, path in paths(x, place).items() for c, _, _ in x.steps.get(p, ())]


class Planner:
    """Chooses the new sequences by the order of the scores alone. A new sequence is here its fires."""

    def __init__(self, m, x, objective, given=()):
        self.given = union(certain(m, s) for s in given), union(record_of(replay(m, s)) for s in given)
        self.walk = lru_cache(None)(lambda s: walk(x, s))
        self.certain = lru_cache(None)(lambda s, meet=Certain(m): meet(observed(s)))
        self.ways_on = lru_cache(None)(lambda place: ways_on(x, place))
        self.value = lru_cache(None)(lambda sure, maybe: objective(m.guard_tree, sure, maybe))
        self.trials = [()] * (x.first in x.steps) + self.ways_on(x.first)

    def records(self, seqs):
        """(what is certain, what is possible) of the given sequences and seqs."""
        return (union([self.given[0], *map(self.certain, seqs)]), union([self.given[1], *(self.walk(s)[1] for s in seqs)]))

    def score(self, seqs):
        return self.value(*self.records(seqs))

    def extended(self, seqs):
        """seqs with one more trial, or with its last sequence going on."""
        yield from (seqs + (s,) for s in self.trials if s)
        if seqs and self.walk(seqs[-1])[0] is not None:
            yield from (seqs[:-1] + (seqs[-1] + s,) for s in self.ways_on(self.walk(seqs[-1])[0]))

    def search(self, max_events, width=4):
        """The sequences of the largest score found, the fewest events breaking a tie: for each number of events in all, it
        goes on from the width best, the larger record breaking a tie."""
        levels = {0: {None: ((), self.records(()))}}
        best = ()
        for n in range(max_events + 1):
            found = sorted(levels.pop(n, {}).values(), key=lambda f: len(f[1][0]) + len(f[1][1]), reverse=True)
            found.sort(key=lambda f: self.value(*f[1]), reverse=True)
            for seqs, recs in found[:width]:
                if self.value(*recs) > self.score(best):
                    best = seqs
                for more in self.extended(seqs):
                    k = sum(map(len, more))
                    if k > max_events:
                        continue
                    after = self.records(more)
                    if after != recs:
                        levels.setdefault(k, {}).setdefault((self.walk(more[-1])[0], after), (more, after))
        return best

    def plan(self, max_events):
        """The sequences of the search, less each one the score does not need, with each trial that raises the score and
        fits the limit."""
        new = self.search(max_events)
        while True:
            for s in new:
                rest = list(new)
                rest.remove(s)
                if self.score(rest) >= self.score(new):
                    new = tuple(rest)
            for s in self.trials:
                if sum(map(len, new)) + len(s) <= max_events and self.score(new + (s,)) > self.score(new):
                    new += (s,)
                    break
            else:
                return new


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

    def __call__(self, steps):
        fired, observations = self._split(tuple(steps))
        known = self._stay(self.after(fired), observations, None)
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
        out = {}
        if not fired:
            return {s: Record() for s in self.m.init()}
        before, observations = self._split(fired[:-1])
        for (n, s), rec in self._stay(self.after(before), observations, fired[-1].event).items():
            for e, b, _, posts in self.look(s) if n == observations and s is not None else ():
                if b == fired[-1].event:
                    for s2 in posts:
                        passed = rec | Record(taken=frozenset([(e, s, b)]))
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
            queue += [((n, s2), rec | Record(taken=frozenset([(e, s, b)]))) for e, b, _, posts in looked if internal(b) for s2 in posts]
        return known


def certain(m, steps):
    return Certain(m)(steps)


def report(m, x, its, max_items, sure, maybe):
    """([(item, its status)] for the first max_items items, whether there are others)."""
    first = list(islice(its.every(m.edges, m.guard_tree), max_items + 1))
    explored = x.record()

    def status(item):
        for name, rec in (("COVERED", sure), ("MAY_BE_COVERED", maybe), ("LEFT", explored)):
            if its.covers(m.guard_tree, rec, item):
                return name
        return "UNKNOWN" if x.pending else "UNREACHABLE"

    return [(item, status(item)) for item in first[:max_items]], len(first) > max_items


def generate(m, objective, max_events, max_places, max_items, given=(), its=Items()):
    """(the new sequences, the report), the objective taking the guard trees of m, what is certain and what is possible."""
    x = explore(m, max_places, given)
    p = Planner(m, x, objective, given)
    new = p.plan(max_events)
    return [observed(s) for s in new], report(m, x, its, max_items, *p.records(new))
