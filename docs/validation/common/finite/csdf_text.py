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


def hint_lines(e):
    return ["' CSDF-HINT-" + k.upper() + "".join(" " + v for v in e["hints"][k])
            for k in ("reads", "writes") if e["hints"][k] is not None]


def write(m):
    """The diagram of m; WriteError when the diagram syntax cannot express m."""
    why = refusal(m)
    if why is not None:
        raise WriteError(why)
    langs = m["langs"]
    declared = len(langs) >= 2
    out = ["@startuml"] + (["' CSDF-LANG " + " ".join(langs)] if declared else [])

    def tagged(lang):
        """The prefix of a label of the representation lang: its name in a diagram that declares CSDF-LANG."""
        return lang + ": " if declared else ""

    def state(i, depth):
        s, pad = m["states"][i], "  " * depth
        children = [j for j, t in m["states"].items() if t["parent"] == i]
        out.append(pad + 'state "' + s["name"] + '" as ' + i + (" {" if children else ""))
        for j in children:
            state(j, depth + 1)
        if children:
            out.append(pad + "}")
        out.extend(pad + i + " : " + tagged(lang) + v + " ; " + t[k] for v, t in s["vars"].items()
                   for k, lang in enumerate(langs))

    for i, s in m["states"].items():
        if s["parent"] is None:
            state(i, 0)
    if m["channels"]:
        out.append("note as channels")
        out.extend("channel " + tagged(lang) + c + " : " + ch["param_type"]["name"][k]
                   for c, ch in m["channels"].items() for k, lang in enumerate(langs))
        out.append("end note")
    s = m["start_edge"]
    out.extend("[*] --> " + s["dst"] + " : " + tagged(lang) + s["post"][k] for k, lang in enumerate(langs))
    for e in m["edges"]:
        out.extend(hint_lines(e))
        out.extend(e["src"] + " --> " + e["dst"] + " : " + tagged(lang) + event_text(e["event"], k) + " ; " +
                   e["guard"][k] + " ; " + e["post"][k] for k, lang in enumerate(langs))
    out.extend(e["src"] + " --> [*]" for e in m["end_edges"])
    return "\n".join(out + ["@enduml"]) + "\n"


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
    tag = r"\w+: " if declared else ""
    m = {"version": VERSION, "langs": langs, "states": {}, "channels": {}, "start_edge": None, "edges": [],
         "end_edges": [], "promotes": {}, "syncs": [], "raw": text}
    parents, hints, labels = [None], {"reads": None, "writes": None}, {}
    for line in (x.strip() for x in lines[(2 if declared else 1):-1]):
        if line == "}":
            parents.pop()
        elif line.startswith("state "):
            g = re.fullmatch(r'state "(.*)" as (\w+)( \{)?', line)
            m["states"][g.group(2)] = {"name": g.group(1), "parent": parents[-1], "vars": {}}
            if g.group(3):
                parents.append(g.group(2))
        elif line.startswith("channel "):
            g = re.fullmatch(r"channel " + tag + r"(\w+) : (.*)", line)
            ch = m["channels"].setdefault(g.group(1), {"name": g.group(1), "param_type": {"type": "NAME", "name": []}})
            ch["param_type"]["name"].append(g.group(2))
        elif re.match(r"' CSDF-LANG( |$)", line):
            raise ReadError("CSDF-LANG in the body of a diagram: it is written only as the representations line")
        elif line.startswith("' CSDF-HINT-"):
            g = line.split()
            hints[g[1][len("CSDF-HINT-"):].lower()] = g[2:]
        elif " --> [*]" in line:
            src = line.split()[0]
            m["end_edges"].append({"type": "END_EDGE", "id": "t%d" % len(m["end_edges"]),
                                   "name": {"type": "DRAWN", "scope": [], "src": src, "labels": [], "dst": "[*]"},
                                   "src": src, "event": {"type": "TICK"}})
        elif " --> " in line:
            g = re.fullmatch(r"(\S+) --> (\w+) : " + tag + r"(.*)", line)
            labels.setdefault((g.group(1), g.group(2)), []).append(g.group(3))
            if len(labels[(g.group(1), g.group(2))]) == len(langs):
                add_edge(m, g.group(1), g.group(2), labels.pop((g.group(1), g.group(2))), hints)
                hints = {"reads": None, "writes": None}
        elif line not in ("note as channels", "end note"):
            g = re.fullmatch(r"(\w+) : " + tag + r"(\w+) ; (.*)", line)
            m["states"][g.group(1)]["vars"].setdefault(g.group(2), []).append(g.group(3))
    return m


def add_edge(m, src, dst, labels, hints):
    name = {"type": "DRAWN", "scope": [], "src": src, "labels": labels, "dst": dst}
    if src == "[*]":
        m["start_edge"] = {"type": "START_EDGE", "id": "s0", "name": name, "dst": dst, "post": labels}
        return
    fields = [label.split(" ; ") for label in labels]
    m["edges"].append({"type": "EDGE", "id": "e%d" % len(m["edges"]), "name": name, "src": src, "dst": dst,
                       "event": event_of([f[0] for f in fields]), "guard": [f[1] for f in fields],
                       "post": [f[2] for f in fields], "hints": hints})
