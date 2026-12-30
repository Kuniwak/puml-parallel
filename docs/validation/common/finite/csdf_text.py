"""The writer of csdfir -out-format csdf (IR_COMMANDS_ja.md), from the IR JSON to a diagram, the part of csdfir that builds
the IR JSON from what the writer writes, and the kind csdfir reads its input as. A type is written and read by SYNTAX_ja.md's type; the guards, the posts and the other texts of each representation are written and
read as they are. A diagram declares its representations by CSDF-LANG and prefixes each label by the name of its
representation (SYNTAX_ja.md); csdfir takes the languages from CSDF-LANG alone. A promote
is written as its <<promote>> state, whose body is the promote's local diagram written inline when the promote has one,
followed by its parameters; the syncs and the constrains are written as their notes."""
import json
import re

from hints import every, override
from invariants import (EVENT_TEXTS, RESERVED_NAMES, dictionary_type, dictionary_variables, distinct, edges, ended,
                        event_names, events, fielded, identifier, label_reprs, irs, other_names, other_reprs, plain)

VERSION = "1.0.0"
FORMS = {"?": "BIND", "!": "BIND", ".": "CHAN"}  # the form of a constrain by the mark of its event
MARKS = {"BIND": "?", "CHAN": "."}  # the mark written for each form
PARAMS = ("id_param", "id_type", "item_type")  # the parameters of a promote, in the order of their declaration
TYPED = ("id_type", "item_type")  # the parameters of a promote that are types
BUILTINS = {"tuple": ("TUPLE", "fst", "snd"), "dict": ("DICT", "key", "value")}  # SYNTAX_ja.md's builtinType


def type_shape(s):
    """The type text s of one representation read by SYNTAX_ja.md's type: a nested tuple of the IR type and its
    operands, the text of a type name at each leaf. A text that is no builtinType is a type name."""
    m = re.fullmatch(r"(tuple|dict) (.*)", s)
    ops = operands(m.group(2)) if m else None
    if ops is None:
        return ("NAME", s)
    return (BUILTINS[m.group(1)][0],) + tuple(type_shape(o) if paren else ("NAME", o) for paren, o in ops)


def operands(s):
    """The two typeOperands of s separated by one space, each with whether it was parenthesized, or None."""
    out = []
    while s and len(out) < 2:
        if s[0] == "(":
            depth = 0
            for i, ch in enumerate(s):
                depth += {"(": 1, ")": -1}.get(ch, 0)
                if depth == 0:
                    break
            if depth != 0:
                return None
            out.append((True, s[1:i]))
            s = s[i + 1:]
        else:
            m = re.match(r"[^ ()]+", s)
            if m is None:
                return None
            out.append((False, m.group(0)))
            s = s[m.end():]
        if len(out) == 1:
            if not s.startswith(" "):
                return None
            s = s[1:]
    return out if len(out) == 2 and s == "" else None


def skeleton(shape):
    """The shape with its type names left out."""
    return "NAME" if shape[0] == "NAME" else (shape[0],) + tuple(skeleton(x) for x in shape[1:])


def read_type(texts):
    """The IR type (Ty) of the type texts of a declaration, one per representation. ReadError when the
    representations read as types of different shapes."""
    shapes = [type_shape(t) for t in texts]
    if any(skeleton(x) != skeleton(shapes[0]) for x in shapes):
        raise ReadError("representations of a type that read as built-in types of different shapes")
    return ty_of(shapes)


def ty_of(shapes):
    if shapes[0][0] == "NAME":
        return {"type": "NAME", "name": [x[1] for x in shapes]}
    tag, a, b = next(v for v in BUILTINS.values() if v[0] == shapes[0][0])
    return {"type": tag, a: ty_of([x[1] for x in shapes]), b: ty_of([x[2] for x in shapes])}


def type_text(t, k):
    """The type text of the k-th representation of the IR type t."""
    if t["type"] == "NAME":
        return t["name"][k]
    word = next(w for w, v in BUILTINS.items() if v[0] == t["type"])
    _, a, b = BUILTINS[word]
    return " ".join([word] + [operand_text(t[x], k) for x in (a, b)])


def operand_text(t, k):
    s = type_text(t, k)
    return s if t["type"] == "NAME" and re.fullmatch(r"[^ ()]+", s) else "(" + s + ")"


def unreadable_names(t):
    """The type names of the IR type t that read back as another type."""
    if t["type"] == "NAME":
        return [s for s in t["name"] if type_shape(s) != ("NAME", s)]
    _, a, b = next(v for v in BUILTINS.values() if v[0] == t["type"])
    return unreadable_names(t[a]) + unreadable_names(t[b])


def types(b):
    """The IR types of the diagram b: of its channels, its state variables and its promotes."""
    return ([c["field_type"] for c in b["channels"].values()] + [v["type"] for s in b["states"].values() for v in s["vars"]]
            + [p[f] for p in b["promotes"].values() for f in TYPED])


PREFIX = r"(?P<lang>\w+): "  # the prefix of a label, its group lang the name of the representation


def out_of_order(langs, lang, done):
    """Why the definition prefixed by lang cannot follow the done definitions of its declaration in a diagram of the
    representations langs, or None: a declaration defines each representation once, in the order of CSDF-LANG."""
    if done >= len(langs):
        return "a declaration with a definition more than the representations CSDF-LANG declares"
    if lang != langs[done]:
        return "a definition of %s where CSDF-LANG declares %s" % (lang, langs[done])
    return None


def unlike(done, sync):
    """Why the definition sync of a sync declaration cannot follow the done definitions of the declaration, or None: the
    definitions of a sync declaration name one channel and one list of dictionaries (condition 7 of the syntax of
    SYNTAX_ja.md)."""
    if done and sync != done[0]:
        return "a sync whose representations name different channels or dictionaries"
    return None


def nested(parent, promote):
    """Why a state declared in the body of the state parent (None at the top of a diagram) cannot be, or None: the body
    of a state declares <<promote>> states alone (condition 6 of the semantic analysis of SYNTAX_ja.md)."""
    if parent is not None and not promote:
        return "a state declared in the body of the state %s: the body of a state declares <<promote>> states alone" % parent
    return None


def undefined(b, n, pending):
    """Why a declaration of the diagram b lacks the definition of one of the n representations, or None (condition 2 of
    the semantic analysis of SYNTAX_ja.md); pending holds the definitions of the edges and of the sync not yet
    complete."""
    defined = ([c["field_type"]["name"] for c in b["channels"].values()] +
               [v["type"] for s in b["states"].values() for v in s["vars"]] +
               [p[f] for p in b["promotes"].values() for f in PARAMS] +
               [c["guard"] for p in b["promotes"].values() for c in p["constrains"]])
    if pending or any(len(x) != n for x in defined):
        return "a declaration without the definition of each representation CSDF-LANG declares"
    return None


def fullmatch(pattern, line):
    """The match of pattern with the whole line; ReadError when the line is no such declaration."""
    m = re.fullmatch(pattern, line)
    if m is None:
        raise ReadError("no declaration of the diagram syntax: " + line)
    return m


class WriteError(Exception):
    pass


class ReadError(Exception):
    pass


def bodies(b):
    """The diagram b and the local diagrams of its promotes, nested ones included."""
    return [b] + [x for p in b["promotes"].values() if p["ir"] is not None for x in bodies(p["ir"])]


def undeclared(b):
    """Why an edge of the diagram b leaves or enters a state the diagram does not declare, or None (condition 10 of the
    semantic analysis of SYNTAX_ja.md)."""
    ends = [x for e in b["edges"] + b["end_edges"] + start_edges(b) for x in (e.get("src"), e.get("dst")) if x]
    missing = [x for x in ends if x not in b["states"]]
    if missing:
        return "an edge of a state the diagram does not declare: " + missing[0]
    return None


def unsound(b):
    """Why the diagram b breaks one of the conditions 1, 10, 14 and 15 of the semantic analysis of SYNTAX_ja.md that
    undeclared leaves, or None."""
    if "start_edge" in b and ended(b):
        return "an end edge of a state with another edge or with a <<promote>> state"
    promoted = [x for e in edges(b) for x in (e.get("src"), e.get("dst")) if x in b["promotes"]]
    if promoted:
        return "an edge of the <<promote>> state " + promoted[0]
    missing = sorted(fielded(b) - set(b["channels"]))
    if missing:
        return "an event with a field on a channel the diagram does not declare: " + missing[0]
    if plain(b) & set(b["channels"]):
        return "an event without a field named as a channel: " + min(plain(b) & set(b["channels"]))
    for p in b["promotes"].values():
        dictionary = dictionary_variables(b, p)
        if not dictionary:
            return "a <<promote>> state in a state without the state variable " + p["dict"]
        if any(not dictionary_type(v["type"], p) for v in dictionary):
            return ("a state variable %s whose type is not dict of the key type and tuple of the type of the state IDs and the"
                    " item type of its <<promote>> state" % p["dict"])
    if not distinct((p["parent"], p["dict"]) for p in b["promotes"].values()):
        return "two <<promote>> states of one dictionary in one state"
    return None


def start_edges(b):
    """The start edges of the diagram b: the one of a model, those of a local diagram."""
    return [b["start_edge"]] if "start_edge" in b else b["start_edges"]


def refusal(m, semicolons=True):
    """Why the diagram syntax cannot express m, or None; a semicolon in a label is let pass unless semicolons."""
    for b in bodies(m):
        if any(unreadable_names(t) for t in types(b)):
            return "a type name that reads back as another type: the diagram writes a type by SYNTAX_ja.md's type"
        if not start_edges(b):
            return "a local diagram without a start edge: the body of a diagram has one or more"
        if any(re.fullmatch(r'([^"\\\n\r]|\\\\)+', s["name"]) is None for s in b["states"].values()):
            return "a name of a state that SYNTAX_ja.md's stateName does not derive"
        if any(not s for e in edges(b) if "pattern" in e for v in events(e["pattern"]) if v["type"] in EVENT_TEXTS
               for s in v[EVENT_TEXTS[v["type"]]]):
            return "an event whose field is empty"
    if not distinct(i for b in bodies(m) for i in b["states"]):
        return "a state ID of two diagrams"
    labels = [s for b in bodies(m) for r in label_reprs(b) for s in r]
    if any("\n" in s or "\r" in s for s in labels + [s for b in bodies(m) for r in other_reprs(b) for s in r]):
        return "a text with a line break: the diagram writes each text on one line"
    if semicolons and any(";" in s for s in labels):
        return "a text of a label with a semicolon: the diagram separates the event, the guard and the post of a label by ;"
    return None


def input_kind(text):
    """The kind csdfir reads its input text as: "tree" for a composition tree, "ir" for an IR, "diagram" for a diagram.
    A text whose first character but blanks is { is JSON, a composition tree when it is an object with op at its top
    level, which no IR has."""
    if not text.lstrip().startswith("{"):
        return "diagram"
    return "tree" if "op" in json.loads(text) else "ir"


def event_text(ev, i):
    t = ev["type"]
    if t == "TAU":
        return "tau" if ev["original"] is None else "tau(" + event_text(ev["original"], i) + ")"
    if t == "EVENT":
        return ev["name"]
    if t == "CHAN":
        return ev["name"] + "." + ev["literal"][i]
    if t == "RECV":
        return ev["name"] + "?" + ev["free_ident"][i]
    return ev["name"] + "!" + ev["expr"][i]


def label(e, i):
    """The label of the representation i of an edge that has an event: its event, its guard and its post, if any,
    without the empty guard and post that no nonempty one follows (SYNTAX_ja.md's edgeDecl lets them be omitted)."""
    parts = [event_text(e["pattern"], i), e["guard"][i]] + ([e["post"][i]] if "post" in e else [])
    while len(parts) > 1 and parts[-1] == "":
        parts.pop()
    return " ; ".join(parts)


def written_once(es, form):
    """The edges es but those whose written form, form(e), an edge before them has: such edges have one transition
    relation, and the reader would give them one name."""
    seen, out = set(), []
    for e in es:
        if form(e) not in seen:
            seen.add(form(e))
            out.append(e)
    return out


def hint_lines(e):
    d = e["declared_hints"]
    return ["' CSDF-HINT-" + k.upper() + "".join(" " + v for v in d[k]) for k in ("reads", "writes") if d[k] is not None]


def note_name(kind, scope):
    """The name of the note of kind of the diagram in the promote states scope: no two notes of a diagram share it."""
    return "_".join([kind] + scope)


def local_of(p):
    """The local diagram the <<promote>> state of the promote p holds in its body: its model, None for a state
    without body."""
    return p["ir"]


def sync_dicts(s):
    """The dictionaries of the sync s, in the order of the sync."""
    return ", ".join(s["dicts"])


def constrain_event(c, i):
    """The event of the constrain c in the representation i."""
    if c["form"] == "TAU":
        return "tau"
    if c["form"] == "EVENT":
        return c["name"]
    return c["name"] + MARKS[c["form"]] + c["arg"][i]


def constrain_text(c, i):
    """The constrain c in the representation i: its event and its guard."""
    return constrain_event(c, i) + " ; " + c["guard"][i]


def constrain_of(event):
    """The constrain of the event of a constrain's text, before its texts of each representation: a form with a value
    takes an argument of each representation."""
    if event == "tau":
        return {"form": "TAU", "guard": []}
    m = re.fullmatch(r"(\w+)([.?!])(.*)", event)
    if m is None:
        return {"form": "EVENT", "name": event, "guard": []}
    return {"form": FORMS[m.group(2)], "name": m.group(1), "arg": [], "guard": []}


class Writer:
    """The lines of the declarations of a diagram of the representations langs."""

    def __init__(self, langs):
        self.langs = langs

    def label(self, e, k, prefix):
        """The text after " : " of the line of the edge e in the representation k: the prefix and its label."""
        return prefix + label(e, k)

    def start_label(self, s, k, prefix):
        """The text after " : " of the line of the start edge s in the representation k: the prefix and its post."""
        return prefix + s["post"][k]

    def each(self, f):
        """The line f(k, prefix) of each representation k, prefix being the prefix of its labels: its name."""
        return [f(k, lang + ": ") for k, lang in enumerate(self.langs)]

    def form(self, e):
        """The written form of the edge e: its source, its destination and its label in each representation."""
        labels = tuple(label(e, k) for k in range(len(self.langs))) if "pattern" in e and e["type"] != "END_EDGE" else ()
        return e.get("src", "[*]"), e.get("dst", "[*]"), labels

    def body(self, b, scope, depth):
        """The declarations of the diagram b in the promote states scope, indented by depth."""
        pad = "  " * depth
        out = [x for i, s in b["states"].items() if s["parent"] is None for x in self.state(b, i, scope, depth)]
        if b["channels"]:
            out.append(pad + "note as " + note_name("channels", scope))
            out.extend(x for c, ch in b["channels"].items()
                       for x in self.each(lambda k, t: pad + "channel " + t + c + " : " + type_text(ch["field_type"], k)))
            out.append(pad + "end note")
        if "start_edge" in b:
            s = b["start_edge"]
            if any(s["post"]):
                out.extend(self.each(lambda k, t: pad + "[*] --> " + s["dst"] + " : " + self.start_label(s, k, t)))
            else:
                out.append(pad + "[*] --> " + s["dst"])
        for s in written_once(b.get("start_edges", []), self.form):
            out.extend(self.each(lambda k, t: pad + "[*] --> " + s["dst"] + " : " + self.label(s, k, t)))
        for e in written_once(b["edges"], self.form):
            out.extend(pad + x for x in hint_lines(e))
            out.extend(self.each(lambda k, t: pad + e["src"] + " --> " + e["dst"] + " : " + self.label(e, k, t)))
        for e in written_once(b["end_edges"], self.form):
            out.extend([pad + e["src"] + " --> [*]"] if e["type"] == "END_EDGE" else
                       self.each(lambda k, t: pad + e["src"] + " --> [*] : " + self.label(e, k, t)))
        if b["syncs"]:
            out.append(pad + "note as " + note_name("syncs", scope))
            out.extend(x for s in b["syncs"]
                       for x in self.each(lambda k, t: pad + "sync " + t + s["channel"] + " : " + sync_dicts(s)))
            out.append(pad + "end note")
        for i, p in b["promotes"].items():
            if p["constrains"]:
                out.append(pad + "note bottom of " + i)
                out.extend(x for c in p["constrains"]
                           for x in self.each(lambda k, t: pad + "constrain " + t + constrain_text(c, k)))
                out.append(pad + "end note")
        return out

    def state(self, b, i, scope, depth):
        """The declaration of the state i of the diagram b, with the <<promote>> states in it."""
        if i in b["promotes"]:
            return self.promote(b["promotes"][i], i, scope, depth)
        s, pad = b["states"][i], "  " * depth
        children = [j for j, t in b["states"].items() if t["parent"] == i]
        out = [pad + 'state "' + s["name"] + '" as ' + i + (" {" if children else "")]
        out.extend(x for j in children for x in self.state(b, j, scope, depth + 1))
        if children:
            out.append(pad + "}")
        out.extend(x for v in s["vars"] for x in self.each(lambda k, p: pad + i + " : " + p + v["name"] + " ; " + type_text(v["type"], k)))
        return out

    def promote(self, p, i, scope, depth):
        """The <<promote>> state i of the promote p, with the local diagram its body holds, and its parameters."""
        pad, local = "  " * depth, local_of(p)
        head = pad + 'state "' + p["dict"] + '" as ' + i + " <<promote>>"
        out = [head] if local is None else [head + " {"] + self.body(local, scope + [i], depth + 1) + [pad + "}"]
        out.extend(self.each(lambda k, t: pad + i + " : " + t + " ; ".join(p[f][k] if f not in TYPED else type_text(p[f], k) for f in PARAMS)))
        return out


def start_line(m):
    """The first line of the diagram of the IR m, with its name as the title."""
    return "@startuml" + (" " + m["name"] if "name" in m else "")


def write(m):
    """The diagram of m; WriteError when the diagram syntax cannot express m."""
    why = refusal(m)
    if why is not None:
        raise WriteError(why)
    w = Writer(m["langs"])
    return "\n".join([start_line(m), "' CSDF-LANG " + " ".join(m["langs"])] + w.body(m, [], 0) + ["@enduml"]) + "\n"


def refuse_reserved(name):
    """ReadError when name, of an event, a channel or a dictionary, is reserved."""
    if name in RESERVED_NAMES:
        raise ReadError(f"an event, a channel or a dictionary named {name} (condition 1 of the syntax of SYNTAX_ja.md)")


def event_of(texts):
    """The event of the texts of an edge's event, one per representation."""
    if texts[0] == "tau":
        return {"type": "TAU", "original": None}
    if all(t.startswith("tau(") and t.endswith(")") for t in texts):
        return {"type": "TAU", "original": visible_event_of([t[len("tau("):-1] for t in texts])}
    return visible_event_of(texts)


def visible_event_of(texts):
    """The event of the texts, one per representation, of an edge's event that is neither tau nor tau( )."""
    m = re.fullmatch(r"(\w+)([.?!])(.*)", texts[0])
    refuse_reserved(texts[0] if m is None else m.group(1))
    if m is None:
        return {"type": "EVENT", "name": texts[0]}
    values = [re.fullmatch(r"\w+[.?!](.*)", t).group(1) for t in texts]
    key = {".": ("CHAN", "literal"), "?": ("RECV", "free_ident"), "!": ("SEND", "expr")}[m.group(2)]
    return {"type": key[0], "name": m.group(1), key[1]: values}


def read(text):
    """The IR JSON of a diagram the writer writes, of the representations its CSDF-LANG declares. ReadError when the
    diagram declares none."""
    lines = text.splitlines()
    if len(lines) < 2 or not lines[1].startswith("' CSDF-LANG "):
        raise ReadError("a diagram that declares no CSDF-LANG: it declares its representations on the line after @startuml")
    title = lines[0][len("@startuml"):].strip()
    if title and not identifier(title):
        raise ReadError("a title that is no name of SYNTAX_ja.md")
    langs = lines[1].split()[2:]
    r = Reader(unignored([x.strip() for x in lines[2:-1]]), langs, PREFIX)
    b = r.body([])
    if not b["start_edge"]["post"]:
        b["start_edge"]["post"] = [""] * len(langs)  # the post a start edge without a label omits
    m = {"version": VERSION, **({"name": title} if title else {}), "langs": langs, **b, "raw": text}
    for x in sorted(set().union(*(event_names(x) | other_names(x) for x in irs(m)))):
        if not identifier(x):
            raise ReadError(x + " is no name of SYNTAX_ja.md")
    return m


def typed(b):
    """The diagram b read, with each type of its declarations, read as its texts, turned into its IR type."""
    for c in b["channels"].values():
        c["field_type"] = read_type(c["field_type"]["name"])
    for v in (v for s in b["states"].values() for v in s["vars"]):
        v["type"] = read_type(v["type"])
    for p in b["promotes"].values():
        p.update({f: read_type(p[f]) for f in TYPED})
    return b


def unignored(lines):
    """The lines, but the blank ones, outside the ignore regions (SYNTAX_ja.md's ignoreRegion): a region closes at the first
    CSDF-IGNORE-END after its CSDF-IGNORE-BEGIN. ReadError when a region is not closed."""
    out, inside = [], False
    for line in lines:
        if not inside and line == "' CSDF-IGNORE-BEGIN":
            inside = True
        elif inside and line == "' CSDF-IGNORE-END":
            inside = False
        elif line and not inside:
            out.append(line)
    if inside:
        raise ReadError("an ignore region without CSDF-IGNORE-END")
    return out


class Reader:
    """The declarations of the lines of a diagram of the representations langs, whose labels have the prefix tag."""

    def __init__(self, lines, langs, tag):
        self.lines, self.langs, self.tag, self.at = lines, langs, tag, 0

    def full(self, texts):
        """Whether texts has a text of each representation."""
        return len(texts) == len(self.langs)

    def defines(self, g, done):
        """Checks that the line matched by g defines the representation after the done definitions of its
        declaration."""
        why = out_of_order(self.langs, g.group("lang"), len(done))
        if why is not None:
            raise ReadError(why)

    def body(self, scope):
        """The diagram whose declarations come next, in the promote states scope: the model of the diagram at the top
        (scope []), else the local diagram of the last promote state of scope, up to the } that closes that state.
        ReadError when the diagram has no start edge."""
        b = {"states": {}, "channels": {}, "edges": [], "end_edges": [], "promotes": {}, "syncs": []}
        b.update({"start_edges": []} if scope else {"start_edge": None})
        parents, hints, labels, tag, target = [None], {"reads": None, "writes": None}, {}, self.tag, None
        sync_defs = []  # the definitions of the sync declaration not yet complete
        while self.at < len(self.lines):
            line = self.lines[self.at]
            self.at += 1
            if line == "}" and len(parents) == 1:
                break
            if line == "}":
                parents.pop()
            elif line.startswith("state "):
                name, i, promote, block = fullmatch(r'state "(.*)" as (\w+)( <<promote>>)?( \{)?', line).groups()
                why = nested(parents[-1], promote)
                if why is not None:
                    raise ReadError(why)
                b["states"][i] = {"name": name, "parent": parents[-1], "vars": []}
                if promote:
                    refuse_reserved(name)
                    b["promotes"][i] = {"parent": parents[-1], "dict": name, "id_param": [], "id_type": [],
                                        "item_type": [], "ir": self.body(scope + [i]) if block else None,
                                        "constrains": []}
                elif block:
                    parents.append(i)
            elif line.startswith("note ") or line == "end note":
                g = re.fullmatch(r"note bottom of (\w+)", line)
                target = g.group(1) if g else None
            elif line.startswith("channel "):
                g = fullmatch(r"channel " + tag + r"(\w+) : (.*)", line)
                refuse_reserved(g.group(2))
                ch = b["channels"].setdefault(g.group(2), {"name": g.group(2), "field_type": {"type": "NAME", "name": []}})
                self.defines(g, ch["field_type"]["name"])
                ch["field_type"]["name"].append(g.group(3))
            elif line.startswith("sync "):
                g = fullmatch(r"sync " + tag + r"(\w+) : (.*)", line)
                sync = {"channel": g.group(2), "dicts": g.group(3).split(", ")}
                self.defines(g, sync_defs)
                why = unlike(sync_defs, sync)
                if why is not None:
                    raise ReadError(why)
                sync_defs.append(sync)
                if self.full(sync_defs):
                    b["syncs"].append(sync_defs[0])
                    sync_defs = []
            elif line.startswith("constrain "):
                g = fullmatch(r"constrain " + tag + r"(.*?) ; (.*)", line)
                event, guard = g.group(2), g.group(3)
                if target not in b["promotes"]:
                    raise ReadError("a constrain on %s, no <<promote>> state of the diagram (condition 11 of the semantic "
                                    "analysis of SYNTAX_ja.md)" % target)
                cs = b["promotes"][target]["constrains"]
                if not cs or self.full(cs[-1]["guard"]):
                    cs.append(constrain_of(event))
                self.defines(g, cs[-1]["guard"])
                if "arg" in cs[-1]:
                    cs[-1]["arg"].append(re.fullmatch(r"\w+[.?!](.*)", event).group(1))
                cs[-1]["guard"].append(guard)
            elif re.match(r"' CSDF-LANG( |$)", line):
                raise ReadError("CSDF-LANG in the body of a diagram: it is written only as the representations line")
            elif line.startswith("' CSDF-HINT-"):
                g = line.split()
                hints[g[1][len("CSDF-HINT-"):].lower()] = g[2:]
            elif " --> " in line:
                g = fullmatch(r"(\S+) --> (\S+)(?: : " + tag + r"(.*))?", line)
                src, dst = g.group(1), g.group(2)
                if g.group(4) is None:
                    add_edge(b, scope, src, dst, [], hints)
                    continue
                self.defines(g, labels.get((src, dst), []))
                labels.setdefault((src, dst), []).append(g.group(4))
                if self.full(labels[(src, dst)]):
                    add_edge(b, scope, src, dst, labels.pop((src, dst)), hints)
                    hints = {"reads": None, "writes": None}
            else:
                g = fullmatch(r"(\w+) : " + tag + r"(.*)", line)
                i, fields = g.group(1), g.group(3)
                if i in b["promotes"]:
                    self.defines(g, b["promotes"][i]["id_param"])
                    for f, v in zip(PARAMS, fields.split(" ; ", 2)):
                        b["promotes"][i][f].append(v)
                else:
                    v, t = fields.split(" ; ", 1)
                    vs = b["states"][i]["vars"]
                    if not any(x["name"] == v for x in vs):
                        vs.append({"name": v, "type": []})
                    var = next(x for x in vs if x["name"] == v)
                    self.defines(g, var["type"])
                    var["type"].append(t)
        if None in start_edges(b) or not start_edges(b):
            raise ReadError("a diagram without a start edge: the body of a diagram has one or more")
        why = undefined(b, len(self.langs), labels or sync_defs)
        if why is not None:
            raise ReadError(why)
        b = typed(b)
        for why in (undeclared(b), unsound(b)):
            if why is not None:
                raise ReadError(why)
        return hinted(b, len(self.langs))


def hinted(b, n):
    """The diagram b read, each of the n representations of its edges given the hints its declaration makes of the hints
    that hold of every edge."""
    for e in b["edges"]:
        src, dst = ([v["name"] for v in b["states"].get(e[k], {"vars": []})["vars"]] for k in ("src", "dst"))
        r, w = override((e["declared_hints"]["reads"], e["declared_hints"]["writes"]), every(src, dst))
        e["hints"] = [{"reads": r, "writes": w} for _ in range(n)]
    return b


def add_edge(b, scope, src, dst, labels, hints):
    """Adds to the diagram b in the promote states scope its edge from src to dst with the labels, one per
    representation."""
    name = {"type": "WRITTEN", "scope": scope, "src": src, "labels": labels, "dst": dst}
    at = ".".join(scope + [""])  # tells the IDs of the edges of one diagram from those of another
    if src == "[*]" and "start_edge" in b:
        b["start_edge"] = {"type": "START_EDGE", "id": "s0", "name": name, "dst": dst, "post": labels}
        return
    if dst == "[*]" and not labels:
        b["end_edges"].append({"type": "END_EDGE", "id": at + "t%d" % len(b["end_edges"]), "name": name, "src": src,
                               "pattern": {"type": "TICK"}})
        return
    fields = [(label.split(" ; ") + ["", ""])[:3] for label in labels]  # the omitted guard and post are empty
    event, guard = event_of([f[0] for f in fields]), [f[1] for f in fields]
    if src == "[*]":
        b["start_edges"].append({"type": "LOCAL_START_EDGE", "id": at + "ls%d" % len(b["start_edges"]), "name": name,
                                 "dst": dst, "pattern": event, "guard": guard, "post": [f[2] for f in fields]})
    elif dst == "[*]":
        b["end_edges"].append({"type": "LOCAL_END_EDGE", "id": at + "le%d" % len(b["end_edges"]), "name": name, "src": src,
                               "pattern": event, "guard": guard})
    else:
        b["edges"].append({"type": "EDGE", "id": at + "e%d" % len(b["edges"]), "name": name, "src": src, "dst": dst,
                           "pattern": event, "guard": guard, "post": [f[2] for f in fields], "declared_hints": hints})
