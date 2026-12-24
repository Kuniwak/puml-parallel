#!/usr/bin/env python3
"""How long the prototype of the test generation driver takes on a diagram, for a diagram that may not leave where it is.

    python3 docs/validation/6/finite/testgen_speed.py [-values N] [-max-events N,N...] [-max-places N] DIAGRAM.puml

It reads the diagram given alone, writes no file and opens no connection. It prints numbers under labels fixed by this
file: no name, no text of a guard or a post, no comment and no path; on an error, the kind of the error and the lines of
the scripts it came through.

It evaluates no guard and no post: every guard holds, and the state variables have no values, so that it needs no glue
and no definitions. -values N stands in for them by one variable of N values, which a fourth of the edges change: with it
the driver meets up to N times as many places. The time a guard and a post take to evaluate is not measured.
"""
import argparse
import re
import sys
import time
import traceback

import testgen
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


def measure(m, max_events, max_places, write):
    """Writes the numbers as they come."""
    def timed(f):
        wall, cpu = time.perf_counter(), time.process_time()
        out = f()
        return out, time.perf_counter() - wall, time.process_time() - cpu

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
    try:
        import resource
        write("memory: %d MB" % (resource.getrusage(resource.RUSAGE_SELF).ru_maxrss // (2 ** 20 if sys.platform == "darwin" else 2 ** 10)))
    except ImportError:
        pass


def main(argv, write=lambda line: print(line, flush=True)):
    parser = argparse.ArgumentParser(description="How long the test generation driver takes on a diagram, in numbers alone.")
    parser.add_argument("-values", type=int, default=1, help="how many values the variable has that stands in for the diagram's own")
    parser.add_argument("-max-events", default="1000,4000", help="the limits to plan for, one after another")
    parser.add_argument("-max-places", type=int, default=1000, help="how many places are explored: the pairs grow with its square")
    parser.add_argument("diagram", metavar="DIAGRAM.puml")
    args = parser.parse_args(argv)
    try:
        with open(args.diagram, encoding="utf-8") as f:
            starts, edges, unread = read(f.read())
        m = model_of(starts, edges, args.values)
        write("diagram: %d states, %d edges, %d start edges, %d lines not read"
              % (len({s for e in edges for s in e[:2] if s is not None} | set(starts)), len(edges), len(starts), unread))
        measure(m, [int(n) for n in args.max_events.split(",")], args.max_places, write)
    except Exception as e:  # its message may hold a name of the diagram
        write("error: %s at lines %s" % (type(e).__name__, ", ".join(str(f.lineno) for f in traceback.extract_tb(e.__traceback__))))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
