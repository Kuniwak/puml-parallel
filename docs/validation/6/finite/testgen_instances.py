"""A prototype: planning tests for the model of a promoted diagram, its guards and posts evaluated, by its instances.

It is testgen_promotion.py on a model instead of on the drawing of a diagram: the whole is never explored, and a way to
an item is searched on the local diagrams, but each step is taken on the model. So a sequence is one the model can take
whatever its guards say, of the values, of the keys of a sync or of another dictionary. A place is the set of the states
the model may be in, as in testgen.py: an internal event may have happened or not.

Beside the model, the planner needs to know which state variables are dictionaries (Instances). The rest is in the model:
the value of a dictionary gives the local state of each instance, and the name of an edge the local edges it is made of.
The planner evaluates an edge on the state variables it reads alone (its hint), and so once for all the states that differ
elsewhere.
"""
import os
import random
import sys
from collections import Counter, deque
from itertools import product
from typing import NamedTuple

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite"))
import load  # noqa: E402,F401
import ir  # noqa: E402
from glue import BUILTINS, PythonGuard, binding, fdict, render_python, unbound  # noqa: E402
from model import Hidden, internal, tried_events  # noqa: E402
from testgen import Record, covered_leaves, deciding_pairs  # noqa: E402

WAYS, DEPTH, TRIES = 3, 3, 4
WITNESSES = 12  # how many ways to an evaluation of a guard are kept
MOST = 300  # how many instances of a dictionary, a local state and its values, are listed


class Part(NamedTuple):
    """What an edge does to one instance: the local edge it is made of."""
    dict: str
    source: object  # a local state ID, None for no instance
    target: object
    name: str       # tells apart the local edges between two states


class Instances:
    """The model of a promoted IR m, its expressions Python, evaluated edge by edge. inputs gives the values tried on
    each channel, and defs the definitions of DEFS that the expressions use. A state is (state ID, the values of its state variables)."""

    def __init__(self, m, inputs, defs=None):
        self.scope = {**BUILTINS, **(defs or {})}
        out = ir.promote_all(m)
        if out.tag != "Ok":
            raise ValueError(out[1])
        self.dicts = list(dict.fromkeys(p.p_dict for _, p in m.ir_promotes))  # what the IR has to keep after promote
        dict_of = {i: p.p_dict for i, p in m.ir_promotes}
        with_value = {repr(ir.C("PromotionLifted", i, n)): ir.pattern_field(ir.inner_pattern(ev)) is not None
                      for i, p in m.ir_promotes if p.p_ir
                      for n, ev in [(e.ls_name, e.ls_pattern) for e in p.p_ir.l_starts]
                      + [(e.e_name, e.e_pattern) for e in p.p_ir.l_edges] + [(e.le_name, e.le_pattern) for e in p.p_ir.l_ends]}
        promoted = out[1]
        self.vars = {i: [v for v, _ in s.st_vars] for i, s in promoted.ir_states}
        self.edges, self.parts, self.valued, self.tried, self.reads, self.writes, self.code = [], [], [], [], [], [], []
        self.guards = []
        for e in promoted.ir_edges:
            names = e.e_name[1] if e.e_name.tag == "PromotionSync" else [e.e_name] if e.e_name.tag == "PromotionLifted" else []
            star = lambda q: None if q == "[*]" else q
            self.edges.append(e)
            self.parts.append(tuple(Part(dict_of[n[1]], star(n[2][2]), star(n[2][4]), "".join(n[2][3])) for n in names))
            self.valued.append(bool(names) and with_value[repr(names[0])])
            pattern = unbound(e.e_pattern, lambda x: eval(render_python(x), dict(BUILTINS)))
            self.tried.append(tried_events(pattern, inputs, None))
            self.reads.append([self.vars[e.e_src].index(v) + 1 for v in dict.fromkeys(e.e_reads)])
            self.writes.append([v for v in dict.fromkeys(e.e_writes)])
            self.code.append(tuple(compile(render_python(x), "edge", "eval") for x in (e.e_guard, e.e_post)))
            self.guards.append(PythonGuard(e.e_guard))
        self.keys = {d: [] for d in self.dicts}
        for c, bs in enumerate(self.tried):
            for b in bs:
                for part, k in zip(self.parts[c], self.keys_of(c, b)):
                    if k not in self.keys[part.dict]:
                        self.keys[part.dict].append(k)
        self.init = [(promoted.ir_start.s_dst, *(d[v] for v in self.vars[promoted.ir_start.s_dst]))
                     for d in eval(render_python(promoted.ir_start.s_post), dict(BUILTINS))]
        self.moves, self.values, self.evaluated = {}, {}, 0

    def keys_of(self, c, b):
        """The key of each part of the edge c in the event b."""
        if not self.parts[c]:
            return ()
        w, keys = (b.event if isinstance(b, Hidden) else b)[1], []
        for _ in self.parts[c][1:]:
            keys.append(w[0])
            w = w[1]
        return (*keys, w[0] if self.valued[c] else w)

    def steps(self, c, s):
        """What the edge c can do at s: of each event its guard allows, the post-states."""
        e = self.edges[c]
        if e.e_src != s[0]:
            return {}
        at = c, tuple(s[i] for i in self.reads[c])
        if at not in self.moves:
            self.moves[at] = out = {}
            guard, post = self.code[c]
            env = {**self.scope, **dict(zip(self.vars[s[0]], s[1:]))}
            for b in self.tried[c]:
                self.evaluated += 1
                scope = {**env, **binding(e.e_pattern, b)}
                if eval(guard, scope):
                    posts = [{v: p[v] for v in self.writes[c]} for p in eval(post, scope)]
                    if posts:
                        out[b] = posts
        pre = dict(zip(self.vars[s[0]], s[1:]))
        return {b: [(e.e_dst, *({**pre, **p}[v] for v in self.vars[e.e_dst])) for p in posts] for b, posts in self.moves[at].items()}

    def can(self, c, s):
        """The events the guard of the edge c allows at s."""
        at = c, tuple(s[i] for i in self.reads[c])
        if at not in self.moves:
            self.steps(c, s)
        return self.moves.get(at, {}) if self.edges[c].e_src == s[0] else {}

    def leaves(self, c, s):
        """The truth values of the leaves of the guard of the edge c at s, of each event tried: None of a leaf that Python
        does not evaluate, as one that reads an instance after a leaf that is false where the instance is not there."""
        e = self.edges[c]
        if e.e_src != s[0]:
            return {}
        at = c, tuple(s[i] for i in self.reads[c])
        if at not in self.values:
            self.values[at] = out = {}
            env = {**self.scope, **dict(zip(self.vars[s[0]], s[1:]))}
            for b in self.tried[c]:
                out[b] = tuple(self.guards[c].evaluate({**env, **binding(e.e_pattern, b)}))
        return self.values[at]

    def view(self, s, d, k):
        """The instance of the key k in the dictionary d at s: (local state ID, the values of its state variables), None
        for no instance."""
        return s[self.vars[s[0]].index(d) + 1].get(k)

    def put(self, s, d, k, instance):
        """s with that instance in its place."""
        i = self.vars[s[0]].index(d) + 1
        rest = {j: x for j, x in s[i].items() if j != k}
        return s[:i] + (fdict(rest if instance is None else {**rest, k: instance}),) + s[i + 1:]


class Witness(NamedTuple):
    """Instances with which a guard has an evaluation: (dictionary, key, instance) each, None for no instance."""
    moved: tuple   # those the edge moves
    around: tuple  # those of the other dictionaries the guard reads, of every key


class Sample:
    """At most most of the items added, each of them as likely as any other (reservoir sampling)."""

    def __init__(self, most, random):
        self.most, self.random, self.items, self.added = most, random, [], 0

    def add(self, item):
        self.added += 1
        if len(self.items) < self.most:
            self.items.append(item)
        elif (n := self.random.randrange(self.added)) < self.most:
            self.items[n] = item


def local_id(instance):
    return None if instance is None else instance[0]


class Planner:
    """extend() adds the best way it finds to an item, on the sequence at hand or on a new one, until none is found.

    The items, for an edge c of the model and the number i of one of its parts:
      edge c        c is taken
      false c       the parts of c are in the states it leaves, for some keys, and the guard forbids an event of these keys
      half c i      so are the other parts, and the part i is not
      pair c i x    after c, what can be done shows that the instance of the part i is not in the local state x, or, for
                    x the state it is in, that the values of its state variables are not others
      beside c i    c is taken with another instance in the dictionary of the part i
      twin c i      c is taken with another instance there that is in the state the part i leaves
      leaf c i      two evaluations of the guard of c, which may be apart, differ in its value and, of the leaves known in
                    both, in the leaf i alone

    The instances a dictionary can hold are listed first (_list), each edge tried on them with the instances of the
    other dictionaries, one at a time, that it needs or that change what it makes, put into the state by hand. An edge
    no such try takes is in never and has no item: it may be one no sequence takes, or need more than one instance it
    does not move, or an instance beyond MOST or a surrounding beyond around, tries that fail counted; cut says whether
    either limit left something out. A leaf (c, i) that no two evaluations listed so show is in undecided and has no
    item: it may decide nothing alone, or need what the listing did not try.

    The items count what some run of the sequences shows; report tells what every run shows."""

    def __init__(self, model, sample=10, seed=0, around=4):
        """around is how many surrounding instances of a kind, a dictionary and a local state, an edge is tried with once it
        can be taken."""
        self.model, self.sample, self.random, self.around = model, sample, random.Random(seed), around
        self.uses, self.out, self.readers = {}, {d: {None: set()} for d in model.dicts}, {}
        self.internal = [c for c, bs in enumerate(model.tried) if bs and internal(bs[0])]
        self.visible = [c for c, bs in enumerate(model.tried) if bs and not internal(bs[0])]
        for c, parts in enumerate(model.parts):
            for i, part in enumerate(parts):
                self.uses.setdefault(part, []).append((c, i))
                self.out[part.dict].setdefault(part.source, set()).add(part)
                self.out[part.dict].setdefault(part.target, set())
        self.order = {part: n for n, part in enumerate(self.uses)}
        self.readers = {}
        for c in self.visible:
            for v in model.reads[c]:
                self.readers.setdefault(v, []).append(c)
        self.places, self.enabled_at, self.count = {}, {}, Counter()
        self.guard_tree = lambda c: model.guards[c].tree
        self.witnesses = [{} for _ in model.edges]  # of each edge, each evaluation of its guard listed: a Sample of its Witnesses
        self._list()
        self._list_elsewhere()
        listed = Record(evaluations=frozenset((c, v) for c, found in enumerate(self.witnesses) for v in found))
        # Sorted, so that the plan does not depend on the order of a set.
        self.deciding = {leaf: sorted(pairs, key=repr) for leaf, pairs in sorted(deciding_pairs(self.guard_tree, listed).items())}
        self.undecided = {(c, i) for c, guard in enumerate(model.guards) for i in range(len(guard.texts))} - self.deciding.keys()
        self.items = set(self._items())
        self.about = {}  # of each place of a state variable in a state, the false and half items of the edges that read it
        self.beside = {}  # and the state variables the visible edges that read it read
        for c, reads in enumerate(model.reads):
            for v in reads:
                self.about.setdefault(v, []).extend(i for i in self.items if i[0] in ("false", "half") and i[1] == c)
                if c in self.visible:
                    self.beside.setdefault(v, set()).update(reads)
        self.leaves_of = {}  # of each edge, its leaf items
        for item in self.items:
            if item[0] == "leaf":
                self.leaves_of.setdefault(item[1], []).append(item)
        self.evaluating = {}  # of each place of a state variable in a state, the edges with leaf items that read it
        for c in self.leaves_of:
            for v in model.reads[c]:
                self.evaluating.setdefault(v, []).append(c)
        self.evaluations = {c: frozenset() for c in self.leaves_of}  # what the sequences evaluated
        self.stable = {}
        self.left, self.tries = set(self.items), Counter()
        queue = sorted(self.items, key=repr)
        self.random.shuffle(queue)
        self.queue = deque(sorted(queue, key=lambda item: item[0] == "pair"))
        self.sequences, self.events = [[]], 0
        self.first, taken = self._close(model.init)
        self.at, self.open = self.first, []
        everything = set(range(1, len(model.init[0])))
        self.left -= {("edge", c) for c, _, _ in taken} | self._seen_at(self.at, [], everything)[0]
        self._keep(self._evaluated(self.first, self.leaves_of))

    def _list(self):
        """moves gives of each dictionary the instances found and, of each, the local edges it can take with what they make
        of it; ready of each (edge, part) the instances with which the edge can be taken, and falsable the edges whose
        guard was seen false on instances that are where the edge leaves."""
        model = self.model
        self.moves = {d: {None: {}} for d in model.dicts}
        self.ready, self.falsable, tried, taken, of_kind, grown = {}, set(), set(), set(), Counter(), True
        self.cut, first = False, next(iter(model.init))
        while grown:
            grown = False
            before = {d: list(found) for d, found in self.moves.items()}
            for c, parts in enumerate(model.parts):
                if not parts or first[0] != model.edges[c].e_src:
                    continue
                reads = [model.vars[first[0]][v - 1] for v in model.reads[c]]
                also = [d for d in dict.fromkeys(reads) if d in model.dicts and d not in {p.dict for p in parts}]
                each = [[x for x in before[p.dict] if local_id(x) == p.source] for p in parts]
                for instances in product(*each):
                    # The guard may ask something of the dictionaries the edge does not move: nothing there, or one instance.
                    # What the edge makes may depend on it too, so that every kind of surrounding is tried: until the edge
                    # is taken with one, on every instance; after that, on self.around of each kind.
                    around = [()] + [((d, k, x),) for d in also for x in before[d] if x is not None for k in model.keys[d]]
                    for others in around:
                        kind = c, instances, tuple((d, local_id(x)) for d, _, x in others)
                        if (c, instances, others) in tried:
                            continue
                        if (c, instances) in taken and of_kind[kind] >= self.around:
                            self.cut = True
                            continue
                        tried.add((c, instances, others))
                        of_kind[kind] += 1
                        if self._try(first, c, instances, others):
                            taken.add((c, instances))
                            grown = True
        self.never = {c for c, parts in enumerate(model.parts) if parts and (c, 0) not in self.ready}
        self.cut |= any(len(found) >= MOST for found in self.moves.values())
        self.known = {d: {} for d in model.dicts}
        for d, found in self.moves.items():
            for x in found:
                self.known[d].setdefault(local_id(x), {})[x] = None

    def _try(self, s, c, instances, others):
        """Takes the edge c by the instances, with every choice of their keys. Whether one is allowed."""
        model, parts, done = self.model, self.model.parts[c], False
        for d, k, x in others:
            s = model.put(s, d, k, x)
        for keys in self._keys_tried(c):
            at = s
            for part, k, x in zip(parts, keys, instances):
                at = model.put(at, part.dict, k, x)
            steps = model.steps(c, at)
            bs = self._with_keys(c, keys)
            self._witness(c, at, bs, tuple((p.dict, k, x) for p, k, x in zip(parts, keys, instances)))
            if any(b not in steps for b in bs):
                self.falsable.add(c)
            for b in bs:
                for after in steps.get(b, ()):
                    done = True
                    for i, (part, k, x) in enumerate(zip(parts, keys, instances)):
                        self.ready.setdefault((c, i), {})[x] = None
                        y = model.view(after, part.dict, k)
                        self.moves[part.dict][x].setdefault(part, {})[y] = None
                        if y not in self.moves[part.dict] and len(self.moves[part.dict]) < MOST:
                            self.moves[part.dict][y] = {}
        return done

    def _witness(self, c, s, bs, moved):
        """Adds the Witness of s, with the instances moved, to those of each evaluation by the events bs."""
        model, values = self.model, self.model.leaves(c, s)
        read = [model.vars[s[0]][v - 1] for v in model.reads[c]]
        witness = Witness(moved, tuple((d, k, model.view(s, d, k)) for d in model.dicts
                                       if d in read and d not in {d for d, _, _ in moved} for k in model.keys[d]))
        for v in {values[b]: None for b in bs}:
            self.witnesses[c].setdefault(v, Sample(WITNESSES, self.random)).add(witness)

    def _list_elsewhere(self):
        """Lists as well the evaluations with an instance in another state than the edge leaves, and those of the edges
        that move no instance."""
        model, first = self.model, next(iter(self.model.init))
        for c, parts in enumerate(model.parts):
            if first[0] != model.edges[c].e_src:
                continue
            if not parts:
                self._witness(c, first, model.tried[c], ())
                for d in model.dicts:
                    if model.vars[first[0]].index(d) + 1 in model.reads[c]:
                        for x, k in product(self.moves[d], model.keys[d]):
                            self._witness(c, model.put(first, d, k, x), model.tried[c], ())
                continue
            for witness in [w for kept in list(self.witnesses[c].values()) for w in kept.items[:TRIES]]:
                for i, part in enumerate(parts):
                    one = {}  # of each local state, the first instance found
                    for x in self.moves[part.dict]:
                        one.setdefault(local_id(x), x)
                    for x in [x for q, x in one.items() if q != part.source]:
                        moved = tuple((d, k, x if j == i else y) for j, (d, k, y) in enumerate(witness.moved))
                        at = first
                        for d, k, y in moved + witness.around:
                            at = model.put(at, d, k, y)
                        self._witness(c, at, self._with_keys(c, tuple(k for _, k, _ in moved)), moved)

    def _decided(self, c, evaluations):
        """The leaves (c, i) the evaluations of the guard of c show to decide it alone."""
        return covered_leaves(self.guard_tree, Record(evaluations=frozenset((c, v) for v in evaluations)))

    def _keys_tried(self, c):
        self._with_keys(c, ())
        return self._keys_of_edge.get(c, ())

    def _items(self):
        yield from (("leaf", c, i) for c, i in self.deciding)
        for c, parts in enumerate(self.model.parts):
            if c in self.never:
                continue
            yield "edge", c
            if c in self.falsable:
                yield "false", c
            for i, part in enumerate(parts):
                if len(parts) > 1:
                    yield "half", c, i
                yield from (("pair", c, i, x) for x in self.known[part.dict]
                            if x != part.target or len(self.known[part.dict][x]) > 1)
                if len(self.model.keys[part.dict]) > 1:
                    yield "beside", c, i
                    if part.source is not None:
                        yield "twin", c, i

    # The places.

    def _close(self, states):
        """The place of the states and all that internal events lead to, and the (edge, event, state) these are taken at."""
        out, todo, taken = set(states), list(states), []
        while todo:
            s = todo.pop()
            for c in self.internal:
                if self.model.can(c, s):
                    for b, posts in self.model.steps(c, s).items():
                        taken.append((c, b, s))
                        for t in posts:
                            if t not in out:
                                out.add(t)
                                todo.append(t)
        return frozenset(out), taken

    def fire(self, g, b):
        """(the place after the visible event b, the (edge, event, state) taken)."""
        if (g, b) not in self.places:
            posts, taken = set(), []
            for s in g:
                for c in self._edges_of(b):
                    if b in self.model.can(c, s):
                        taken.append((c, b, s))
                        posts.update(self.model.steps(c, s)[b])
            place, more = self._close(posts)
            self.places[g, b] = place, taken + more
        return self.places[g, b]

    def _edges_of(self, b):
        if not hasattr(self, "_of"):
            self._of = {}
            for c in self.visible:
                for x in self.model.tried[c]:
                    self._of.setdefault(x, []).append(c)
        return self._of[b]

    def _can(self, g, c):
        """The events the edge c allows at some state of the place g."""
        return {b: None for s in g for b in self.model.can(c, s)}

    def _seen(self, g, edges):
        """What the test driver sees of the edges at g: each set of the events a stable state allows. The internal events
        make a state unstable, and what an unstable state refuses is not seen."""
        for s in g:
            if s not in self.stable:
                self.stable[s] = not any(self.model.can(c, s) for c in self.internal)
        stable = [s for s in g if self.stable[s]]
        return frozenset(frozenset(b for c in edges for b in self.model.can(c, s)) for s in stable), \
            frozenset(b for c in edges for b in self._can(g, c))

    def _ids(self, g, d, k):
        return {local_id(self.model.view(s, d, k)) for s in g}

    # What a sequence covers.

    def _seen_at(self, g, open_, changed):
        """The items the observation at g covers, and the pairs still open. An open pair is (item, the place of the
        implementation mistaken so). changed gives the places in a state of what may differ from the observation before."""
        got, still = set(), []
        for item, wrong in open_:
            one = next(iter(g))
            values = [{s[i] for s in g} for i in range(len(one))]
            differ = {i for t in wrong for i in range(1, len(one)) if t[i] is not one[i] and {t[i]} != values[i]}
            if not any(changed & self.beside.get(i, set()) for i in differ):
                still.append((item, wrong))
                continue
            edges = sorted({c for i in differ for c in self.readers.get(i, ())})
            # Told when some run of the wrong implementation shows what the spec does not allow.
            seen, may = self._seen(wrong, edges)
            spec, allowed = self._seen(g, edges)
            if may - allowed or seen and not any(a <= b for a in spec for b in seen):
                got.add(item)
            else:
                still.append((item, wrong))
        for item in {item: None for i in changed for item in self.about.get(i, ())}:
            if item in self.left and self._shows(g, item):
                got.add(item)
        return got, still

    def _evaluated(self, g, edges):
        """The evaluations of the guards of the edges at g that no sequence made: (edge, evaluation)."""
        return {(c, v) for c in edges for s in g for v in self.model.leaves(c, s).values() if v not in self.evaluations[c]}

    def _newly_decided(self, evaluated):
        """The leaf items that the evaluations cover with those the sequences made."""
        new = {}
        for c, v in evaluated:
            new.setdefault(c, set()).add(v)
        return {("leaf", c, i) for c, vs in new.items() if not self.left.isdisjoint(self.leaves_of[c])
                for c, i in self._decided(c, self.evaluations[c] | vs)}

    def _keep(self, evaluated):
        """Adds the evaluations to those the sequences made."""
        self.left -= self._newly_decided(evaluated)
        for c, v in evaluated:
            self.evaluations[c] |= {v}

    def report(self):
        """The status of each leaf (c, i), as the coverage report of the test generation driver gives it: COVERED when the
        evaluations every run of the sequences makes show the leaf, MAY_BE_COVERED when it takes those some run makes,
        LEFT when it takes others listed, UNKNOWN when none listed show it.

        An evaluation is taken to be made by every run when every state of a place gives it, so that a leaf may be told
        MAY_BE_COVERED that every run shows by states it passes one after the other."""
        every = {c: set() for c in range(len(self.model.edges))}
        for sequence in self.sequences:
            g = self.first
            for b in (None, *sequence):
                g = g if b is None else self.fire(g, b)[0]
                for c, made in every.items():
                    made |= set.intersection(*(set(self.model.leaves(c, s).values()) for s in g))
        covered = {leaf for c, made in every.items() for leaf in self._decided(c, made)}
        return {(c, i): "UNKNOWN" if (c, i) in self.undecided else "LEFT" if ("leaf", c, i) in self.left
                else "COVERED" if (c, i) in covered else "MAY_BE_COVERED"
                for c, guard in enumerate(self.model.guards) for i in range(len(guard.texts))}

    def _assignments(self, s, c, but=None):
        """The keys whose instances are at s in the states the parts of c leave, the instance of the part but in another."""
        parts = self.model.parts[c]
        each = [[k for k in self.model.keys[p.dict] if (local_id(self.model.view(s, p.dict, k)) == p.source) != (i == but)]
                for i, p in enumerate(parts)]
        return product(*each)

    def _shows(self, g, item):
        kind, c = item[:2]
        for s in g:
            allowed = self.model.can(c, s)
            for keys in self._assignments(s, c, item[2] if kind == "half" else None):
                if kind == "half" or any(b not in allowed for b in self._with_keys(c, keys)):
                    return True
        return False

    def _with_keys(self, c, keys):
        if not hasattr(self, "_by_keys"):
            self._by_keys, self._keys_of_edge = {}, {}
            for e in range(len(self.model.parts)):
                for b in self.model.tried[e]:
                    keys = self.model.keys_of(e, b)
                    if len({(p.dict, k) for p, k in zip(self.model.parts[e], keys)}) == len(keys):
                        self._by_keys.setdefault((e, keys), []).append(b)
                        self._keys_of_edge.setdefault(e, {})[keys] = None
        return self._by_keys.get((c, tuple(keys)), [])

    def _take(self, g, b, open_):
        """(the place after b, the items covered but the leaves, the pairs then open, the new evaluations)."""
        model, (after, taken) = self.model, self.fire(g, b)
        got, pairs = set(), []
        for item, wrong in open_:
            wrong = self.fire(wrong, b)[0] if any(b in self._can(wrong, c) for c in self._edges_of(b)) else None
            if wrong and wrong != after:
                pairs.append((item, wrong))
        changed = {model.vars[s[0]].index(v) + 1 for c, _, s in taken for v in model.writes[c]}
        for c, event, s in taken:
            got.add(("edge", c))
            for i, (part, k) in enumerate(zip(model.parts[c], model.keys_of(c, event))):
                others = [local_id(model.view(s, part.dict, j)) for j in model.keys[part.dict] if j != k]
                if any(o is not None for o in others):
                    got.add(("beside", c, i))
                if part.source is not None and part.source in others:
                    got.add(("twin", c, i))
                for x in self.out[part.dict]:
                    if ("pair", c, i, x) in self.left:
                        pairs += self._mistaken(after, c, i, x, k)
        told, pairs = self._seen_at(after, pairs, changed)
        evaluated = self._evaluated(after, {c for v in changed for c in self.evaluating.get(v, ())})
        return after, got | told, pairs, evaluated

    def _mistaken(self, g, c, i, x, k):
        """The open pair in which the instance is in x instead: as some instance seen in x, of other values if x is right."""
        d = self.model.parts[c][i].dict
        now = {self.model.view(s, d, k) for s in g}
        for instance in [None] if x is None else self.known[d].get(x, ()):
            if instance not in now:
                return [(("pair", c, i, x), self._close([self.model.put(s, d, k, instance) for s in g])[0])]
        return []

    # Ways to an item: each returns (the place it leads to, the events), or None when it finds none.

    def _views(self, g, d, k):
        return {self.model.view(s, d, k): None for s in g}

    def _path(self, d, sources, goal, blocked):
        """The shortest way from one of the instances to one of the goal: (local edge, what it makes of the instance) each."""
        paths, queue = {x: () for x in sources}, deque(sorted(sources, key=str))
        while queue:
            x = queue.popleft()
            if x in goal:
                return paths[x]
            for part, made in self.moves[d].get(x, {}).items():
                for y in made:
                    if y not in paths and (x, part, y) not in blocked:
                        paths[y] = paths[x] + ((x, part, y),)
                        queue.append(y)
        return None

    def _in(self, d, ids):
        """The instances of the local states."""
        return {x for q in ids for x in self.known[d].get(q, ())}

    def _bring(self, g, d, k, goal, busy, depth):
        """Makes the instance k of d one of goal, or what the model may be in then be so."""
        blocked = set()
        for _ in range(WAYS):
            path, at, events = self._path(d, self._views(g, d, k), goal, blocked), g, []
            if path is None:
                return None
            for x, part, y in path:
                way = self._do(at, part, k, busy, depth, want=y)
                if way is None:
                    blocked.add((x, part, y))
                    break
                at, events = way[0], events + way[1]
            else:
                return at, events
        return None

    def _choose(self, c, bs):
        """The event taken least often so far, so that the values change from way to way."""
        fewest = min(self.count[c, b] for b in bs)
        b = self.random.choice([b for b in bs if self.count[c, b] == fewest])
        self.count[c, b] += 1
        return b

    def _allowed(self, g, c, fixed, busy):
        """The events c allows at g whose part fixed[0] has the key fixed[1], and that move no other busy instance."""
        out = []
        for b in self._can(g, c):
            keys = self.model.keys_of(c, b)
            if keys[fixed[0]] == fixed[1] and not any(
                    (p.dict, k) in busy for i, (p, k) in enumerate(zip(self.model.parts[c], keys)) if i != fixed[0]):
                out.append(b)
        return out

    def _do(self, g, part, k, busy, depth, only=None, want=NotImplemented):
        """Takes the local edge by the instance k, in the edge only and so that the instance becomes want, if given."""
        if self.uses[part][0][0] in self.internal:
            there = part.target in self._ids(g, part.dict, k) if want is NotImplemented else want in self._views(g, part.dict, k)
            return (g, []) if there else None  # it may have happened already
        uses = [(c, i) for c, i in self.uses[part] if only in (None, c)]
        for c, i in uses:
            bs = self._wanted(g, self._allowed(g, c, (i, k), busy), part, k, want)
            if bs:
                b = self._choose(c, bs)
                return self.fire(g, b)[0], [b]
        for c, i in uses if depth else ():
            if c in self.never:
                continue
            for way in self._gather(g, c, (i, k), busy | {(part.dict, k)}, depth - 1):
                bs = self._wanted(way[0], self._allowed(way[0], c, (i, k), busy), part, k, want)
                if bs:
                    b = self._choose(c, bs)
                    return self.fire(way[0], b)[0], way[1] + [b]
        return None

    def _wanted(self, g, bs, part, k, want):
        return bs if want is NotImplemented else [b for b in bs if want in self._views(self.fire(g, b)[0], part.dict, k)]

    def _gather(self, g, c, fixed, busy, depth, but=None):
        """Ways to bring instances into the states the parts of c leave (the part but out of it), each with other keys, and
        then ways to change what else the guard of c reads."""
        model, parts, found = self.model, self.model.parts[c], []
        far = lambda i, k: self._path(parts[i].dict, self._views(g, parts[i].dict, k), self._goal(c, i, but), ())
        each = [[k for k in ([fixed[1]] if i == fixed[0] else model.keys[p.dict]) if i == fixed[0] or (p.dict, k) not in busy]
                for i, p in enumerate(parts)]
        near = []
        for keys in product(*each):
            if but is not None or self._with_keys(c, keys):
                lengths = [far(i, k) for i, k in enumerate(keys)]
                if None not in lengths and len({(p.dict, k) for p, k in zip(parts, keys)}) == len(parts):
                    near.append((sum(map(len, lengths)), self.random.random(), keys))
        for _, _, keys in sorted(near, key=lambda x: x[:2])[:TRIES]:
            at, events, held = g, [], busy
            for i, k in sorted(enumerate(keys), key=lambda ik: ik[0] != fixed[0]):
                d, goal = parts[i].dict, self._goal(c, i, but)
                way = (at, []) if self._views(at, d, k).keys() & goal else None if i == fixed[0] and (d, k) in busy else self._bring(
                    at, d, k, goal, held, depth)
                if way is None:
                    break
                at, events, held = way[0], events + way[1], held | {(d, k)}
            else:
                found.append((at, held))
                yield at, events
                yield from self._change(at, events, c, held, depth)

    def _change(self, g, events, c, busy, depth):
        """Ways to other instances of the dictionaries that the guard of c reads and c does not move."""
        moved = {p.dict for p in self.model.parts[c]}
        for v in self.model.reads[c]:
            d = self.model.vars[self.model.edges[c].e_src][v - 1]
            if d in self.model.dicts and d not in moved:
                goals = [(k, q) for k in self.model.keys[d] for q in self.known[d] if (d, k) not in busy]
                for k, q in self.random.sample(goals, min(TRIES, len(goals))):
                    way = self._bring(g, d, k, self._in(d, [q]), busy, depth)
                    if way is not None:
                        yield way[0], events + way[1]

    def _goal(self, c, i, but):
        part = self.model.parts[c][i]
        return self.ready[c, i].keys() if i != but else self._in(part.dict, self.known[part.dict].keys() - {part.source})

    def _way(self, g, item):
        """The events from g that may cover the item."""
        kind, c = item[:2]
        parts = self.model.parts[c]
        if kind == "leaf":
            return self._decide(g, c, item[2])
        if not parts:
            bs = [b for b in self._can(g, c)]
            return [self._choose(c, bs)] if bs else None
        i = item[2] if len(item) > 2 else 0
        part, keys = parts[i], self.model.keys[parts[i].dict]
        k, events = self.random.choice(keys), []
        if kind in ("false", "half"):
            for at, events in self._gather(g, c, (0, self.random.choice(self.model.keys[parts[0].dict])), frozenset(), DEPTH,
                                           item[2] if kind == "half" else None):
                if self._shows(at, item):
                    return events
            return None
        if kind in ("beside", "twin"):
            goal = self._in(part.dict, {part.source} if kind == "twin" else self.known[part.dict].keys() - {None})
            way = self._bring(g, part.dict, self.random.choice([j for j in keys if j != k]), goal, frozenset(), DEPTH)
            if way is None:
                return None
            g, events = way
        way = self._bring(g, part.dict, k, self.ready[c, i].keys(), frozenset(), DEPTH)
        done = way and self._do(way[0], part, k, frozenset(), DEPTH, c)
        if done is None:
            return None
        g, events = done[0], events + way[1] + done[1]
        return events + self._tell(g, item, k) if kind == "pair" else events

    def _decide(self, g, c, i):
        """The events that lead to the evaluations of the guard of c not made yet of a pair that shows the leaf i."""
        pairs = self.random.sample(self.deciding[c, i], len(self.deciding[c, i]))
        pairs.sort(key=lambda pair: sum(v not in self.evaluations[c] for v in pair))
        for pair in pairs[:TRIES]:
            at, events, made = g, [], self.evaluations[c]
            for v in pair:
                if v not in made:
                    way = self._to_evaluation(at, c, v)
                    if way is None:
                        break
                    at, events = way[0], events + way[1]
                    made = made | {v for _, v in self._evaluated(at, [c])}
            else:
                return events
        return None

    def _to_evaluation(self, g, c, v):
        """A way to a place where the guard of c has the evaluation v."""
        kept = self.witnesses[c][v].items
        for witness, order in product(self.random.sample(kept, min(TRIES, len(kept))), (1, -1)):
            # An instance on its way may need one that is there already to move: then the other goes first.
            at, events, held = g, [], frozenset()
            for d, k, x in (witness.moved + witness.around)[::order]:
                way = self._bring(at, d, k, {x}, held, DEPTH)
                if way is None:
                    break
                at, events, held = way[0], events + way[1], held | {(d, k)}
            else:
                if (c, v) in self._evaluated(at, [c]):
                    return at, events
        return None

    def _tell(self, g, item, k):
        """The events after which the instance is seen not to be the mistaken one, as far as a way is found."""
        _, c, i, x = item
        d = self.model.parts[c][i].dict
        open_, events, everything = self._mistaken(g, c, i, x, k), [], set(range(1, len(self.model.init[0])))
        for _ in range(2 * DEPTH):
            if not open_ or self._seen_at(g, open_, everything)[0] & {item}:
                return events
            # A local edge one of the two takes and the other does not tells them apart; else one they both take.
            right, wrong = ({part for q in self._ids(at, d, k) for part in self.out[d].get(q, ()) if self.uses[part][0][0] not in self.never} for at in (g, open_[0][1]))
            channel = lambda part: self.model.edges[self.uses[part][0][0]].e_pattern
            others = {ir.original_name(channel(p)) for p in wrong}
            steps = sorted((p for p in right if self.uses[p][0][0] not in self.internal), key=self.order.get)
            alone = [p for p in steps if ir.original_name(channel(p)) not in others]
            if alone:
                # What it needs beside this instance is brought, and it need not be taken.
                for use, j in self.uses[alone[0]]:
                    for at, more in self._gather(g, use, (j, k), frozenset([(d, k)]), DEPTH - 1):
                        if self._allowed(at, use, (j, k), frozenset()):
                            return events + more
            if not steps:
                return events
            way = self._do(g, self.random.choice(steps), k, frozenset(), DEPTH - 1)
            if way is None:
                return events
            for b in way[1]:
                g, _, open_, _ = self._take(g, b, open_)
                open_ = [o for o in open_ if o[0] == item][:1]
            events = events + way[1]
        return events

    def extend(self):
        """Adds the best of the ways to a few of the items left. Whether it did."""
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
                for g, open_, new in ((self.at, self.open, False), (self.first, [], True)):
                    if new and not self.sequences[-1]:
                        continue
                    events = self._way(g, item)
                    if not events:
                        continue
                    at, pairs, got, evaluated = g, open_, set(), set()
                    for b in events:
                        at, covered, pairs, more = self._take(at, b, pairs)
                        got |= covered
                        evaluated |= more
                    got |= self._newly_decided(evaluated)
                    got &= self.left
                    found = found or item in got
                    value = len(got) / (len(events) + new), -len(events)
                    if got and (best is None or value > best[0]):
                        best = value, events, new, at, pairs, got, evaluated
                self.tries[item] += not found
                if self.tries[item] < TRIES:  # the values and the keys differ from try to try
                    self.queue.append(item)
            if best:
                _, events, new, self.at, self.open, got, evaluated = best
                if new:
                    self.sequences.append([])
                self.sequences[-1] += events
                self.events += len(events)
                self.left -= got
                self._keep(evaluated)
                return True
        return False
