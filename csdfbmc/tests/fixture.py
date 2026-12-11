"""Diagrams written by hand for the tests, in the JSON csdfpromote -format json prints
(core.DiagramDoc, version 7). The atoms follow the reader only as far as the
tests need: a hole is $name or $name' (a space after it ends it before a
character that could continue the name, as in docs/SYNTAX.md), and ${}
takes the next of the terms given."""
from __future__ import annotations

import re
import unicodedata
from types import MappingProxyType

from csdfbmc.checks import NO_CODE, Checks
from csdfbmc.environment import NONE as NO_ENVIRONMENT


def continues_name(c: str) -> bool:
    """Whether c may appear in an identifier (csdf/ident)."""
    return c == "_" or unicodedata.category(c)[0] in "LN"


def term(t):
    """A term: "x" is the variable x before the step, "x'" after it; a dict
    is a term already."""
    if isinstance(t, dict):
        return t
    if t.endswith("'"):
        return {"kind": "free", "name": t[:-1], "primed": True}
    return {"kind": "free", "name": t}


def lit(value):
    """A literal: the JSON value it is."""
    return {"kind": "lit", "value": value}


def idx(m, k):
    return {"kind": "index", "map": term(m), "key": term(k)}


def fld(t, name):
    return {"kind": "field", "of": term(t), "name": name}


def bound(i):
    return {"kind": "bound", "index": i}


def atom(text, *terms):
    """The atom text, its holes $x, $x' and ${} (the next of terms)."""
    pieces, holes, args, given = [""], [], [], list(terms)
    i = 0
    while i < len(text):
        c = text[i]
        if c == "$" and text[i + 1:i + 3] == "{}":
            t = term(given.pop(0))
            i += 3
        elif c == "$" and i + 1 < len(text) and continues_name(text[i + 1]) and not text[i + 1].isdigit():
            j = i + 1
            while j < len(text) and continues_name(text[j]):
                j += 1
            name = text[i + 1:j]
            if j < len(text) and text[j] == "'":
                name += "'"
                j += 1
            if j + 1 < len(text) and text[j] == " " and continues_name(text[j + 1]):
                j += 1
            t = term(name)
            i = j
        else:
            pieces[-1] += c
            i += 1
            continue
        if t not in args:
            args.append(t)
        holes.append(args.index(t))
        pieces.append("")
    primed = [_primed(a) for a in args]
    wire = [pieces[0]] + [(" " + p if p and continues_name(p[0]) else p) for p in pieces[1:]]
    function = _escaped(pieces[0]) + "".join(
        f"$_{h}" + (" " if p and continues_name(p[0]) else "") + _escaped(p) for h, p in zip(holes, pieces[1:]))
    return {"kind": "atom", "pieces": pieces, "holes": holes, "args": args, "text": wire, "primed": primed, "function": function}


def _escaped(piece):
    return re.sub(r"\$(?=[{\w])", r"\\$", piece)


def _primed(t):
    while t["kind"] in ("index", "field"):
        t = t["map"] if t["kind"] == "index" else t["of"]
    return t["kind"] == "free" and t.get("primed", False)


def builtin(op, *args, state=None, states=None):
    b = {"kind": "builtin", "op": op, "args": [term(a) for a in args]}
    if state is not None:
        b["state"] = state
    if states is not None:
        b["states"] = states
    return b


def inputs(function, ins, fields):
    """@inputs(function; ins; fields): the input function of the fields,
    of the inputs ins."""
    return {"kind": "builtin", "op": "inputs", "function": function, "inputs": len(ins), "args": [term(a) for a in [*ins, *fields]]}


def eq(a, b):
    return builtin("eq", a, b)


def exists(type_, *body):
    return {"kind": "exists", "type": type_, "body": list(body)}


def edge(src, dst, event, guard=(), post=(), drawn=()):
    channel, *rest = re.split(r"([?!])", event)
    return {"src": src, "dst": dst, "channel": channel,
            "fields": [{"dir": d, "name": n} for d, n in zip(rest[::2], rest[1::2])],
            "label": event, "guard": list(guard), "post": list(post), "drawn": [{"file": f, "line": n} for f, n in drawn]}


def end(src, drawn=()):
    return {"src": src, "drawn": [{"file": f, "line": n} for f, n in drawn]}


def _typed(vs, types):
    """The variables vs with their types: as types gives, else the type
    named like each."""
    return [{"name": v, "type": types.get(v, v)} for v in vs]


def family(m, init, states, key="k", key_type=None, types=None, blocks=None, labels=None):
    """The family of the map m keyed by the IDs of key_type, the type named
    like key unless given: states maps each local state to its variables, in
    order, of the types types gives, else of the types named like them; init
    is the start state, which is absence; blocks and labels are its blocks
    and the labels of its local states, none unless given."""
    return {"map": m, "key": key, "key_type": key if key_type is None else key_type, "init": init, "states": list(states),
            "vars": {s: _typed(vs, types or {}) for s, vs in states.items()}, "blocks": dict(blocks or {}), "labels": dict(labels or {})}


def typed_vars(states, types=None):
    """The "vars" of a diagram whose states states maps to their
    variables, of the types types gives, else of the types named like them."""
    return {s: _typed(vs, types or {}) for s, vs in states.items()}


def channels_of(edges, types):
    """The channels of edges, each field of the type types gives the
    variable it sends, else of the type named like the field, as the first
    edge on the channel names it."""
    out = {}
    for e in edges:
        if e["channel"] != "tau" and e["fields"]:
            out.setdefault(e["channel"], [types.get(f["name"], f["name"]) for f in e["fields"]])
    return out


def redeclared(d):
    """d with its channels declared again as channels_of does, after its
    edges were changed."""
    return dict(d, channels=channels_of(d["edges"], {}))


def diagram(states, init, init_post=(), edges=(), ends=(), name="D", assumes=(), families=(), types=None, channels=None):
    """A diagram: states maps each state to its variables, in order, of the
    types types gives, else of the type named like each; channels declares
    the channels, else each as channels_of does."""
    types = types or {}
    return {"version": 7, "post_mode": "predicate", "name": name, "states": list(states), "labels": {},
            "vars": {s: _typed(vs, types) for s, vs in states.items()},
            "channels": channels_of(edges, types) if channels is None else channels, "init": init, "init_post": list(init_post),
            "init_drawn": [], "edges": list(edges), "ends": list(ends), "assumes": list(assumes),
            "families": list(families)}


def load(doc):
    from csdfbmc.model import Diagram
    return Diagram.from_json(doc)


_GLUE = None

# NO_CHECKS is the checks of a walk that checks nothing: no types, no
# ghosts, no invariants, and no code.
NO_CHECKS = Checks(code=NO_CODE, types={})


def glue():
    """The reference Python glue, checked, one for the whole run (it runs
    in-process and holds no state between requests but its caches)."""
    global _GLUE
    from csdfbmc.protocol import checked, start_module
    if _GLUE is None:
        _GLUE = checked(start_module("csdfbmc.python_glue", []))
    return _GLUE


def explorer(d, checks, cone=False, por=False, symmetry=False, environment=NO_ENVIRONMENT, **options):
    """An Explorer walking d, a diagram written by hand (or a Diagram), its
    atoms read by the reference Python glue, with the reductions asked for
    built as the command builds them (csdfbmc.cli.reductions)."""
    from csdfbmc.cli import reductions
    from csdfbmc.explore import Explorer
    from csdfbmc.model import Diagram
    if not isinstance(d, Diagram):
        d = load(d)
    return Explorer(d, checks, glue(), environment=environment, **options, **reductions(d, checks, glue(), environment, cone=cone, por=por,
                                                               avoid=options.get("avoid"), symmetry=symmetry))


def command(test, diagram, *args, checks="TYPES = {}\n", **seams):
    """csdfirbmc's main run on diagram and checks as run_main runs it, with
    seams in place of what main takes by default (its stopping and
    reporting)."""
    import functools
    from csdfbmc.__main__ import main
    return run_main(test, functools.partial(main, **seams), diagram, *args, checks=checks)


def written(test, name: str, text: str) -> str:
    """The path of a file name, holding text, in a directory test cleans up."""
    import os
    import tempfile
    d = tempfile.TemporaryDirectory()
    test.addCleanup(d.cleanup)
    path = os.path.join(d.name, name)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
    return path


def run_main(test, main, diagram, *args, checks="TYPES = {}\n"):
    """main (csdfirbmc's or csdfirbmc next's) run on diagram, a diagram written by
    hand, and a checks module of the text checks, both written to files that
    test cleans up: its exit code, standard output and standard error."""
    import io
    import json
    from contextlib import redirect_stderr, redirect_stdout
    path, checks_path = written(test, "d.json", json.dumps(diagram)), written(test, "t.py", checks)
    out, err = io.StringIO(), io.StringIO()
    with redirect_stdout(out), redirect_stderr(err):
        code = main([path, checks_path, *args])
    return code, out.getvalue(), err.getvalue()


def findings(result) -> set:
    """The findings of a walk by their shape, without their counts, traces
    or examples: what a reduction must leave as it is."""
    return {tuple(sorted((k, tuple(v) if isinstance(v, list) else v) for k, v in g.items() if k not in ("count", "trace", "example", "stuck")))
            for g in result.groups()}


EXAMPLES = {
    "printer": ("printer_formal.json", "printer_formal_defs.py"),
    "printer_retry": ("printer_retry_formal.json", "printer_retry_formal_checks.py"),
    "attempts": ("attempts/attempts.json", "attempts/checks.py"),
}


def testdata_files(diagram, checks):
    """The diagram of csdf/bmc/explore/testdata at the path diagram, read,
    and the path and the text of the checks module at the path checks."""
    import json
    import os
    root = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "csdf", "bmc", "explore", "testdata")
    with open(os.path.join(root, diagram), encoding="utf-8") as f:
        d = json.load(f)
    path = os.path.join(root, checks)
    with open(path, encoding="utf-8") as f:
        return d, path, f.read()


def example(name, cone=False, por=False, symmetry=False, environment=NO_ENVIRONMENT, **options):
    """An Explorer walking the example of examples/csdfirbmc named name, its atoms
    read by the reference Python glue given its checks module."""
    import os
    from csdfbmc import lifting
    from csdfbmc.checks import load_checks
    from csdfbmc.cli import reductions
    from csdfbmc.explore import Explorer
    from csdfbmc.protocol import checked, start_module
    root = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "examples", "csdfirbmc")
    path, checks = (os.path.join(root, p) for p in EXAMPLES[name])
    loaded = load_checks(checks)
    started = start_module("csdfbmc.python_glue", [checks])
    d, client = lifting.load(path, started), checked(started)
    return Explorer(d, loaded, client, environment=environment, **options, **reductions(d, loaded, client, environment, cone=cone, por=por,
                                                               avoid=options.get("avoid"), symmetry=symmetry))


# The table of checks that give none (invariants, ghosts, environment):
# read-only, so no test changes it for another.
EMPTY = MappingProxyType({})


def local_checks(types, *, invariants=EMPTY, ghosts=EMPTY, sources=(), environment=EMPTY, symmetric=()):
    """The checks of Python functions called here (csdfbmc.checks.local),
    each table EMPTY unless given."""
    from csdfbmc.checks import local
    return local(types, invariants=invariants, ghosts=ghosts, sources=list(sources),
                 environment=environment, symmetric=tuple(symmetric))
