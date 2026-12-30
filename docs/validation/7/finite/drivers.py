"""7. Prototypes of the drivers of DRIVER_ja.md that link DEFS definitions (finite mode), each written from its
section's text. A driver takes a typed model (typed.py) and the DEFS it links, and returns what it writes.
"""
import copy
import json
import random
from dataclasses import replace

import load  # noqa: F401  (the import path)
import symmetry
import testgen
from builtin_json import canonical
from failures import stable
from guard import denotes_guard_tree
from model import TICK, internal, out_edges, trying
from step import step, terminates
from traces import tau_closure
from typed import any_event_json, any_event_of, event_json, event_of, serializer, state_json, state_of, type_names, unbound

# The exit statuses (COMMAND_LINE_ja.md). NOT_OFFERED and STUCK are those of the implementation driver,
# and UNDECIDED that of a check stopped at a bound.
YES, FAILED, UNBOUND, NO, NOT_OFFERED, STUCK, UNDECIDED = 0, 4, 5, 6, 7, 8, 9


def takes(m, s, b):
    """The transitions (edge, post-state) of s by the given event b, which is not ✓. The event judge says whether an edge
    has b, so that b may be an event the event enumerator does not try."""
    return [(e, s2) for e in out_edges(m, s) if m.is_event(e, s, b) and m.guard(e, s, b) for s2 in m.trans(e, s, b)]


def offers(m, s, b):
    """Whether s has a transition by the given event b, ✓ included."""
    return terminates(m, s) if b == TICK else bool(takes(m, s, b))


def refuses(m, s, bs):
    """Whether the state s is stable and has no transition by any of the events bs."""
    return stable(m, s) and not any(offers(m, s, b) for b in bs)


def after(m, trace):
    """The states the model may be in after the visible events of trace (✓ left out)."""
    ss = tau_closure(m, m.init())
    for b in trace:
        ss = tau_closure(m, {s2 for s in ss for _, s2 in takes(m, s, b)})
    return ss


# 辺のヒントの検査

class HintError(Exception):
    """A transition taken changes a state variable that the hints of its edge do not have among the writes."""


def changed(m, s, s2):
    """The state variables whose values differ between the states s and s2, one having a value where the other has none
    included."""
    a, b = m.var_of(s), m.var_of(s2)
    return sorted(x for x in a.keys() | b.keys() if x not in a or x not in b or a[x] != b[x])


def hint_checked(t):
    """The typed model t, whose transitions raise HintError when they break the writes of the hints."""
    m = copy.copy(t.model)
    if m.hints is not None:
        def trans(e, s, b):
            out = t.model.trans(e, s, b)
            for s2 in out:
                wrong = [x for x in changed(m, s, s2) if x not in m.hints(e)[1]]
                if wrong:
                    raise HintError(m.name(e), wrong)
            return out
        m.trans = trans
    return replace(t, model=m)


# 等しい値を区別する式の検査

class EqualityError(Exception):
    """An edge tells two equal states apart."""


def reordered(m, s):
    """The state equal to s whose state variables that are dictionaries have their entries added in the reverse order."""
    for x in m.vars(s):
        d = m.var_of(s)[x]
        entries = m.dict_of(d)
        if entries is None:
            continue
        keys = m.keys(d)
        for k in keys:
            s = m.put_entry(x, k, None, s)
        for k in reversed(keys):
            s = m.put_entry(x, k, entries[k], s)
    return s


def answers(m, e, s):
    """What the edge e gives at the state s: for each event, the guard, its leaves and the set of the post-states."""
    def of(b):
        holds = m.guard(e, s, b)
        return holds, m.leaves(e, s, b), frozenset(m.trans(e, s, b)) if holds and b != TICK else None
    return {b: of(b) for b in m.events(e, s)}


def check_reordered(m, s):
    """Raises EqualityError when an edge out of s tells s from reordered(m, s)."""
    s2 = reordered(m, s)
    for e in out_edges(m, s):
        if answers(m, e, s) != answers(m, e, s2):
            raise EqualityError(m.name(e), s, s2)


# 有界モデル検査ドライバー

def bmc(t, defs, *args, **options):
    """(exit status, the lines of the standard output) of bmc_run."""
    return bmc_run(t, defs, *args, **options)[:2]


def bmc_run(t, defs, *args, **options):
    """search, or the exit status 4 when a transition it takes breaks the hints or an edge tells equal states apart."""
    try:
        return search(t, defs, *args, **options)
    except (HintError, EqualityError) as e:
        return FAILED, [], [repr(e.args)]


def symmetry_reduction(defs, perms):
    """The options of search that make the symmetry reduction by the permuter perms: it records one search state of those a
    symmetry maps onto each other, the auxiliary state mapped by csdf_monitor_permute."""
    permute = defs("csdf_monitor_permute")

    def visited(s, g):
        return symmetry.canonical((s, g), [lambda x, f=f, e=e: (f(x[0]), permute(f, e, x[1])) for f, e in perms(s)])
    return {"visited": visited, "reductions": ("SYMMETRY",)}


def with_hints(t, defs):
    """The typed model t for the search of a driver built with the reductions that use the hints: the search checks the
    hints as it goes (HintError), and the driver needs the state variables the monitor reads. No reduction is made here."""
    defs("csdf_monitor_reads")
    return hint_checked(t)


def search(t, defs, check_unbound=False, check_equality=False, max_states=None, visited=lambda s, g: (s, g), reductions=(),
           order=lambda ts: ts):
    """(exit status, lines of the standard output, lines of the standard error). Breadth first from the initial states, the
    monitor of MODEL_DEFS (csdf_monitor_init, csdf_monitor) reading each run with its auxiliary state; a search state is a state
    with the auxiliary state the monitor reached it with, and is visited once. A counterexample is written as a trace
    (DRIVER_JSON_ja.md's Trace), an unbound post-state as {"version": 1, "edges": the edge names from an initial state
    to it, "unbound": its unbound state variables}. The last line of the standard error is the statistics.
    check_unbound and check_equality are the checks the driver is built with, no arguments of its executable.
    visited is what the search records of a search state, by which the reductions named merge states, and order is the
    order in which it takes the transitions of a state."""
    m = t.model
    monitor_init, monitor = defs("csdf_monitor_init"), defs("csdf_monitor")
    types = set(t.channel_types.values()) | {ty for vs in t.var_types.values() for ty in vs.values()}
    for name in sorted(set().union(*map(type_names, types))):
        defs("is_symmetric_" + name)
    level, seen, transitions, depth = [], set(), 0, 0

    def end(status, out, *reason):
        return status, out, list(reason) + [json.dumps({"version": 1, "states": len(seen), "transitions": transitions,
                                                        "depth": depth, "reductions": list(reductions)})]

    def counterexample(events):
        return end(NO, [json.dumps({"version": 1, "events": [event_json(t, defs, b) for b in events]})], "a counterexample")

    def left_out(s, g):
        """Whether the search state is new and the bound leaves it out."""
        return visited(s, g) not in seen and len(seen) == max_states

    for s in m.init():
        holds, g = monitor_init(s)
        if not holds:
            return counterexample(())
        if left_out(s, g):
            return end(UNDECIDED, [], "the bound on the states is met")
        if visited(s, g) not in seen:
            seen.add(visited(s, g))
            level.append((s, g, (), ()))
    distance = 0
    while level:
        distance, nxt = distance + 1, []
        for s, g, events, names in level:
            taken = set()
            if check_equality:
                check_reordered(m, s)
            for e, b, s2 in order(step(m, s)):
                path = names + (m.name(e),)
                transitions += (b, s2) not in taken
                taken.add((b, s2))
                if check_unbound and unbound(t, s2):
                    return end(UNBOUND, [json.dumps({"version": 1, "edges": list(path), "unbound": unbound(t, s2)})], "an unbound post-state")
                holds, g2 = monitor(g, b, s2)
                events2 = events if internal(b) else events + (b,)
                if not holds:
                    return counterexample(events2)
                if left_out(s2, g2):
                    return end(UNDECIDED, [], "the bound on the states is met")
                if visited(s2, g2) not in seen:
                    seen.add(visited(s2, g2))
                    depth = distance
                    nxt.append((s2, g2, events2, path))
        level = nxt
    return end(YES, [])


# ガード網羅判定ドライバー

OBSERVED = {"method": "OBSERVE"}  # DRIVER_JSON_ja.md's Step


def perform(event):
    """The Step that fires the event, a VisibleEvent."""
    return {"method": "PERFORM", "event": event}


def guard_coverage(t, defs, sequence, mode="all", tau_bound=4, after_last=True):
    """For a StepSequence, each edge's guard tree with the leaves' values the edge sequences matching it evaluate, which
    are none for an edge whose guard they do not evaluate: at each
    state a sequence passes, the guards of the edges out of it for the internal events and for the trace's next event,
    and at the state of an observation those for every event. The events of the sequence are tried besides those of the
    event enumerator. A sequence may go on with internal events after the trace's last event; after_last=False, which
    the spec rules out, ends it there. "all" keeps the values every sequence evaluates, "some" those some sequence
    does."""
    events = [testgen.OBSERVE if j == OBSERVED else event_of(t, defs, j["event"]) for j in sequence["steps"]]
    m = trying(t.model, [b for b in events if b != testgen.OBSERVE])
    runs = []

    def evaluations(s, i, observed=False):
        out, ahead = set(), next((b for b in events[i:] if b != testgen.OBSERVE), None)
        for e in out_edges(m, s):
            for b in m.events(e, s):
                if observed or internal(b) or b == ahead:
                    out.add((e, tuple(m.leaves(e, s, b))))
        return out

    def go(s, i, taus, acc):
        acc = acc | evaluations(s, i)
        if i == len(events):
            runs.append(acc)
        elif events[i] == testgen.OBSERVE:
            go(s, i + 1, taus, acc | evaluations(s, i, observed=True))
        for e, b, s2 in step(m, s):
            if internal(b) and taus < tau_bound and (after_last or i < len(events)):
                go(s2, i, taus + 1, acc)
            elif i < len(events) and b == events[i]:
                go(s2, i + 1, 0, acc)
        if i == len(events) - 1 and events[i] == TICK and terminates(m, s):
            runs.append(acc)

    for s in m.init():
        go(s, 0, 0, frozenset())
    if not runs:
        return {"no_match": True}
    got = frozenset.intersection(*runs) if mode == "all" else frozenset.union(*runs)
    return {e: (m.guard_tree(e), sorted((ls for e2, ls in got if e2 == e), key=repr)) for _, e, _ in m.edges}


SEQUENCE_KEYS = {"version", "steps"}


def guard_coverage_lines(t, defs, lines, match="all"):
    """(exit status, lines written) of the executable reading a StepSequence per line: a Judgement per line, the status YES
    when every judgement has edges, NO when one has null and none an error, FAILED when one has an error."""
    out, status = [], YES
    for line in lines:
        tr = json.loads(line)
        if tr.get("version") != 1 or set(tr) != SEQUENCE_KEYS:
            out.append(json.dumps({"version": 1, "error": "an unknown version or field"}))
            status = FAILED
            continue
        got = guard_coverage(t, defs, tr, match)
        if got == {"no_match": True}:
            out.append(json.dumps({"version": 1, "edges": None}))
            status = status or NO
            continue
        edges = [{"edge": t.model.name(e), "leaf_texts": t.model.leaf_texts(e),
                  "evaluations": [{"leaves": list(v), "guard": denotes_guard_tree(tree, list(v))} for v in vs]}
                 for e, (tree, vs) in got.items()]
        edges.sort(key=lambda ej: ej["edge"])
        out.append(json.dumps({"version": 1, "edges": edges}))
    return status, out


# 差分テストドライバー

DIFFTEST_FIELDS = {"INIT": set(), "EDGES": set(), "EVENTS": {"edge", "state"},
                   **{op: {"edge", "state", "event"} for op in ("IS_EVENT", "GUARD", "LEAVES", "TRANS")}}


def difftest_lines(t, defs, lines):
    """The reply line of each request line, written before the next is read."""
    for line in lines:
        req = json.loads(line)
        op = req.get("method")
        if req.get("version") != 1 or op not in DIFFTEST_FIELDS or set(req) - {"version", "method"} != DIFFTEST_FIELDS[op]:
            yield json.dumps({"version": 1, "error": "an unknown version, operation or field"})
        elif "edge" in req and req["edge"] not in [t.model.name(e) for _, e, _ in t.model.edges]:
            yield json.dumps({"version": 1, "error": "no such edge"})
        else:
            yield json.dumps(difftest(t, defs, req))


def difftest(t, defs, req):
    """The reply to the request req of the finite mode (DIFFTEST_JSON_ja.md), but to the request of the model."""
    m, op = t.model, req["method"]
    if op == "INIT":
        return {"version": 1, "states": [state_json(t, defs, s) for s in m.init()]}
    if op == "EDGES":
        return {"version": 1, "edges": [{"src": src, "edge": m.name(e), "dst": dst} for src, e, dst in m.edges]}
    e, s = next(e for _, e, _ in m.edges if m.name(e) == req["edge"]), state_of(t, defs, req["state"])
    if op == "EVENTS":
        return {"version": 1, "events": [any_event_json(t, defs, b) for b in m.events(e, s)]}
    b = any_event_of(t, defs, req["event"])
    if op in ("IS_EVENT", "GUARD"):
        return {"version": 1, "holds": getattr(m, op.lower())(e, s, b)}
    if op == "LEAVES":
        return {"version": 1, "leaves": m.leaves(e, s, b)}
    return {"version": 1, "states": [state_json(t, defs, q) for q in m.trans(e, s, b)]}


# トレースバリデーションドライバー

def trace_validation(t, defs, query):
    m = t.model
    trace = [event_of(t, defs, j) for j in query["events"]]
    ended = trace[-1:] == [TICK]
    ss = after(m, trace[:-1] if ended else trace)
    if "refusals" not in query:
        member = bool(ss) and (not ended or any(terminates(m, s) for s in ss))
    else:
        refused = {event_of(t, defs, j) for j in query["refusals"]}
        member = any(refuses(m, s, refused) for s in ss)
    return {"version": 1, "member": member}


QUERY_KEYS = ({"version", "events"}, {"version", "events", "refusals"})  # of a Trace, of a Failure


def trace_validation_lines(t, defs, lines):
    """(exit status, lines written) of the executable reading the query lines: an answer per line, the status YES when
    every answer is a member, NO when one is not and none has an error, FAILED when one has an error."""
    out, status = [], YES
    for line in lines:
        q = json.loads(line)
        if q.get("version") != 1 or set(q) not in QUERY_KEYS:
            out.append(json.dumps({"version": 1, "error": "an unknown version or field"}))
            status = FAILED
            continue
        a = trace_validation(t, defs, q)
        out.append(json.dumps(a))
        status = status or (YES if a["member"] else NO)
    return status, out


# トレース標本ドライバー

def tracesamp(t, defs, depth):
    """The traces of at most depth events, ✓ ending some, shortest first, as lists of VisibleEvent."""
    m, out = t.model, []
    level = {(): tau_closure(m, m.init())}
    for n in range(depth + 1):
        nxt = {}
        for trace in sorted(level, key=lambda tr: canonical([event_json(t, defs, b) for b in tr])):
            out.append([event_json(t, defs, b) for b in trace])
            if n < depth and any(terminates(m, s) for s in level[trace]):
                out.append([event_json(t, defs, b) for b in trace + (TICK,)])
            for s in level[trace]:
                for _, b, s2 in step(m, s):
                    if n < depth and not internal(b):
                        nxt.setdefault(trace + (b,), set()).add(s2)
        level = {tr: tau_closure(m, ss) for tr, ss in nxt.items()}
    return out


# 拒否集合ドライバー

def refusals(t, defs, traces, alphabet):
    """For each trace (a list of VisibleEvent), a pair (trace, refusal) per subset-maximal distinct refusal R_q of the
    stable states q after it, R_q the elements of alphabet q has no transition for."""
    m, out = t.model, []
    for trace in traces:
        ss = after(m, [event_of(t, defs, j) for j in trace])
        rs = {frozenset(b for b in alphabet if not offers(m, q, b)) for q in ss if stable(m, q)}
        for r in sorted((r for r in rs if not any(r < r2 for r2 in rs)), key=lambda r: [alphabet.index(b) for b in r]):
            out.append((trace, [event_json(t, defs, b) for b in alphabet if b in r]))
    return out


# 実装ドライバー

def event_name(b):
    """The name of the visible event b, as csdfirevents writes it: the event's own, or its channel's."""
    return b[0]


def impl(t, defs, lines, outputs=(), seed=0, internal_first=False, name_of=event_name):
    """(exit status, lines written) for the input lines. Each step picks, by the pseudo-random generator of seed, one of
    the transitions the state can make: internal ones, those of the events whose name is in outputs and that of the
    event of the next line. internal_first, for the counterexample, picks the internal transitions alone while there
    are any; name_of, for another, names an event otherwise."""
    m, out, lines = t.model, [], list(lines)
    rng = random.Random(seed)
    s = rng.choice(m.init())
    while True:
        offered = event_of(t, defs, json.loads(lines[0])) if lines else None
        cands = [(b, s2) for _, b, s2 in step(m, s)
                 if b != offered and (internal(b) or name_of(b) in outputs)]
        if offered is not None:
            cands += [(offered, s2) for _, s2 in takes(m, s, offered)]
        if internal_first and any(internal(b) for b, _ in cands):
            cands = [c for c in cands if internal(c[0])]
        if cands:
            b, s = rng.choice(cands)
            if not internal(b):
                out.append(json.dumps(event_json(t, defs, b)))
            if offered is not None and b == offered:
                lines.pop(0)
            continue
        if lines:
            return NOT_OFFERED, out
        if terminates(m, s):
            out.append(json.dumps({"type": "TICK"}))
            return YES, out
        return STUCK, out


# テスト生成ドライバー

def testgen_driver(t, defs, max_events, max_places, max_items, lines=()):
    """(exit status, the lines of the standard output, those of the standard error), lines being those of the file of
    -steps-jsonl."""
    objective, its, item_json = defs("csdf_objective"), testgen.Items(defs("csdf_items"), defs("csdf_covers")), defs("csdf_item_json")
    given, errors = [], []
    for n, line in enumerate(lines, 1):
        try:
            j = json.loads(line)
            if j["version"] != 1 or set(j) != SEQUENCE_KEYS:
                raise ValueError
            given.append([testgen.OBSERVE if st == OBSERVED else testgen.Fire(event_of(t, defs, st["event"])) for st in j["steps"]])
        except (KeyError, TypeError, ValueError):
            given.append([])
            errors.append((n, "not a StepSequence"))
    m = trying(hint_checked(t).model, [st.event for steps in given for st in steps if st != testgen.OBSERVE])
    try:
        new, (report, more) = testgen.generate(m, objective, max_events, max_places, max_items, given, its)
    except HintError as e:
        return FAILED, [], ["the hints of %s leave out the writes %s" % (e.args[0], " ".join(e.args[1]))]
    except testgen.NotReplayable as e:
        errors += [(n, f"step {k} is not a step the model may take") for n, k in e.args[0]]
    if errors:
        return FAILED, [], [f"line {n}: {why}" for n, why in sorted(errors)]
    written = [json.dumps({"version": 1, "steps": [OBSERVED if st == testgen.OBSERVE else perform(event_json(t, defs, st.event))
                                                   for st in steps]}) for steps in new]
    return YES, list(lines) + written, [json.dumps({"version": 1, "truncated": more, "items": [
        {"item": item_json(t.model.name, t.model.leaf_texts, lambda b: event_json(t, defs, b), item), "status": status} for item, status in report]})]


# テストドライバー

class Unbound(Exception):
    def __init__(self, edge, names):
        self.edge, self.names = edge, names


def test_driver(t, defs, adapter, lines, alphabet, check_unbound=True):
    """Drives the adapter by the StepSequences of the lines, each from the reset, instead of a seed. Returns (exit status,
    records): a record is ("safety", π^<e>), ("liveness", π, R) or, on an unbound post-state, the JSON line
    {"version": 1, "events": π, "edges": [the edge name], "unbound": the state variables} with exit status UNBOUND."""
    m, records, pi = t.model, [], []

    def checked(transitions):
        out = set()
        for e, s2 in transitions:
            if check_unbound and unbound(t, s2):
                raise Unbound(m.name(e), unbound(t, s2))
            out.add(s2)
        return out

    def closure(ss):
        ss = set(ss)
        while True:
            more = checked((e, s2) for s in ss for e, b, s2 in step(m, s) if internal(b)) - ss
            if not more:
                return ss
            ss |= more

    def trace_json(evs):
        return [event_json(t, defs, b) for b in evs]

    try:
        for line in lines:
            adapter.reset()
            pi, spec = [], closure(m.init())
            steps = json.loads(line)["steps"]
            # It asks at the start and after each step; an observation right after a fire, or the first, is that asking.
            for step_json in [st for i, st in enumerate(steps) if st != OBSERVED or i and steps[i - 1] == OBSERVED] + [None]:
                answer = adapter.query()
                refused = {event_of(t, defs, j) for j in answer["refusals"]}
                for b in alphabet:
                    if b not in refused and not any(offers(m, s, b) for s in spec):
                        records.append(("safety", trace_json(pi + [b])))
                if answer["stable"] and not any(refuses(m, s, refused) for s in spec):
                    records.append(("liveness", trace_json(pi), sorted(answer["refusals"], key=json.dumps)))
                if step_json in (OBSERVED, None):
                    continue
                b = event_of(t, defs, step_json["event"])
                if any(offers(m, s, b) for s in spec) and adapter.fire(step_json["event"]):
                    if b == TICK:
                        break
                    spec = closure(checked(tr for s in spec for tr in takes(m, s, b)))
                    pi.append(b)
    except Unbound as u:
        return UNBOUND, records + [json.dumps({"version": 1, "events": trace_json(pi), "edges": [u.edge], "unbound": u.names})]
    return NO if records else YES, records


class ModelAdapter:
    """A test adapter over an implementation given as a typed model: it takes its internal transitions before it
    answers, so it is always stable when asked."""

    def __init__(self, t, defs, alphabet):
        self.t, self.defs, self.alphabet, self.s = t, defs, alphabet, None

    def _json(self, b):
        return event_json(self.t, self.defs, b)

    def reset(self):
        self.s = self.t.model.init()[0]

    def _settle(self):
        while True:
            taus = [s2 for _, b, s2 in step(self.t.model, self.s) if internal(b)]
            if not taus:
                return
            self.s = taus[0]

    def query(self):
        self._settle()
        return {"stable": True, "refusals": [self._json(b) for b in self.alphabet if not offers(self.t.model, self.s, b)]}

    def fire(self, j):
        self._settle()
        b = event_of(self.t, self.defs, j)
        if b == TICK:
            return terminates(self.t.model, self.s)
        posts = [s2 for _, s2 in takes(self.t.model, self.s, b)]
        if posts:
            self.s = posts[0]
        return bool(posts)
