"""The natural-language glue's render and parse of an IST (NATURAL_LANGUAGE_ja.md), in Japanese.
The phrases are this module's own; the brackets [| |] and the conjunction word are what the specification fixes."""
import re

from ir import C, empty_text

ATOM = ("[|", "|]")
CONJUNCTION = " かつ "


def enclosed(pair, s):
    return pair[0] + s + pair[1]


def atom(e):
    """Whether render encloses e, an operand of the top-level conjunction, in [| |]: every operand is enclosed."""
    return True


def render(e):
    """The rendering of e: each operand of the top-level conjunction in [| |], everything else without brackets."""
    if e.tag == "Conj" and e[1]:
        return CONJUNCTION.join(enclosed(ATOM, plain(g)) if atom(g) else plain(g) for g in e[1])
    return plain(e)


def plain(e):
    """The rendering of e without brackets."""
    t = e.tag
    if t in ("ChanParam", "PreVar", "PostVar"):
        return e[2][1] if e[2].tag == "Some" else "$" + e[1] + ("'" if t == "PostVar" else "")
    if t == "Opaque":
        return "".join(p[1] if p.tag == "Text" else plain(p[1]) for p in e[1])
    if t == "Conj":
        return CONJUNCTION.join(plain(g) for g in e[1])
    return phrase(e)


def name(n):
    return n


def phrase(e):
    """The Japanese phrase of a node the tools generate."""
    r = plain

    t = e.tag
    if t == "Member":
        return r(e[1]) + " の" + name(e[2])
    if t == "Subscript":
        return r(e[1]) + " の " + r(e[2]) + " 番目"
    if t in ("Fst", "Snd"):
        return r(e[1]) + " の" + ("1" if t == "Fst" else "2") + "つ目"
    if t == "Tuple":
        return r(e[1]) + " と " + r(e[2]) + " の組"
    if t == "AtLocal":
        return r(e[1]) + " の " + r(e[2]) + " 番目は" + name(e[3]) + "の状態にある"
    if t == "Equal":
        return r(e[1]) + " は " + r(e[2]) + " に等しい"
    if t == "Implies":
        return r(e[1]) + " ならば " + r(e[2])
    if t == "Absent":
        return r(e[1]) + " に " + r(e[2]) + " 番目はない"
    if t == "Conjoin":
        return "、".join(r(p) for p in e[1]) + " がともに成り立つ"
    if t == "RenameVars":
        return r(e[1]) + " の" + "、".join(name(a) + "を" + name(b) for a, b in e[2]) + "と読み替えたもの"
    if t == "Keep":
        return name(e[1]) + "を変えない"
    if t == "Put":
        return name(e[1]) + "の " + r(e[4]) + " 番目が" + name(e[5]) + "に移り、" + r(e[6])
    if t == "Remove":
        return name(e[1]) + "から " + r(e[4]) + " 番目を除く"
    raise ValueError(t)


def parse(text, pre=(), post=(), prm=()):
    """The conjunction of two or more texts in [| |] joined by the conjunction word, or else one opaque of text."""
    if text == "":
        return empty_text(pre, post)
    texts = atoms(text)
    if texts is not None and len(texts) >= 2:
        return C("Conj", [opaque(s, pre, post, prm) for s in texts])
    return opaque(text, pre, post, prm)


def atoms(text):
    """The texts in [| |] that text joins by the conjunction word, or None when text is not of that shape."""
    out, i = [], 0
    while True:
        j = closing(text, i)
        if j is None:
            return None
        out.append(text[i + len(ATOM[0]):j - len(ATOM[1])])
        if j == len(text):
            return out
        if not text.startswith(CONJUNCTION, j):
            return None
        i = j + len(CONJUNCTION)


def closing(text, i):
    """The end of the [| at i and of the |] that matches it, or None when no [| is at i or none matches it."""
    if not text.startswith(ATOM[0], i):
        return None
    depth = 0
    while i < len(text):
        if text.startswith(ATOM[0], i):
            depth, i = depth + 1, i + len(ATOM[0])
        elif text.startswith(ATOM[1], i):
            depth, i = depth - 1, i + len(ATOM[1])
            if depth == 0:
                return i
        else:
            i += 1
    return None


def opaque(text, pre, post, prm):
    """The opaque of text, whose identifiers $x (a pre-state variable or a channel parameter) and $x' (a post-state
    variable) in pre, post or prm are Idents, each with the spelling it read as its notation."""
    parts, last = [], 0

    def text_part(s):
        if parts and parts[-1].tag == "Text":
            parts[-1] = C("Text", parts[-1][1] + s)
        elif s:
            parts.append(C("Text", s))

    for m in re.finditer(r"\$(\w+)('?)", text):
        text_part(text[last:m.start()])
        x, prime = m.group(1), m.group(2)
        if prime and x in post:
            parts.append(C("Sub", C("PostVar", x, C("Some", m.group(0)))))
        elif not prime and x in prm:
            parts.append(C("Sub", C("ChanParam", x, C("Some", m.group(0)))))
        elif not prime and x in pre:
            parts.append(C("Sub", C("PreVar", x, C("Some", m.group(0)))))
        else:
            text_part(m.group(0))
        last = m.end()
    text_part(text[last:])
    return C("Opaque", parts)
