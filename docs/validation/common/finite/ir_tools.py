"""csdfirsort, csdfirevents, csdfirtranstable and csdfirdecorate (IR_COMMANDS_ja.md) over the IR JSON."""
import copy

from builtin_json import canonical, utf16
from csdf_text import Writer, event_text, refusal, start_line
from invariants import models, edges


def name(e):
    """The edge name of the edge e as the label function gives it: its RFC 8785 JSON text, compared by UTF-16 units."""
    return utf16(canonical(e["name"]))


def sort(m):
    """csdfirsort: the IR m with its declarations in the order IR_COMMANDS_ja.md#csdfirsort fixes."""
    m = copy.deepcopy(m)
    for b in models(m):
        for k in ("states", "promotes", "channels"):
            b[k] = dict(sorted(b[k].items(), key=lambda x: utf16(x[0])))
        b["edges"].sort(key=lambda e: (utf16(e["src"]), utf16(e["dst"]), name(e)))
        b["end_edges"].sort(key=lambda e: (utf16(e["src"]), name(e)))
        if "start_edges" in b:
            b["start_edges"].sort(key=lambda e: (utf16(e["dst"]), name(e)))
        b["syncs"].sort(key=lambda y: utf16(y["channel"]))
    return m


def pattern_name(ev):
    """INTERNAL_REPRESENTATION_ja.md's pattern_name of the event ev, or None."""
    return ev.get("name")


def names(m):
    """The names of the IR m: pattern_name of the event of each edge of its models."""
    return {x for b in models(m) for e in edges(b) if "pattern" in e for x in [pattern_name(e["pattern"])] if x is not None}


def events(ms, only_common=False):
    """csdfirevents: the lines it writes for the IRs ms."""
    sets = [names(m) for m in ms]
    chosen = set.intersection(*sets) if only_common else set.union(*sets)
    return sorted(chosen, key=utf16)


def transtable(m, k=0):
    """csdfirtranstable -lang-index k: the rows of the TSV, a row per declared state, a column per event pattern as the
    k-th representation writes it, and the column ✓ when the model has an end edge. A cell lists, a line per edge
    from the row's state of the column's pattern, its guard and its destination; nothing is evaluated.
    ValueError for an IR whose promotes are not empty."""
    if m["promotes"]:
        raise ValueError("Promotion before the transition table")
    cols = sorted({event_text(e["pattern"], k) for e in m["edges"]}, key=utf16)
    tick = ["✓"] if m["end_edges"] else []
    rows = [["state", "name"] + cols + tick]
    for i, st in m["states"].items():
        cells = []
        for c in cols:
            lines = []
            for e in m["edges"]:
                line = ("[" + e["guard"][k] + "] " if e["guard"][k] else "") + "→ " + e["dst"]
                if e["src"] == i and event_text(e["pattern"], k) == c and line not in lines:
                    lines.append(line)
            cells.append("\n".join(lines))
        cells += ["✓" if any(e["src"] == i for e in m["end_edges"]) else ""] if tick else []
        rows.append([i, st["name"]] + cells)
    return rows


HEADINGS = {"en": ("event: ", "if: ", "then: ", "keeps: "), "ja": ("イベント：", "条件：", "変化：", "保つ：")}


def terms(e):
    """The terms of the IST e: the operands of a conjunction or a conjoin, else e alone."""
    return list(e[1]) if e.tag in ("Conj", "Conjoin") else [e]


def recv_names(ev, k):
    """The receive variables of the event pattern ev in the representation k."""
    if ev["type"] == "TAU":
        return [] if ev["original"] is None else recv_names(ev["original"], k)
    return [ev["free_ident"][k]] if ev["type"] == "RECV" else []


class DecoratingWriter(Writer):
    """The writer of csdfirdecorate: each label is the lines of the event, the conjuncts of the guard and of the post
    and the variables kept, after their headings, joined by PlantUML's \\n."""

    def __init__(self, b, langs, k, parse, render, words):
        super().__init__(langs)
        self.b, self.k, self.parse, self.render, self.words = b, k, parse, render, words

    def each(self, f):
        """The line of the representation k alone, as csdfirswitch leaves it."""
        return [f(self.k, self.langs[self.k] + ": ")]

    def vars_of(self, i):
        return [] if i is None else [v["name"] for v in self.b["states"][i]["vars"]]

    def lines(self, e, k):
        pre, post = self.vars_of(e.get("src")), self.vars_of(e.get("dst"))
        prm = recv_names(e["pattern"], k) if "pattern" in e else []
        out = [self.words[0] + event_text(e["pattern"], k)] if "pattern" in e else []
        if "guard" in e:
            out += [self.words[1] + self.render(g) for g in terms(self.parse(e["guard"][k], pre, (), prm))]
        if "post" in e:
            ts = terms(self.parse(e["post"][k], pre, post, prm))
            out += [self.words[2] + self.render(g) for g in ts if g.tag != "KeepVars"]
            kept = [g[1] for g in ts if g.tag == "KeepVars"]
            out += [self.words[3] + ", ".join(kept)] if kept else []
        return "\\n".join(out)

    def label(self, e, k, prefix):
        return self.lines(e, k)

    def start_label(self, s, k, prefix):
        return self.lines(s, k)


def decorate(m, k=0, lang="en", parse=None, render=None):
    """csdfirdecorate -lang-index k -lang lang with the glue parse and render of the k-th representation: the diagram
    csdfir -out-format csdf writes of the k-th representation of m, each label made the decorated lines.
    ValueError for an IR whose promotes are not empty, an unknown lang, an index out of the representations, or an
    IR the diagram syntax cannot write but for its semicolons."""
    if m["promotes"]:
        raise ValueError("Promotion before decorating")
    if lang not in HEADINGS:
        raise ValueError("an unknown lang")
    if not 0 <= k < len(m["langs"]):
        raise ValueError("the index is out of the representations")
    why = refusal(m, semicolons=False)
    if why is not None:
        raise ValueError(why)
    w = DecoratingWriter(m, m["langs"], k, parse, render, HEADINGS[lang])
    return "\n".join([start_line(m), "' CSDF-LANG " + m["langs"][k]] + w.body(m, [], 0) + ["@enduml"]) + "\n"
