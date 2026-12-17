"""The writer of IR_COMMANDS_ja.md (csdfirwrite), from the IR JSON to a diagram, and the part of csdfir that builds the
IR JSON from what the writer writes. The guards, the posts and the other texts of each representation are written and
read as they are. A diagram declares CSDF-LANG and prefixes each label by the name of its representation only when it
has two or more representations (SYNTAX_ja.md); csdfir reads one that declares none in the language of -lang."""
import re

VERSION = "1.0.0"


class WriteError(Exception):
    pass


class ReadError(Exception):
    pass


def refusal(m):
    """Why the diagram syntax cannot express m, or None."""
    if m["promotes"] or m["syncs"]:
        return "a promote or a sync: the writer writes no local diagram"
    if any(c["param_type"]["type"] == "TUPLE" for c in m["channels"].values()):
        return "a tuple type: the diagram writes a type only as a text of a representation"
    for e in m["edges"]:
        if e["event"]["type"] == "INST":
            return "an instance event: the diagram has no syntax for it"
        if e["event"]["type"] == "TAU" and e["event"]["original"] is not None:
            return "a tau with its original event: the diagram has no syntax for it"
    return None


def event_text(ev, i):
    t = ev["type"]
    if t == "TAU":
        return "tau"
    if t == "EVENT":
        return ev["name"]
    if t == "CHAN":
        return ev["name"] + "." + ev["literal"][i]
    if t == "RECV":
        return ev["name"] + "?" + ev["free_ident"][i]
    return ev["name"] + "!" + ev["expr"][i]


def label(e, i):
    """The label of the representation i of an edge that has an event: its event, its guard and its post."""
    return " ; ".join([event_text(e["event"], i), e["guard"][i], e["post"][i]])


def hint_lines(e):
    return ["' CSDF-HINT-" + k.upper() + "".join(" " + v for v in e["hints"][k])
            for k in ("reads", "writes") if e["hints"][k] is not None]


def note_name(kind, scope):
    """The name of the note of kind of the diagram in the promote states scope: no two notes of a diagram share it."""
    return "_".join([kind] + scope)


class Writer:
    """The lines of the declarations of a diagram of the representations langs."""

    def __init__(self, langs):
        self.langs = langs
        self.declared = len(langs) >= 2

    def each(self, f):
        """The line f(k, prefix) of each representation k, prefix being the prefix of its labels: its name in a diagram
        that declares CSDF-LANG."""
        return [f(k, lang + ": " if self.declared else "") for k, lang in enumerate(self.langs)]

    def body(self, b, scope, depth):
        """The declarations of the diagram b in the promote states scope, indented by depth."""
        pad = "  " * depth
        out = [x for i, s in b["states"].items() if s["parent"] is None for x in self.state(b, i, depth)]
        if b["channels"]:
            out.append(pad + "note as " + note_name("channels", scope))
            out.extend(x for c, ch in b["channels"].items()
                       for x in self.each(lambda k, t: pad + "channel " + t + c + " : " + ch["param_type"]["name"][k]))
            out.append(pad + "end note")
        s = b["start_edge"]
        out.extend(self.each(lambda k, t: pad + "[*] --> " + s["dst"] + " : " + t + s["post"][k]))
        for e in b["edges"]:
            out.extend(pad + x for x in hint_lines(e))
            out.extend(self.each(lambda k, t: pad + e["src"] + " --> " + e["dst"] + " : " + t + label(e, k)))
        out.extend(pad + e["src"] + " --> [*]" for e in b["end_edges"])
        return out

    def state(self, b, i, depth):
        """The declaration of the state i of the diagram b, with the states in it."""
        s, pad = b["states"][i], "  " * depth
        children = [j for j, t in b["states"].items() if t["parent"] == i]
        out = [pad + 'state "' + s["name"] + '" as ' + i + (" {" if children else "")]
        out.extend(x for j in children for x in self.state(b, j, depth + 1))
        if children:
            out.append(pad + "}")
        out.extend(x for v, t in s["vars"].items() for x in self.each(lambda k, p: pad + i + " : " + p + v + " ; " + t[k]))
        return out


def write(m):
    """The diagram of m; WriteError when the diagram syntax cannot express m."""
    why = refusal(m)
    if why is not None:
        raise WriteError(why)
    w = Writer(m["langs"])
    head = ["@startuml"] + (["' CSDF-LANG " + " ".join(m["langs"])] if w.declared else [])
    return "\n".join(head + w.body(m, [], 0) + ["@enduml"]) + "\n"


def event_of(texts):
    """The event of the texts of an edge's event, one per representation."""
    m = re.fullmatch(r"(\w+)([.?!])(.*)", texts[0])
    if texts[0] == "tau":
        return {"type": "TAU", "original": None}
    if m is None:
        return {"type": "EVENT", "name": texts[0]}
    values = [re.fullmatch(r"\w+[.?!](.*)", t).group(1) for t in texts]
    key = {".": ("CHAN", "literal"), "?": ("RECV", "free_ident"), "!": ("SEND", "expr")}[m.group(2)]
    return {"type": key[0], "name": m.group(1), key[1]: values}


def read(text, lang=None):
    """The IR JSON of a diagram the writer writes. lang is csdfir's -lang: the language of the one representation of a
    diagram that declares no CSDF-LANG. ReadError when such a diagram comes without lang, or a diagram that declares
    CSDF-LANG comes with it."""
    lines = text.splitlines()
    declared = len(lines) > 1 and lines[1].startswith("' CSDF-LANG ")
    if declared and lang is not None:
        raise ReadError("-lang for a diagram that declares CSDF-LANG")
    if not declared and lang is None:
        raise ReadError("a diagram that declares no CSDF-LANG needs -lang")
    langs = lines[1].split()[2:] if declared else [lang]
    r = Reader([x.strip() for x in lines[(2 if declared else 1):-1]], langs, r"\w+: " if declared else "")
    return {"version": VERSION, "langs": langs, **r.body([]), "raw": text}


class Reader:
    """The declarations of the lines of a diagram of the representations langs, whose labels have the prefix tag."""

    def __init__(self, lines, langs, tag):
        self.lines, self.langs, self.tag, self.at = lines, langs, tag, 0

    def body(self, scope):
        """The diagram whose declarations come next, in the promote states scope."""
        b = {"states": {}, "channels": {}, "start_edge": None, "edges": [], "end_edges": [], "promotes": {}, "syncs": []}
        parents, hints, labels, tag = [None], {"reads": None, "writes": None}, {}, self.tag
        while self.at < len(self.lines):
            line = self.lines[self.at]
            self.at += 1
            if line == "}":
                parents.pop()
            elif line.startswith("state "):
                g = re.fullmatch(r'state "(.*)" as (\w+)( \{)?', line)
                b["states"][g.group(2)] = {"name": g.group(1), "parent": parents[-1], "vars": {}}
                if g.group(3):
                    parents.append(g.group(2))
            elif line.startswith("channel "):
                g = re.fullmatch(r"channel " + tag + r"(\w+) : (.*)", line)
                ch = b["channels"].setdefault(g.group(1), {"name": g.group(1), "param_type": {"type": "NAME", "name": []}})
                ch["param_type"]["name"].append(g.group(2))
            elif re.match(r"' CSDF-LANG( |$)", line):
                raise ReadError("CSDF-LANG in the body of a diagram: it is written only as the representations line")
            elif line.startswith("' CSDF-HINT-"):
                g = line.split()
                hints[g[1][len("CSDF-HINT-"):].lower()] = g[2:]
            elif " --> " in line:
                g = re.fullmatch(r"(\S+) --> (\S+)(?: : " + tag + r"(.*))?", line)
                src, dst = g.group(1), g.group(2)
                if g.group(3) is None:
                    add_edge(b, scope, src, dst, [], hints)
                    continue
                labels.setdefault((src, dst), []).append(g.group(3))
                if len(labels[(src, dst)]) == len(self.langs):
                    add_edge(b, scope, src, dst, labels.pop((src, dst)), hints)
                    hints = {"reads": None, "writes": None}
            elif line not in ("note as " + note_name("channels", scope), "end note"):
                g = re.fullmatch(r"(\w+) : " + tag + r"(\w+) ; (.*)", line)
                b["states"][g.group(1)]["vars"].setdefault(g.group(2), []).append(g.group(3))
        return b


def add_edge(b, scope, src, dst, labels, hints):
    """Adds to the diagram b in the promote states scope its edge from src to dst with the labels, one per
    representation."""
    name = {"type": "DRAWN", "scope": scope, "src": src, "labels": labels, "dst": dst}
    if src == "[*]":
        b["start_edge"] = {"type": "START_EDGE", "id": "s0", "name": name, "dst": dst, "post": labels}
        return
    if dst == "[*]":
        b["end_edges"].append({"type": "END_EDGE", "id": "t%d" % len(b["end_edges"]), "name": name, "src": src,
                               "event": {"type": "TICK"}})
        return
    fields = [label.split(" ; ") for label in labels]
    b["edges"].append({"type": "EDGE", "id": "e%d" % len(b["edges"]), "name": name, "src": src, "dst": dst,
                       "event": event_of([f[0] for f in fields]), "guard": [f[1] for f in fields],
                       "post": [f[2] for f in fields], "hints": hints})
