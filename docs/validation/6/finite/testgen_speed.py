#!/usr/bin/env python3
"""How long the prototype of the test generation driver takes on a diagram, for a diagram that may not leave where it is.

    python3 docs/validation/6/finite/testgen_speed.py [-values N] [-keys N] [-max-events N,N...] [-max-places N] DIAGRAM.puml

It reads the diagram given and the files its !include lines name, writes no file and opens no connection. It prints numbers under labels fixed by this
file: no name, no text of a guard or a post, no comment and no path; on an error, the kind of the error and the lines of
the scripts it came through.

It evaluates no guard and no post: every guard holds, and the state variables have no values, so that it needs no glue
and no definitions. -values N stands in for them by one variable of N values, which a fourth of the edges change: with it
the driver meets up to N times as many places. The time a guard and a post take to evaluate is not measured.

A diagram with <<promote>> blocks is planned for by its local diagrams (testgen_promotion), each dictionary with the
instances of N keys (-keys). Of its texts nothing is evaluated either: the edges of one event from one state are taken
for events of their own, and a constrain asks the instance of the next
dictionary to be in one of the first half of its states. -values and -max-places are for a diagram without one.
"""
import argparse
import os
import re
import sys
import time
import traceback

import testgen
import testgen_promotion
from model import And, Leaf, Model, TAU, TICK

IGNORED = re.compile(r"^[ \t]*'[ \t]*CSDF-IGNORE-BEGIN[ \t]*$[\s\S]*?^[ \t]*'[ \t]*CSDF-IGNORE-END[ \t]*$", re.M)
KEPT_OR_COMMENT = re.compile(r"^[ \t]*state[ \t][^\n]*|^[ \t]*'[^\n]*|(/'[\s\S]*?'/)", re.M)
EDGE = re.compile(r"^(\[\*\]|\w+)\s+-->\s+(\[\*\]|\w+)\s*(?::(.*))?$")
READ_OVER = re.compile(r"^(@startuml.*|@enduml|'.*|state\s.*\sas\s+\w+|\w+\s*:.*|)$")


def read(text):
    """(start states, edges, how many lines are not read) of a diagram: an edge is (source, destination or None, channel).
    A diagram of several representations has one event for them all."""
    text = KEPT_OR_COMMENT.sub(lambda m: " " if m.group(1) else m.group(), IGNORED.sub("", text))
    starts, edges, unread, note = [], [], 0, False
    for line in map(str.strip, text.splitlines()):
        edge = EDGE.match(line)
        if note:
            note = not re.match(r"^end\s+note$", line)
        elif re.match(r"^note\b", line):
            note = True
        elif edge:
            source, target, label = edge.groups()
            if source == "[*]":
                starts.append(target)
            else:
                channel = re.split(r"[;?!\\]", label or "")[0].strip()
                edges.append((source, None, "") if target == "[*]" else (source, target, channel))
        elif not READ_OVER.match(line):
            unread += 1
    return starts, edges, unread


def model_of(starts, edges, values):
    """The model of the graph: a state is (the number of the diagram's state, the value of the variable that stands in)."""
    number = {s: i for i, s in enumerate(dict.fromkeys(starts + [s for e in edges for s in e[:2] if s is not None]))}
    channels = {c: i for i, c in enumerate(dict.fromkeys(c for _, _, c in edges))}
    drawn = [(number[s], None if q is None else number[q], TICK if q is None else TAU if c == "tau" else (channels[c],))
             for s, q, c in edges]
    return Model(init=lambda: [(number[s], 0) for s in dict.fromkeys(starts)], state_id=lambda s: s[0],
                 edges=[(s, e, q) for e, (s, q, _) in enumerate(drawn)], name=str, pattern=lambda e: drawn[e][2], inputs={},
                 guard=lambda e, s, b: True, leaves=lambda e, s, b: [True], guard_tree=lambda e: And((Leaf(0),)),
                 trans=lambda e, s, b: [] if drawn[e][1] is None else [(drawn[e][1], (s[1] + (e % 4 == 0)) % values)])


INCLUDE = re.compile(r"^!include\s+([^<\s].*)$")
PROMOTE = re.compile(r'^state\s+"\s*(\w+)[^"]*"\s+as\s+\w+\s+<<promote>>\s*(\{)?$')
SYNC = re.compile(r"^sync\s+([^:]+?)\s*:\s*(.+)$")
CONSTRAIN = re.compile(r"^constrain\s+([^;?!]+)")
NOTE_OF = re.compile(r"^note\s+\w+\s+of\s+(\w+)$")
BLOCK_ID = re.compile(r"\sas\s+(\w+)\s+<<promote>>")


def lines_of(path):
    """The lines of a diagram, those of the files it includes in place of the !include lines."""
    with open(path, encoding="utf-8") as f:
        text = f.read()
    for line in map(str.strip, KEPT_OR_COMMENT.sub(lambda m: " " if m.group(1) else m.group(), IGNORED.sub("", text)).splitlines()):
        included = INCLUDE.match(line)
        if included:
            yield from lines_of(os.path.join(os.path.dirname(path), included.group(1).strip().strip('"')))
        else:
            yield line


def read_promoted(lines):
    """(the local diagrams, the syncs, the constrains) of a diagram with <<promote>> blocks: of each dictionary the lines
    of its local diagram, and (channel, dictionaries) and (dictionary, channel) of each sync and constrain."""
    bodies, syncs, constrains, dict_of, blocks, note_of = {}, [], [], {}, [], None
    for line in lines:
        promote = PROMOTE.match(line)
        if promote:
            bodies.setdefault(promote.group(1), [])
            dict_of[BLOCK_ID.search(line).group(1)] = promote.group(1)
            if promote.group(2):
                blocks.append(promote.group(1))
        elif re.match(r"^state\s.*\{$", line):
            blocks.append(blocks[-1] if blocks else None)
        elif line == "}":
            blocks.pop()
        elif SYNC.match(line):
            channel, dicts = SYNC.match(line).groups()
            syncs.append((channel, re.findall(r"(\w+)\s*(?:\([^)]*\))?\s*(?:,|$)", dicts)))
        elif CONSTRAIN.match(line):
            constrains.append((note_of, CONSTRAIN.match(line).group(1).strip()))
        else:
            note = NOTE_OF.match(line)
            if note:
                note_of = dict_of.get(note.group(1))
            elif line.startswith("note"):
                note_of = None
            if blocks and blocks[-1] is not None:
                bodies[blocks[-1]].append(line)
    return bodies, syncs, constrains


def system_of(bodies, syncs, constrains, keys):
    """The system of the dictionaries, and how many edges and lines not read their local diagrams have. An event is (its
    dictionary or None for a sync, channel, number): the number tells the edges of one channel from one state apart."""
    synced = {(d, c) for c, ds in syncs for d in ds}
    number = {d: i for i, d in enumerate(bodies)}
    locals_, edges_read, not_read = [], 0, 0
    for d, lines in bodies.items():
        starts, edges, unread = read("\n".join(lines))
        edges_read, not_read = edges_read + len(edges), not_read + unread
        ids = {None: None, **{s: i for i, s in enumerate(dict.fromkeys(starts + [s for e in edges for s in e[:2] if s is not None]))}}
        ids.update((s, None) for s in starts)  # the start state is that of no instance
        g = {i: {} for i in ids.values()}
        for source, target, channel in edges:
            out = g[ids[source]]
            of = None if (d, channel) in synced else number[d]
            out[(of, channel, sum(c == channel for _, c, _ in out))] = ids[target]
        locals_.append(g)
    parts = {}
    for i, g in enumerate(locals_):
        for out in g.values():
            for c in out:
                parts.setdefault(c, set()).add(i)
    looks = {}
    for d, channel in constrains:
        for c, ds in parts.items():
            if c[1] == channel and (d is None or number[d] in ds):
                e = (max(ds) + 1) % len(locals_)
                looks[c] = e, set(list(locals_[e])[:len(locals_[e]) // 2 + 1])
    order = {c: i for i, c in enumerate(parts)}  # an event is its number: the planner sorts events
    return testgen_promotion.System([{q: {order[c]: t for c, t in out.items()} for q, out in g.items()} for g in locals_],
                                    {order[c]: tuple(sorted(ds)) for c, ds in parts.items() if len(ds) > 1},
                                    {order[c]: look for c, look in looks.items()}, keys), edges_read, not_read


def timed(f):
    wall, cpu = time.perf_counter(), time.process_time()
    out = f()
    return out, time.perf_counter() - wall, time.process_time() - cpu


def write_memory(write):
    try:
        import resource
        write("memory: %d MB" % (resource.getrusage(resource.RUSAGE_SELF).ru_maxrss // (2 ** 20 if sys.platform == "darwin" else 2 ** 10)))
    except ImportError:
        pass


def measure_promoted(system, max_events, write):
    """Writes the numbers as they come: the time at a limit is that from the start."""
    wall, cpu = time.perf_counter(), time.process_time()
    planner = testgen_promotion.Planner(system)

    def report(label):
        of = lambda kinds, items: sum(item[0] in kinds for item in items)
        sorts = [("edges", ("edge",)), ("pairs", ("pair",)), ("meetings", ("half", "held", "beside", "twin"))]
        write("%s: %d events, %d sequences, %s, %.1f s, cpu %.1f s"
              % (label, planner.events, len(planner.sequences),
                 ", ".join("%d of %d %s" % (of(k, planner.items) - of(k, planner.left), of(k, planner.items), name) for name, k in sorts),
                 time.perf_counter() - wall, time.process_time() - cpu))

    for most in sorted(max_events):
        more = True
        while planner.events < most and more:
            more = planner.extend()
        if not more:
            report("plan to the end")
            write("edges given up: %(cut off)d from a state its local diagram does not lead to, %(sync)d of a sync, "
                  "%(constrain)d under a constrain, %(other)d others" % planner.edges_left())
            break
        report("plan at least %d events" % most)
    write_memory(write)


def measure(m, max_events, max_places, write):
    """Writes the numbers as they come."""
    x, wall, cpu = timed(lambda: testgen.explore(m, max_places))
    write("explore: %d places, %d not explored, %.1f s, cpu %.1f s" % (len(x.steps), len(x.pending), wall, cpu))
    every, wall, cpu = timed(lambda: len(testgen.Tell(m, x).every()))
    write("pairs: %d, %.1f s, cpu %.1f s" % (every, wall, cpu))
    for most in max_events:
        planner = testgen.Planner(m, x, testgen.objective)
        new, wall, cpu = timed(lambda: planner.plan(most))
        sure, maybe = planner.totals.records
        events = sum(map(len, new))
        write("plan at most %d events: %d events, %d sequences, %d of %d edges, %d pairs, %d for certain, %.1f s, cpu %.1f s"
              % (most, events, len(new), testgen.edge_coverage(None, maybe), len(m.edges), len(maybe.told), len(sure.told), wall, cpu))
        if len(maybe.told) == every and events < most:
            break
    write_memory(write)


def main(argv, write=lambda line: print(line, flush=True)):
    parser = argparse.ArgumentParser(description="How long the test generation driver takes on a diagram, in numbers alone.")
    parser.add_argument("-values", type=int, default=1, help="how many values the variable has that stands in for the diagram's own")
    parser.add_argument("-keys", type=int, default=2, help="how many instances each dictionary of a promoted diagram may have")
    parser.add_argument("-max-events", help="the limits to plan for, one after another (default: 1000,4000, and 20000 as well when promoted)")
    parser.add_argument("-max-places", type=int, default=1000, help="how many places are explored: the pairs grow with its square")
    parser.add_argument("diagram", metavar="DIAGRAM.puml")
    args = parser.parse_args(argv)
    try:
        limits = args.max_events and [int(n) for n in args.max_events.split(",")]
        lines = list(lines_of(args.diagram))
        bodies, syncs, constrains = read_promoted(lines)
        if bodies:
            system, edges, unread = system_of(bodies, syncs, constrains, args.keys)
            write("promoted diagram: %d local diagrams, %d local states, %d local edges, %d syncs, %d constrains, %d lines not read"
                  % (len(bodies), sum(map(len, system.locals)), edges, len(syncs), len(constrains), unread))
            measure_promoted(system, limits or [1000, 4000, 20000], write)
            return 0
        starts, edges, unread = read("\n".join(lines))
        m = model_of(starts, edges, args.values)
        write("diagram: %d states, %d edges, %d start edges, %d lines not read"
              % (len({s for e in edges for s in e[:2] if s is not None} | set(starts)), len(edges), len(starts), unread))
        measure(m, limits or [1000, 4000], args.max_places, write)
    except Exception as e:  # its message may hold a name of the diagram
        write("error: %s at lines %s" % (type(e).__name__, ", ".join(str(f.lineno) for f in traceback.extract_tb(e.__traceback__))))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
