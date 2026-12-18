"""csdfirsort, csdfirevents and csdfirtranstable (IR_COMMANDS_ja.md) over the IR JSON."""
import copy

from builtin_json import canonical, utf16
from csdf_text import event_text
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
    if ev["type"] == "INST":
        return pattern_name(ev["pattern"])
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
