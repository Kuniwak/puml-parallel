"""6. The test generation driver (DRIVER_ja.md#テスト生成ドライバー) and the objective functions CSDF gives
(DRIVER_ja.md#目的関数), finite mode.

A step is FIRE(b) for a visible event b or ✓, or OBSERVE. Replaying steps from the τ closure of the initial
states keeps the set of states the model may be in, and records the evaluations it makes: (edge, leaves) for every
guard it evaluates, and the edges whose transitions it follows.

The driver explores the places (the sets of states the model may be in) up to a limit, then plans sequences on the part
explored, each from the initial states, their steps up to another limit; and it reports the coverage of each item, an
edge or a leaf of an edge's guard.
"""
import json
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from dataclasses import dataclass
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
    taken: set          # edges whose transitions were followed
    ended: bool         # ✓ was fired


def bound_out(m, s):
    """(edge, event) of each out-edge of s and each event the event enumerator gives for it."""
    return [(e, b) for e in out_edges(m, s) for b in m.events(e, s)]


def evaluate_at(m, r, s, e, b):
    """Evaluates the guard of e at s and b, records it, and gives the post-states it allows."""
    r.evaluations.add((e, tuple(m.leaves(e, s, b))))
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
                    r.taken.add(e)
                for s2 in posts:
                    if s2 not in out:
                        out.add(s2)
                        frontier.append(s2)
    return frozenset(out)


def start(m):
    r = Replay(frozenset(), set(), set(), False)
    r.states = close(m, r, m.init())
    return r


def apply(m, r, step):
    """The replay r after step, a copy."""
    r = Replay(r.states, set(r.evaluations), set(r.taken), r.ended)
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
                    r.taken.add(e)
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


def candidates(m, r):
    """The steps the driver may take next: the visible events some state may take (guard true and a post-state), then ✓, then OBSERVE. None after ✓."""
    if r.ended:
        return []
    fires = set()
    for s in r.states:
        for e, b in bound_out(m, s):
            if not internal(b) and m.guard(e, s, b) and (b == TICK or m.trans(e, s, b)):
                fires.add(b)
    visible = sorted((b for b in fires if b != TICK), key=model_text)
    return [Fire(b) for b in visible] + ([Fire(TICK)] if TICK in fires else []) + [OBSERVE]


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


def mcdc(guard_tree, r):
    """The guard MC/DC of the replay: the number of its covered leaves."""
    return len(covered_leaves(guard_tree, r))


def edge_coverage(guard_tree, r):
    """The number of edges whose transitions the replay followed."""
    return len(r.taken)


# The exploration

@dataclass(frozen=True)
class Record:
    """What a replay records, or a part of it: a Replay's evaluations and taken, immutable."""
    evaluations: frozenset = frozenset()
    taken: frozenset = frozenset()

    def __or__(self, other):
        return Record(self.evaluations | other.evaluations, self.taken | other.taken)

    def __le__(self, other):
        return self.evaluations <= other.evaluations and self.taken <= other.taken

    def __len__(self):
        return len(self.evaluations) + len(self.taken)


def record_of(r):
    return Record(frozenset(r.evaluations), frozenset(r.taken))


@dataclass
class Explored:
    first: frozenset  # the first place, the tau closure of the initial states
    base: Record      # what finding the first place records
    steps: dict       # explored place -> [(step, the next place or None after a tick, what the step records)]
    pending: list     # the places found and not explored, in the order they were found

    def record(self):
        """The record of all the steps explored."""
        return union(rec | self.base for out in self.steps.values() for _, _, rec in out)


def union(records):
    out = Record()
    for rec in records:
        out |= rec
    return out


def explore_place(m, x, place):
    x.steps[place] = []
    if place in x.pending:
        x.pending.remove(place)
    for c in candidates(m, Replay(place, set(), set(), False)):
        r = apply(m, Replay(place, set(), set(), False), c)
        after = None if r.ended else r.states
        x.steps[place].append((c, after, record_of(r)))
        if after is not None and after not in x.steps and after not in x.pending:
            x.pending.append(after)


class NotReplayable(Exception):
    """The given sequences no replay takes: (line, step) pairs, both from 1, the first such step of each line."""


def items(m):
    """The items: each edge as (edge, None), then each leaf of its guard as (edge, its number)."""
    return [it for _, e, _ in m.edges for it in [(e, None)] + [(e, i) for i in leaf_ids(m.guard_tree(e))]]


def covered_items(m, rec):
    return {(e, None) for e in rec.taken} | covered_leaves(m.guard_tree, rec)


def edge_distances(m):
    """For each state ID, the number of edges to each state ID, every guard taken as true."""
    out = {src: set() for src, _, _ in m.edges}
    for src, _, dst in m.edges:
        out[src].add(dst)
    d = {}
    for a in out:
        d[a], queue = {a: 0}, [a]
        for u in queue:
            for v in out.get(u, ()):
                if v is not None and v not in d[a]:
                    d[a][v] = d[a][u] + 1
                    queue.append(v)
    return d


def explore(m, max_places, given=()):
    """The places explored: those the given sequences pass, then up to max_places others, until none is left or the steps
    explored cover every item. It takes in turn the place nearest to the source of an edge with an item left, by
    edge_distances, and the place of the fewest steps from the first."""
    r = start(m)
    x = Explored(r.states, record_of(r), {}, [r.states])
    bad = []
    for line, steps in enumerate(given, 1):
        place = x.first
        for n, c in enumerate(steps, 1):
            if place is not None and place not in x.steps:
                explore_place(m, x, place)
            after = [p for c2, p, _ in x.steps[place] if c2 == c] if place is not None else []
            if not after:
                bad.append((line, n))
                break
            place = after[0]
    if bad:
        raise NotReplayable(bad)
    src, distances, depth = {e: s for s, e, _ in m.edges}, edge_distances(m), {x.first: 0}
    for turn in range(max_places):
        left = set(items(m)) - covered_items(m, x.record())
        if not left or not x.pending:
            break
        queue = [x.first]
        depth = {x.first: 0}
        for p in queue:
            for _, q, _ in x.steps.get(p, ()):
                if q is not None and q not in depth:
                    depth[q] = depth[p] + 1
                    queue.append(q)
        near = lambda p: min((distances.get(m.state_id(s), {}).get(src[e], float("inf")) for s in p for e, _ in left),
                             default=float("inf"))
        explore_place(m, x, min(x.pending, key=near if turn % 2 == 0 else depth.get))
    return x


# The plan

def walk(x, steps):
    """The record of the sequence steps on the places explored."""
    place, rec = x.first, x.base
    for c in steps:
        place, new = next((p, new) for c2, p, new in x.steps[place] if c2 == c)
        rec |= new
    return rec


def total(x, seqs):
    return union(walk(x, s) for s in seqs)


def shortest_addition(m, x, rec, item):
    """The sequences of the fewest steps in all that cover the item together with the record rec, on the places explored;
    None where the steps explored do not cover it."""
    e, leaf = item

    def part(r):  # what of a record matters to the item
        return Record(frozenset(v for v in r.evaluations if v[0] == e) if leaf is not None else frozenset(),
                      r.taken & {e} if leaf is None else frozenset())

    level, seen = [(None, part(rec), ())], set()
    while level:
        nxt = []
        for place, got, seqs in level:
            if item in covered_items(m, got):
                return [list(s) for s in seqs]
            for at, before, base in ((place, seqs, Record()), (x.first, seqs + ((),), x.base)):
                for c, p, new in x.steps.get(at, ()):
                    q = (p, got | part(new | base))
                    if q not in seen:
                        seen.add(q)
                        nxt.append((*q, before[:-1] + (before[-1] + (c,),)))
        level = nxt
    return None


def beam(m, x, objective, max_steps, rec0, width=20):
    """The new sequences of the largest value the beam search finds, the fewest steps breaking a tie: a move goes on from
    the place, or from the first place in a new sequence, by a shortest path to a step that records something new."""
    values = {}

    def value(rec):
        if rec not in values:
            values[rec] = objective(m.guard_tree, rec)
        return values[rec]

    def moves(place, rec, base):
        paths, queue = {place: ()}, [place]
        for p in queue:
            for c, q, new in x.steps.get(p, ()):
                new |= base
                path = paths[p] + ((c, new),)
                if not new <= rec:
                    yield path, q
                if q is not None and q not in paths:
                    paths[q] = path
                    queue.append(q)

    best, level = ((value(rec0), 0), ()), [(0, None, rec0, ())]
    while level:
        nxt = {}
        for n, place, rec, seqs in level:
            for at, new_sequence, base in ((place, False, Record()), (x.first, True, x.base)):
                for path, q in moves(at, rec, base):
                    n2, rec2 = n + len(path), rec | union(new for _, new in path)
                    steps = tuple(c for c, _ in path)
                    seqs2 = seqs + (steps,) if new_sequence else seqs[:-1] + (seqs[-1] + steps,)
                    if n2 <= max_steps and ((q, rec2) not in nxt or n2 < nxt[q, rec2][0]):
                        nxt[q, rec2] = (n2, seqs2)
        found = [(n, q, rec, seqs) for (q, rec), (n, seqs) in nxt.items()]
        for n, _, rec, seqs in found:
            if (value(rec), -n) > best[0]:
                best = ((value(rec), -n), seqs)
        by_value = sorted(found, key=lambda f: (-value(f[2]), -len(f[2]), f[0]))
        by_rate = sorted(found, key=lambda f: ((value(rec0) - value(f[2])) / f[0], -len(f[2]) / f[0]))
        level = list({(f[1], f[2]): f for f in by_value[:width // 2] + by_rate[:width // 2]}.values())
    return [list(s) for s in best[1]]


def plan(m, x, objective, max_steps, given=()):
    """The new sequences: those of the beam search, less each one the value does not need, with the shortest addition of
    each item left that raises the value and fits the steps left."""
    value = lambda seqs: objective(m.guard_tree, total(x, list(given) + seqs))
    new = beam(m, x, objective, max_steps, total(x, given))
    while True:
        for s in list(new):
            rest = list(new)
            rest.remove(s)
            if value(rest) >= value(new):
                new = rest
        for item in items(m):
            add = shortest_addition(m, x, total(x, list(given) + new), item)
            if add and sum(map(len, new + add)) <= max_steps and value(new + add) > value(new):
                new += add
                break
        else:
            return new


# The report

def certain(m, steps):
    """What every run matching the sequence records: the meet over the runs, which may go on with internal events after
    the last step. A run is at (the number of steps matched, the state)."""
    def evaluations(s, wanted):
        return Record(frozenset((e, tuple(m.leaves(e, s, b))) for e, b in bound_out(m, s) if wanted(b)))

    ends = []
    known = {}
    queue = [((0, s), Record()) for s in m.init()]
    while queue:
        (i, s), rec = queue.pop(0)
        ahead = next((c.event for c in steps[i:] if c != OBSERVE), None)
        rec |= evaluations(s, lambda b: internal(b) or b == ahead)
        if (i, s) in known:
            met = Record(known[i, s].evaluations & rec.evaluations, known[i, s].taken & rec.taken)
            if met == known[i, s]:
                continue
            rec = met
        known[i, s] = rec
        if i < len(steps) and steps[i] == OBSERVE:
            queue.append(((i + 1, s), rec | evaluations(s, lambda b: True)))
        for e, b in bound_out(m, s):
            fires = i < len(steps) and steps[i] != OBSERVE and b == steps[i].event
            if not (fires or internal(b)) or not m.guard(e, s, b):
                continue
            passed = rec | Record(taken=frozenset([e]))
            if b == TICK:
                ends.append(((i, s, e), passed))
            else:
                queue += [((i + fires, s2), passed) for s2 in m.trans(e, s, b)]
    last = {at: rec for at, rec in ends}  # the last visit of a node has its meet
    finals = list(last.values()) + [rec for (i, _), rec in known.items() if i == len(steps)]
    if not finals:
        return Record()
    return Record(frozenset.intersection(*(r.evaluations for r in finals)), frozenset.intersection(*(r.taken for r in finals)))


def report(m, x, objective, max_steps, given, new):
    """The status of each item, in the order of items."""
    seqs = list(given) + new
    rec = total(x, seqs)
    sure, maybe = covered_items(m, union(certain(m, s) for s in seqs)), covered_items(m, rec)
    out = []
    for item in items(m):
        if item in sure:
            status = "COVERED"
        elif item in maybe:
            status = "MAY_BE_COVERED"
        else:
            add = shortest_addition(m, x, rec, item)
            if add is None:
                status = "UNKNOWN" if x.pending else "UNREACHABLE"
            elif objective(m.guard_tree, rec | total(x, add)) > objective(m.guard_tree, rec):
                status = "LEFT_BY_MAX_STEPS"
            else:
                status = "LEFT_BY_OBJECTIVE"
        out.append((item, status))
    return out


def generate(m, objective, max_steps, max_places, given=()):
    """(the new sequences, the report), the objective taking the guard trees of m (its guard_tree) and a record."""
    x = explore(m, max_places, given)
    new = plan(m, x, objective, max_steps, given)
    return new, report(m, x, objective, max_steps, given, new)
