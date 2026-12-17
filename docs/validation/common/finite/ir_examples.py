"""The examples of the operations of ir.py.

The python examples have two representations: python (finite mode) and predicate (infinite mode, see glue.py).
test_ir_ops.py runs them as finite-mode models against compose.py and examples.py, and checks D4 on them.
"""
import re

from ir import C, State, Edge, StartEdge, EndEdge, LocalStartEdge, LocalEndEdge, Local, Promote, Model

TRUE = C("Opaque", [C("Text", "True")])
TAU = C("Tau", C("None"))


def ex(text, pre=(), post=(), prm=()):
    """The opaque IST of text: an identifier in pre, post (written with a prime) or prm is an Ident; a string
    literal in double quotes stays text."""
    parts = []

    def text_part(s):
        if parts and parts[-1].tag == "Text":
            parts[-1] = C("Text", parts[-1][1] + s)
        elif s:
            parts.append(C("Text", s))

    last = 0
    for m in re.finditer(r'"[^"]*"|([A-Za-z_][A-Za-z0-9_]*)(\'?)', text):
        text_part(text[last:m.start()])
        name, prime = m.group(1), m.group(2)
        if name is not None and prime and name in post:
            parts.append(C("Sub", C("PostVar", name, name)))
        elif name is not None and not prime and name in prm:
            parts.append(C("Sub", C("ChanParam", name, name)))
        elif name is not None and not prime and name in pre:
            parts.append(C("Sub", C("PreVar", name, name)))
        else:
            text_part(m.group(0))
        last = m.end()
    text_part(text[last:])
    return C("Opaque", parts)


def nat(name="nat"):
    return C("TyName", name)


def dn(scope, src, label, dst):
    return C("Drawn", scope, src, [label] if label else [], dst)


def edge(scope, src, dst, label, event, guard, post, writes=None):
    return Edge(dn(scope, src, label, dst), src, dst, event, guard, post, None, writes)


def model(states, channels, start, edges, ends, promotes=(), syncs=()):
    return Model(states, channels, start, edges, ends, list(promotes), list(syncs))


def start(dst, post):
    return StartEdge(dn([], "[*]", "", dst), dst, post)


def end(src):
    return EndEdge(dn([], src, "", "[*]"), src)


# The python examples. pred chooses the predicate representation instead of the python one.

def _post(pred, fin, prd, pre=(), post=(), prm=()):
    return ex(prd if pred else fin, pre=pre, post=post, prm=prm)


def coin_box_py(pred=False):
    v = [("n", nat())]
    g = lambda s: ex(s, pre=["n"], prm=["x"])
    p = lambda fin, prd: _post(pred, fin, prd, pre=["n"], post=["n"], prm=["x"])
    return model([("Idle", State("Idle", None, v)), ("Done", State("Done", None, v))], [("coin", nat())],
                 start("Idle", p('[{"n": 0}]', "n' == 0")),
                 [edge([], "Idle", "Idle", "coin?x", C("Recv", "coin", "x"), C("Conj", [g("x > 0"), g("n + x <= 3")]),
                       p('[{"n": n + x}]', "n' == n + x")),
                  edge([], "Idle", "Done", "vend", C("EvName", "vend"), g("n >= 2"), p('[{"n": n - 2}]', "n' == n - 2")),
                  edge([], "Idle", "Idle", "tau", TAU, g("n == 3"), p('[{"n": 0}]', "n' == 0"))],
                 [end("Done")])


def customer_py(pred=False):
    t = _post(pred, "[{}]", "True")
    return model([("C0", State("C0")), ("C1", State("C1")), ("C2", State("C2"))], [("coin", nat())], start("C0", t),
                 [edge([], "C0", "C1", "coin!3", C("Chan", "coin", ex("3")), TRUE, t),
                  edge([], "C1", "C2", "vend", C("EvName", "vend"), TRUE, t)],
                 [end("C2")])


def payer_py(pred=False):
    """A customer that sends its state variable m, by the send form (c, "!")."""
    v = [("m", nat())]
    p = lambda fin, prd: _post(pred, fin, prd, pre=["m"], post=["m"])
    return model([("P0", State("P0", None, v)), ("P1", State("P1", None, v)), ("P2", State("P2", None, v))], [("coin", nat())],
                 start("P0", p('[{"m": 3}]', "m' == 3")),
                 [edge([], "P0", "P1", "coin!m", C("Send", "coin", ex("m", pre=["m"])), TRUE, p('[{"m": m}]', "m' == m")),
                  edge([], "P1", "P2", "vend", C("EvName", "vend"), TRUE, p('[{"m": m}]', "m' == m"))],
                 [end("P2")])


def receipts_py(pred=False, total=False):
    """examples.receipts as a diagram: [*] --arrive?v--> pending --accept!n--> accepted --tau--> [*], promoted into rs of G.
    With total, G also has a state variable total that no edge of the dictionary changes."""
    sc = ["Grs"]
    p = lambda fin, prd: _post(pred, fin, prd, pre=["n"], post=["n"], prm=["v"])
    local = Local([("pending", State("pending", None, [("n", nat())])), ("accepted", State("accepted", None, [("n", nat())]))],
                  [("arrive", nat()), ("accept", nat())],
                  [LocalStartEdge(dn(sc, "[*]", "arrive?v", "pending"), "pending", C("Recv", "arrive", "v"), TRUE,
                                  p('[{"n": v}]', "n' == v"))],
                  [edge(sc, "pending", "accepted", "accept!n", C("Send", "accept", ex("n", pre=["n"])), TRUE, p('[{"n": n}]', "n' == n"))],
                  [LocalEndEdge(dn(sc, "accepted", "tau", "[*]"), "accepted", TAU, TRUE)], [], [])
    vs = [("rs", nat("dict"))] + ([("total", nat())] if total else [])
    init = _post(pred, '[{"rs": fdict()' + (', "total": 0' if total else "") + '}]',
                 "rs' == fdict()" + (" and total' == 0" if total else ""), post=["rs", "total"])
    return model([("G", State("G", None, vs)), ("Grs", State("rs", "G", []))], [], start("G", init), [], [],
                 [("Grs", Promote("G", "rs", "k", nat("Key"), local, []))])


def listener_py(pred=False):
    """A diagram that receives on accept what an instance sends: the key and the value."""
    return model([("L", State("L", None, [("got", nat())]))], [], start("L", _post(pred, '[{"got": None}]', "got' == None", post=["got"])),
                 [edge([], "L", "L", "accept?w", C("Recv", "accept", "w"), TRUE,
                       _post(pred, '[{"got": w}]', "got' == w", post=["got"], prm=["w"]))], [])


def auditor_py(pred=False):
    """A Promotion whose instance is made when the instance of the same key of receipts_py is accepted."""
    sc = ["Hqs"]
    local = Local([("seen", State("seen", None, [("w", nat())]))], [("accept", nat())],
                  [LocalStartEdge(dn(sc, "[*]", "accept?u", "seen"), "seen", C("Recv", "accept", "u"), TRUE,
                                  _post(pred, '[{"w": u}]', "w' == u", post=["w"], prm=["u"]))], [], [], [], [])
    return model([("H", State("H", None, [("qs", nat("dict"))])), ("Hqs", State("qs", "H", []))], [],
                 start("H", _post(pred, '[{"qs": fdict()}]', "qs' == fdict()", post=["qs"])), [], [],
                 [("Hqs", Promote("H", "qs", "j", nat("Key"), local, []))])

