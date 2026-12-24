"""A prototype: planning tests for a promoted diagram without exploring the places of the whole.

The places of the whole grow as the product of what the instances can be. Their parts do not: each edge of a local diagram
and each state it could wrongly lead to is met by one instance, and what a Promotion adds concerns two instances at a time.
So the planner lists items of these two sorts, and searches the sequences of the whole that cover them. A sequence is one
the whole can take: a sync or a constrain that is in the way is met by moving the instances it asks about first.

The items, for a dictionary d, a local state q, an event c and the local state t that c leads to from q:
  edge d q c       c is taken from q
  pair d q c x     after it, something can be done in t and not in x, or the reverse: t is not mistaken for x
  half c d         every part of the sync c is ready but d's
  held c           every part of c is ready and the constrain on c does not hold
  beside d q c     c is taken from q with another instance in d: it is still there after it
  twin d q c       c is taken from q with another instance in d that could take c: it stays where it is
What it misses: a fault that needs three instances. Limits of the prototype: a local diagram is deterministic, a sync
takes the same key in each of its dictionaries, and the search brings one instance after another to where it is needed, so
that it gives up an item, which stays in left, when only another order leads there.
"""
import random
from collections import deque

WAYS = 3   # how many of the nearest states of a goal are tried
DEPTH = 3  # how many syncs and constrains in the way of one another are followed


class System:
    """A global state gives the local state of each instance, None for no instance: that of key k in dictionary d is at
    d * keys + k. An event is (name, key). locals_[d] gives of each local state the events it takes and where they lead,
    syncs the dictionaries that take an event together, and constrains the dictionary an event looks at, and the states
    its instance may be in."""

    def __init__(self, locals_, syncs, constrains, keys):
        self.locals, self.syncs, self.constrains, self.keys = locals_, syncs, constrains, keys
        self.parts = {c: (d,) for d, g in enumerate(locals_) for out in g.values() for c in out}
        self.parts.update(syncs)
        self.initial = (None,) * (len(locals_) * keys)

    def ready(self, g, c, k):
        return [d for d in self.parts[c] if c in self.locals[d][g[d * self.keys + k]]]

    def holds(self, g, c, k):
        if c not in self.constrains:
            return True
        d, states = self.constrains[c]
        return g[d * self.keys + k] in states

    def can(self, g, event):
        return self.holds(g, *event) and len(self.ready(g, *event)) == len(self.parts[event[0]])

    def fire(self, g, event):
        c, k = event
        g = list(g)
        for d in self.parts[c]:
            g[d * self.keys + k] = self.locals[d][g[d * self.keys + k]][c]
        return tuple(g)


class Planner:
    """extend() adds the best way it finds to an item, on the sequence at hand or on a new one, until none is found."""

    def __init__(self, system, sample=10, seed=0):
        self.system, self.sample = system, sample
        self.paths = [{q: self._paths(g, q) for q in g} for g in system.locals]
        self.looking = [[c for c, (e, _) in system.constrains.items() if e == d] for d in range(len(system.locals))]
        self.items = set(self._items())
        self.left = set(self.items)       # not covered; at the end, those no way was found to
        queue = sorted(self.items, key=repr)
        random.Random(seed).shuffle(queue)
        self.queue = deque(sorted(queue, key=lambda item: item[0] == "pair"))
        self.sequences, self.events = [[]], 0
        self.at, self.open = system.initial, []
        self.left -= self._seen_at(self.at, [], range(system.keys))[0]

    def _items(self):
        s = self.system
        for d, g in enumerate(s.locals):
            for q, out in g.items():
                for c, t in out.items():
                    yield "edge", d, q, c
                    for x in g:
                        if self._telling(d, t, x) is not None:
                            yield "pair", d, q, c, x
                    if s.keys > 1:
                        yield "beside", d, q, c
                        if q is not None:
                            yield "twin", d, q, c
        for c, ds in s.syncs.items():
            for d in ds:
                yield "half", c, d
        for c in s.constrains:
            yield "held", c

    @staticmethod
    def _paths(g, q):
        """The shortest events from q to each local state."""
        paths, queue = {q: ()}, deque([q])
        while queue:
            x = queue.popleft()
            for c, t in g[x].items():
                if t not in paths:
                    paths[t] = paths[x] + (c,)
                    queue.append(t)
        return paths

    def _telling(self, d, t, x):
        """The shortest events both states can take after which they can do different things, and one of these."""
        g, seen, queue = self.system.locals[d], {(t, x)}, deque([(t, x, ())])
        while queue:
            a, b, path = queue.popleft()
            different = g[a].keys() ^ g[b].keys()
            if different:
                return path, min(different)
            for c in g[a]:
                after = g[a][c], g[b][c]
                if after not in seen:
                    seen.add(after)
                    queue.append((*after, path + (c,)))
        return None

    # What a sequence covers.

    def _seen_at(self, g, open_, keys):
        """The items seen covered by what can be done at g, and the pairs still open. An open pair is (item, dictionary,
        key, the local state the instance would be in)."""
        s, got, still = self.system, set(), []
        for pair in open_:
            item, d, k, x = pair
            i = d * s.keys + k
            mistaken = g[:i] + (x,) + g[i + 1:]
            changed = s.locals[d][x].keys() ^ s.locals[d][g[i]].keys()
            if any(s.can(g, (c, k)) != s.can(mistaken, (c, k)) for c in (*changed, *self.looking[d])):
                got.add(item)
            else:
                still.append(pair)
        for k in keys:
            for c, ds in s.syncs.items():
                ready = s.ready(g, c, k)
                if len(ready) == len(ds) - 1:
                    got.add(("half", c, next(d for d in ds if d not in ready)))
            for c in s.constrains:
                if not s.holds(g, c, k) and len(s.ready(g, c, k)) == len(s.parts[c]):
                    got.add(("held", c))
        return got, still

    def _take(self, g, event, open_):
        """(the state after the event, the items covered, the pairs then open)."""
        s, (c, k) = self.system, event
        after, got, pairs = s.fire(g, event), set(), []
        for item, d, j, x in open_:
            if j == k and d in s.parts[c]:
                if c not in s.locals[d][x]:
                    continue
                x = s.locals[d][x][c]
            pairs.append((item, d, j, x))
        for d in s.parts[c]:
            q = g[d * s.keys + k]
            got.add(("edge", d, q, c))
            pairs += [(("pair", d, q, c, x), d, k, x) for x in s.locals[d] if ("pair", d, q, c, x) in self.left]
            for other in (g[d * s.keys + j] for j in range(s.keys) if j != k):
                if other is not None:
                    got.add(("beside", d, q, c))
                    if c in s.locals[d][other]:
                        got.add(("twin", d, q, c))
        told, pairs = self._seen_at(after, pairs, (k,))
        return after, got | told, pairs

    # Ways to an item: each returns (the state it leads to, the events), or None when it finds none.

    def _bring(self, g, d, k, goal, busy, depth):
        """Brings the instance k of d into a state of goal; the busy instances are not moved on purpose."""
        i = d * self.system.keys + k
        paths = self.paths[d][g[i]]
        for t in sorted((t for t in goal if t in paths), key=lambda t: len(paths[t]))[:WAYS]:
            at, events = g, []
            for c in paths[t]:
                way = self._enable(at, c, k, busy | {(d, k)}, depth)
                if way is None or way[0][i] != at[i]:
                    break
                at = self.system.fire(way[0], (c, k))
                events += way[1] + [(c, k)]
            else:
                return at, events
        return None

    def _bring_all(self, g, k, goals, busy, depth):
        """Brings the instance k of each dictionary into its goal, one after another."""
        events = []
        for d, goal in goals:
            if g[d * self.system.keys + k] not in goal:
                way = None if (d, k) in busy else self._bring(g, d, k, goal, busy, depth)
                if way is None:
                    return None
                g = way[0]
                events += way[1]
        return g, events

    def _takers(self, d, c):
        return [q for q, out in self.system.locals[d].items() if c in out]

    def _needs(self, c):
        """The states c asks its parts, and the instance its constrain looks at, to be in."""
        needs = [(d, self._takers(d, c)) for d in self.system.parts[c]]
        if c in self.system.constrains:
            needs.append(self.system.constrains[c])
        return needs

    def _enable(self, g, c, k, busy, depth):
        """Makes the event possible."""
        events = []
        for _ in range(2):  # meeting one need may undo another
            if self.system.can(g, (c, k)):
                return g, events
            way = self._bring_all(g, k, self._needs(c), busy, depth - 1) if depth else None
            if way is None:
                return None
            g = way[0]
            events = events + way[1]
        return (g, events) if self.system.can(g, (c, k)) else None

    def _way(self, g, item, k):
        """The events from g that cover the item by the instance k."""
        s, kind, none = self.system, item[0], frozenset()
        if kind == "half":
            _, c, late = item
            way = self._bring_all(g, k, [(d, [q for q, out in s.locals[d].items() if (c in out) != (d == late)])
                                         for d in s.syncs[c]], none, DEPTH)
            return way and way[1]
        if kind == "held":
            c = item[1]
            e, states = s.constrains[c]
            way = self._bring_all(g, k, [(d, self._takers(d, c)) for d in s.parts[c]]
                                  + [(e, [q for q in s.locals[e] if q not in states])], none, DEPTH)
            return way and way[1]
        d, q, c = item[1:4]
        events = []
        if kind in ("beside", "twin"):
            others = [x for x, out in s.locals[d].items() if x is not None and (kind == "beside" or c in out)]
            way = self._bring_all(g, (k + 1) % s.keys, [(d, others)], none, DEPTH)
            if way is None:
                return None
            g, events = way
        for step in (lambda g: self._bring_all(g, k, [(d, [q])], none, DEPTH),
                     lambda g: self._enable(g, c, k, frozenset([(d, k)]), DEPTH)):
            way = step(g)
            if way is None:
                return None
            g = way[0]
            events = events + way[1]
        g, events = s.fire(g, (c, k)), events + [(c, k)]
        return events + self._tell(g, d, k, item[4]) if kind == "pair" else events

    def _tell(self, g, d, k, x):
        """The events after which the instance k of d is seen not to be in x, as far as a way is found."""
        busy, events = frozenset([(d, k)]), []
        path, last = self._telling(d, g[d * self.system.keys + k], x)
        for c in path:
            way = self._enable(g, c, k, busy, DEPTH - 1)
            if way is None:
                return events
            g = self.system.fire(way[0], (c, k))
            events += way[1] + [(c, k)]
        way = self._bring_all(g, k, [(e, goal) for e, goal in self._needs(last) if e != d], busy, DEPTH - 1)
        return events if way is None else events + way[1]

    def extend(self):
        """Adds the best of the ways to a few of the items left. Whether it did."""
        s = self.system
        while self.left:
            best, tried = None, []
            while self.queue and len(tried) < self.sample:
                item = self.queue.popleft()
                if item in self.left:
                    tried.append(item)
            if not tried:
                return False
            for item in tried:
                found = False
                for g, open_, new in ((self.at, self.open, False), (s.initial, [], True)):
                    if new and not self.sequences[-1]:
                        continue
                    for k in range(s.keys):
                        events = self._way(g, item, k)
                        if not events:
                            continue
                        at, pairs, got = g, open_, set()
                        for event in events:
                            at, covered, pairs = self._take(at, event, pairs)
                            got |= covered
                        got &= self.left
                        found = found or item in got
                        value = len(got) / (len(events) + new), -len(events)
                        if got and (best is None or value > best[0]):
                            best = value, events, new, at, pairs, got
                if found:
                    self.queue.append(item)  # an item no way covers is given up: it stays in left
            if best:
                _, events, new, self.at, self.open, got = best
                if new:
                    self.sequences.append([])
                self.sequences[-1] += events
                self.events += len(events)
                self.left -= got
                return True
        return False
