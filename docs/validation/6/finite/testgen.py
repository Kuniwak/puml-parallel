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
from functools import lru_cache, reduce
from itertools import islice
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from dataclasses import dataclass
from typing import NamedTuple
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
    return _covered_leaves(guard_tree, frozenset(r.evaluations))


@lru_cache(4096)
def _covered_leaves(guard_tree, evaluations):
    covered = set()
    by_edge = {}
    for e, ls in evaluations:
        by_edge.setdefault(e, set()).add(ls)
    for e, vs in by_edge.items():
        tree = guard_tree(e)
        for v in vs:
            for w in vs:
                diff = [i for i in range(len(v)) if v[i] != w[i]]
                if len(diff) == 1 and evaluate(tree, list(v)) != evaluate(tree, list(w)):
                    covered.add((e, diff[0]))
    return frozenset(covered)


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
    of the pairs told apart."""
    both = lambda r: mcdc(guard_tree, r) + edge_coverage(guard_tree, r)
    return both(certain), both(possible), breadth(guard_tree, possible) + len(possible.told)


class Pair(NamedTuple):
    """An implementation to tell from the spec, by what is seen from outside: after the trace it goes on as the spec does
    after the other trace."""
    trace: tuple  # of events
    other: tuple


def items(edges, guard_tree, explored):
    """The standard items: each edge as (edge, None), then each leaf of its guard as (edge, its number), then each pair
    the places explored can tell, shorter traces first."""
    for _, e, _ in edges:
        yield e, None
        for i in leaf_ids(guard_tree(e)):
            yield e, i
    yield from sorted(explored.told, key=lambda p: (len(p.trace), len(p.other), model_text(p)))


def covers(guard_tree, r, item):
    if isinstance(item, Pair):
        return item in r.told
    e, leaf = item
    return any(e == e2 for e2, _, _ in r.taken) if leaf is None else item in covered_leaves(guard_tree, r)


def item_json(edge_name, event_json, item):
    if isinstance(item, Pair):
        return {"type": "BEHAVIOR", "trace": [event_json(b) for b in item.trace], "as": [event_json(b) for b in item.other]}
    e, leaf = item
    return {"type": "EDGE", "edge": edge_name(e)} if leaf is None else {"type": "LEAF", "edge": edge_name(e), "leaf": leaf}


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
    told: frozenset = frozenset()  # Pairs: see Tell

    def _parts(self):
        return self.evaluations, self.points, self.taken, self.visited, self.told

    def __or__(self, other):
        return Record(*(a | b for a, b in zip(self._parts(), other._parts())))

    def __and__(self, other):
        return Record(*(a & b for a, b in zip(self._parts(), other._parts())))

    def __le__(self, other):
        return all(a <= b for a, b in zip(self._parts(), other._parts()))

    def __len__(self):
        return sum(map(len, self._parts()))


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
    return Record(*(frozenset().union(*parts) for parts in zip(*(r._parts() for r in rs)))) if rs else Record()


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


class Tell:
    """What the test driver tells by a sequence, from outside: a Pair when such an implementation is found wrong by what the
    driver observes from the end of the trace on. It looks into the states of the spec alone. A place
    is named by one shortest sequence of events that leads to it, and a trace is such a name with one event more, or
    empty."""

    def __init__(self, m, x):
        self.x, self.look = x, looks(m)
        self.names = {p: tuple(c.event for c in path) for p, path in paths(x, x.first).items() if p in x.steps}
        self.moves = lru_cache(None)(lambda s: [(b, posts) for _, b, _, posts in self.look(s) if posts])
        self.accepted = lru_cache(None)(lambda s: frozenset(b for b, _ in self.moves(s) if not internal(b)))
        self.stable = lru_cache(None)(lambda s: not any(internal(b) for b, _ in self.moves(s)))
        self.close = lru_cache(None)(self._close)
        self.fire = lru_cache(None)(lambda ss, b: self.close(frozenset(
            s2 for s in ss for b2, posts in self.moves(s) if b2 == b for s2 in posts if s2 is not None)))
        self.wrong = lru_cache(None)(self._wrong)
        self.after = lru_cache(None)(self._after)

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

    def _arrive(self, trace, place):
        """The implementations to tell from the spec at the place: (pair, the states it may be in with nothing wrong seen,
        whether it may have stopped short of the sequence, whether it may have been told)."""
        return [(Pair(trace, name), q, False, False) for q, name in self.names.items() if q != place]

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

    def _after(self, steps):
        """(the place after the fires steps, the pairs not told, those told whatever the implementation does, those told if
        it does so)."""
        if not steps:
            if self.x.first not in self.x.steps:
                return self.x.first, [], frozenset(), frozenset()
            sure, maybe = set(), set()
            return self.x.first, self._observe(self.x.first, self._arrive((), self.x.first), sure, maybe), frozenset(sure), frozenset(maybe)
        place, open_, sure, maybe = self.after(steps[:-1])
        b = steps[-1].event
        after = next(p for c, p, _ in self.x.steps[place] if c == steps[-1])
        if after is None:
            return None, [], sure, maybe
        gone = [(pair, self.fire(self.close(ss), b), stopped or any(self.stable(s) and b not in self.accepted(s) for s in self.close(ss)), seen)
                for pair, ss, stopped, seen in open_]
        sure, maybe = set(sure), set(maybe)
        left = self._observe(after, gone + self._arrive(self.names[place] + (b,), after), sure, maybe)
        return after, left, frozenset(sure), frozenset(maybe)

    def __call__(self, steps):
        """(the pairs every such implementation is told by, those some may be told by)."""
        return self.after(tuple(steps))[2:]

    def every(self):
        """The pairs some sequence on the places explored may tell."""
        if self.x.first not in self.x.steps:
            return frozenset()
        arrivals = [((), self.x.first)] + [(self.names[p] + (c.event,), q) for p, out in self.x.steps.items() for c, q, _ in out if q is not None]
        pairs = [(pair, (place, ss)) for trace, place in arrivals for pair, ss, _, _ in self._arrive(trace, place)]
        back, queue = {node: [] for _, node in pairs}, [node for node in dict.fromkeys(node for _, node in pairs)]
        for place, ss in queue:
            for c, q, _ in self.x.steps.get(place, ()):
                more = (q, self.fire(ss, c.event)) if q is not None else None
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


class Planner:
    """Chooses the new sequences by the order of the scores alone. A new sequence is here its fires."""

    def __init__(self, m, x, objective, given=()):
        self.tell = Tell(m, x)
        told = [self.tell(c for c in s if c != OBSERVE) for s in given]
        self.given = (union([certain(m, s) for s in given] + [Record(told=sure) for sure, _ in told]),
                      union([record_of(replay(m, s)) for s in given] + [Record(told=maybe) for _, maybe in told]))
        self.place = lambda s: self.tell.after(s)[0]
        self.possible = lru_cache(None)(lambda s: walk(x, s)[1] | Record(told=self.tell(s)[1]))
        self.certain = lru_cache(None)(lambda s, meet=Certain(m): meet(observed(s)) | Record(told=self.tell(s)[0]))
        self.ways_on = lru_cache(None)(lambda place: ways_on(x, place))
        self.value = lru_cache(None)(lambda sure, maybe: objective(m.guard_tree, sure, maybe))
        self.trials = [()] * (x.first in x.steps) + self.ways_on(x.first)

    def records(self, seqs):
        """(what is certain, what is possible) of the given sequences and seqs."""
        return (union([self.given[0], *map(self.certain, seqs)]), union([self.given[1], *map(self.possible, seqs)]))

    def score(self, seqs):
        return self.value(*self.records(seqs))

    def extended(self, seqs, recs):
        """(seqs with one more trial, or with its last sequence going on, their records), recs being those of seqs."""
        ways = [(seqs, recs, s) for s in self.trials if s]
        if seqs and self.place(seqs[-1]) is not None:
            before = self.records(seqs[:-1])
            ways += [(seqs[:-1], before, seqs[-1] + s) for s in self.ways_on(self.place(seqs[-1]))]
        for kept, (sure, maybe), s in ways:
            yield kept + (s,), lambda s=s, sure=sure, maybe=maybe: (sure | self.certain(s), maybe | self.possible(s))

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
                for more, records in self.extended(seqs, recs):
                    k = sum(map(len, more))
                    if k > max_events:
                        continue
                    after = records()
                    if after != recs:
                        levels.setdefault(k, {}).setdefault((self.place(more[-1]), after), (more, after))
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


def report(m, x, its, max_items, sure, maybe, every):
    """([(item, its status)] for the first max_items items, whether there are others)."""
    explored = x.record() | Record(told=every)
    first = list(islice(its.every(m.edges, m.guard_tree, explored), max_items + 1))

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
    return [observed(s) for s in new], report(m, x, its, max_items, *p.records(new), p.tell.every())
