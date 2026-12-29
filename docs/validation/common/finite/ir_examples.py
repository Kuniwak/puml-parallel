"""The examples of the operations of ir.py.

The isabelle examples are the inputs of ../../hide, ../../rename, ../../parallel, ../../promotion-single and
../../promotion-nested. `python3 ir_examples.py` writes their input.json and output.json (the output is the
operation of ir.py on the input) and ../infinite/IR_Ops_Generated_Examples.thy, in which the Isabelle build checks that the
Isabelle function of each operation gives the same output. test_ir_ops.py checks that the files are current.
The output is what ir.py returns, no evidence that ir.py is right: rewriting the files makes these checks pass however
wrong the operations are. What can fail on a wrong operation is the Isabelle check of the same output, the checks of
test_ir_ops.py against the models (compose.py, examples.py), and the expected values and counterexamples of
test_ir_ops.py, test_invariants.py and ../infinite/IR_Ops_Examples.thy.

The python examples have two representations: python (finite mode) and predicate (infinite mode, see glue.py).
test_ir_ops.py runs them as finite-mode models against compose.py and examples.py, and checks D4 on them.
"""
import json
import os
from dataclasses import replace

import ir
from ir import C, State, Edge, StartEdge, EndEdge, LocalStartEdge, LocalEndEdge, Local, Promote, IR
from glue import ir_json, isabelle_term, parse as ex

HERE = os.path.dirname(os.path.abspath(__file__))
VALIDATION = os.path.join(HERE, "..", "..")
THEORY = os.path.join(HERE, "..", "infinite", "IR_Ops_Generated_Examples.thy")

TRUE = ex("True")
TAU = C("Tau", C("None"))


def nat(name="nat"):
    return C("TyName", name)


def dictionary(key, item):
    """The type of the dictionary of a promote with the key type and the item type of these names."""
    return C("TyDict", nat(key), C("TyTuple", nat("state_id"), nat(item)))


def dn(scope, src, label, dst):
    return C("Written", scope, src, [label] if label else [], dst)


def edge(scope, src, dst, label, event, guard, post, writes=None):
    return Edge(dn(scope, src, label, dst), src, dst, event, guard, post, e_declared=(None, writes))


def model(states, channels, start, edges, ends, promotes=(), syncs=()):
    return ir.with_hints(IR(states, channels, start, edges, ends, list(promotes), list(syncs)))


def start(dst, post):
    return StartEdge(dn([], "[*]", "", dst), dst, post)


def end(src):
    return EndEdge(dn([], src, "", "[*]"), src)


# The isabelle examples.

def coin_box():
    v = [("n", nat())]
    g = lambda s: ex(s, pre=["n"], prm=["x"])
    p = lambda s: ex(s, pre=["n"], post=["n"], prm=["x"])
    return model([("idle", State("Idle", None, v)), ("done", State("Done", None, v))], [("coin", nat())],
                 start("idle", p("n' = 0")),
                 [edge([], "idle", "idle", "coin?x", C("Recv", "coin", "x"), g("0 < x \\<and> n + x <= 3"), p("n' = n + x")),
                  edge([], "idle", "done", "vend", C("EvName", "vend"), g("2 <= n"), p("n' = n - 2")),
                  edge([], "idle", "idle", "tau", TAU, g("n = 3"), p("n' = 0"))],
                 [end("done")])


def customer():
    return model([("c0", State("C0")), ("c1", State("C1")), ("c2", State("C2"))], [("coin", nat())], start("c0", TRUE),
                 [edge([], "c0", "c1", "coin!3", C("Chan", "coin", ex("3")), TRUE, TRUE),
                  edge([], "c1", "c2", "vend", C("EvName", "vend"), TRUE, TRUE)],
                 [end("c2")])


def receipts():
    sc = ["runningReceipts"]
    p = lambda s: ex(s, pre=["amount"], post=["amount"], prm=["v"])
    local = Local([("pending", State("Pending", None, [("amount", nat())])), ("accepted", State("Accepted", None, [("amount", nat())]))],
                  [("arrive", nat())],
                  [LocalStartEdge(dn(sc, "[*]", "arrive?v", "pending"), "pending", C("Recv", "arrive", "v"), p("0 < v"), p("amount' = v"))],
                  [edge(sc, "pending", "accepted", "accept", C("EvName", "accept"), TRUE, p("amount' = amount")),
                   edge(sc, "pending", "pending", "tau", TAU, p("100 < amount"), p("amount' = 100"))],
                  [LocalEndEdge(dn(sc, "accepted", "remove", "[*]"), "accepted", C("EvName", "remove"), TRUE)], [], [])
    rid = nat("ReceiptId")
    return model([("running", State("Running", None, [("receipts", dictionary("ReceiptId", "Receipt"))])),
                  ("runningReceipts", State("receipts", "running", []))], [],
                 start("running", ex("receipts' = Map.empty", post=["receipts"])), [], [],
                 [("runningReceipts", Promote("running", "receipts", "k", rid, nat("Receipt"), local,
                                              [(C("CBind", "arrive", "q"), ex("q mod 10 = 0", prm=["q"]))]))])


def shelves():
    box_sc, shelf_sc = ["openBoxes"], ["runningShelves"]
    box = Local([("stored", State("Stored", None, [("weight", nat())]))], [("store", nat())],
                [LocalStartEdge(dn(box_sc, "[*]", "store?w", "stored"), "stored", C("Recv", "store", "w"),
                                ex("0 < w", prm=["w"]), ex("weight' = w", post=["weight"], prm=["w"]))],
                [], [LocalEndEdge(dn(box_sc, "stored", "take", "[*]"), "stored", C("EvName", "take"), TRUE)], [], [])
    bid, sid = nat("BoxId"), nat("ShelfId")
    shelf = Local([("open", State("Open", None, [("boxes", dictionary("BoxId", "Box"))])), ("openBoxes", State("boxes", "open", []))],
                  [], [LocalStartEdge(dn(shelf_sc, "[*]", "install", "open"), "open", C("EvName", "install"), TRUE,
                                      ex("boxes' = Map.empty", post=["boxes"]))],
                  [], [LocalEndEdge(dn(shelf_sc, "open", "retire", "[*]"), "open", C("EvName", "retire"),
                                    ex("boxes = Map.empty", pre=["boxes"]))],
                  [("openBoxes", Promote("open", "boxes", "b", bid, nat("Box"), box, []))], [])
    return model([("running", State("Running", None, [("shelves", dictionary("ShelfId", "Shelf"))])),
                  ("runningShelves", State("shelves", "running", []))], [],
                 start("running", ex("shelves' = Map.empty", post=["shelves"])), [], [],
                 [("runningShelves", Promote("running", "shelves", "s", sid, nat("Shelf"), shelf, []))])


def audits(scope):
    """The local diagram of an audit, made by accept and removed by remove, the events of a receipt, and marked by
    mark?t."""
    return Local([("checked", State("Checked", None, []))], [("mark", nat())],
                 [LocalStartEdge(dn(scope, "[*]", "accept", "checked"), "checked", C("EvName", "accept"), TRUE, TRUE)],
                 [edge(scope, "checked", "checked", "mark?t", C("Recv", "mark", "t"), TRUE, TRUE)],
                 [LocalEndEdge(dn(scope, "checked", "remove", "[*]"), "checked", C("EvName", "remove"), TRUE)], [], [])


def synced():
    """The receipts of ../../promotion-single and their audits, moved in one state, the audit of a key made and removed
    with its receipt by the syncs of accept and remove."""
    m = receipts()
    running = replace(m.ir_states[0][1], st_vars=m.ir_states[0][1].st_vars + [("audits", dictionary("AuditId", "Audit"))])
    return replace(m, ir_states=[("running", running), m.ir_states[1], ("runningAudits", State("audits", "running", []))],
                   ir_promotes=m.ir_promotes + [("runningAudits", Promote("running", "audits", "j", nat("AuditId"),
                                                                       nat("Audit"), audits(["runningAudits"])))],
                   ir_syncs=[(c, ["receipts", "audits"]) for c in ("accept", "remove")])


# The operation of each example of ../../: (directory, operation, the function of the operands, its Isabelle term over ms, its arguments for JSON, operands).
def cases():
    cb, cu = coin_box(), customer()
    hidden = ir.hide(["vend"], cb)[1]
    return [("hide", "hide", lambda ms: ir.hide(["vend"], *ms), "hide [''vend''] (hd ms)", {"hide": ["vend"]}, [cb]),
            ("rename", "rename", lambda ms: ir.rename([("coin", "money"), ("vend", "goods")], *ms),
             "rename [(''coin'', ''money''), (''vend'', ''goods'')] (hd ms)",
             {"map": [{"from": "coin", "to": "money"}, {"from": "vend", "to": "goods"}]}, [hidden]),
            ("parallel", "parallel", lambda ms: ir.parallel(["coin", "vend"], *ms), "parallel [''coin'', ''vend''] (ms ! 0) (ms ! 1)",
             {"sync": ["coin", "vend"]}, [cb, cu]),
            ("promotion-single", "promote", lambda ms: ir.promote_all(*ms), "promote_all (hd ms)", {}, [receipts()]),
            ("promotion-nested", "promote", lambda ms: ir.promote_all(*ms), "promote_all (hd ms)", {}, [shelves()])]


def files():
    """The path and the text of every generated file."""
    out, lemmas = {}, []
    for d, op, run, call, args, operands in cases():
        r = ir.with_field_types(run, operands)
        command = "with_field_types (\\<lambda>ms. %s) [%%s]" % call
        assert r.tag == "Ok", (d, r)
        inp = {"operation": op, **args}
        if len(operands) == 1:
            inp["operand"] = ir_json(operands[0])
        else:
            inp["operands"] = [ir_json(m) for m in operands]
        out[os.path.join(VALIDATION, d, "input.json")] = json.dumps(inp, ensure_ascii=False, indent=2) + "\n"
        out[os.path.join(VALIDATION, d, "output.json")] = json.dumps(ir_json(r[1]), ensure_ascii=False, indent=2) + "\n"
        if op == "promote":
            name = d.replace("-", "_")
            lemmas.append("(* ../../%s *)\n%s\nlemma %s: \"%s = Ok %s_output\"\n  by eval\n" % (
                d, "\n".join("definition %s :: ir where\n  \"%s = %s\"" % (n, n, isabelle_term(m))
                             for n, m in ((name, operands[0]), (name + "_output", r[1]))),
                name + "_promoted", command % name, name))
        else:
            lemmas.append("(* ../../%s *)\nlemma \"%s =\n  %s\"\n  by eval\n" % (
                d, command % ", ".join(isabelle_term(m) for m in operands), isabelle_term(r)))
        if d == "hide":
            lemmas.append("(* Counterexample: the model with nothing hidden is not the output. *)\nlemma \"%s \\<noteq>\n  %s\"\n"
                          "  by eval\n" % (command % isabelle_term(operands[0]), isabelle_term(ir.ok(operands[0]))))
    out[THEORY] = ("theory IR_Ops_Generated_Examples imports IR_Ops_Spec begin\n\n"
                   "(* Generated by ../finite/ir_examples.py: the Isabelle functions give the outputs that the functions of\n"
                   "   ../finite/ir.py give on the examples, whose JSON is in ../../hide, ../../rename, ../../parallel,\n"
                   "   ../../promotion-single and ../../promotion-nested. *)\n\n" + "\n".join(lemmas) + "\nend\n")
    return out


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
                 [("Grs", Promote("G", "rs", "k", nat("Key"), nat("Item"), local, []))])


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
                 [("Hqs", Promote("H", "qs", "j", nat("Key"), nat("Seen"), local, []))])


def shelves_py():
    """shelves as a python diagram: the dictionary shelves of G, whose shelf holds the dictionary boxes (nested Promotion).
    A shelf is installed and retired when it holds no box; a box stores the weight w it receives and is taken."""
    box_sc, shelf_sc = ["Gshelves", "openBoxes"], ["Gshelves"]
    box = Local([("stored", State("stored", None, [("weight", nat())]))], [("store", nat())],
                [LocalStartEdge(dn(box_sc, "[*]", "store?w", "stored"), "stored", C("Recv", "store", "w"),
                                ex("w > 0", prm=["w"]), ex('[{"weight": w}]', post=["weight"], prm=["w"]))],
                [], [LocalEndEdge(dn(box_sc, "stored", "take", "[*]"), "stored", C("EvName", "take"), TRUE)], [], [])
    shelf = Local([("open", State("open", None, [("boxes", nat("dict"))])), ("openBoxes", State("boxes", "open", []))], [],
                  [LocalStartEdge(dn(shelf_sc, "[*]", "install", "open"), "open", C("EvName", "install"), TRUE,
                                  ex('[{"boxes": fdict()}]', post=["boxes"]))],
                  [], [LocalEndEdge(dn(shelf_sc, "open", "retire", "[*]"), "open", C("EvName", "retire"),
                                    ex("len(boxes) == 0", pre=["boxes"]))],
                  [("openBoxes", Promote("open", "boxes", "b", nat("BoxId"), nat("Box"), box, []))], [])
    return model([("G", State("G", None, [("shelves", nat("dict"))])), ("Gshelves", State("shelves", "G", []))], [],
                 start("G", ex('[{"shelves": fdict()}]', post=["shelves"])), [], [],
                 [("Gshelves", Promote("G", "shelves", "s", nat("ShelfId"), nat("Shelf"), shelf, []))])


def tally_py():
    """A diagram whose edges declare their hints: coin?x adds x to n and keeps t, reading and writing n; reset sets n
    and t to 0, reading nothing and declaring no writes, so that it writes every variable of its destination."""
    p = lambda s: ex(s, pre=["n", "t"], post=["n", "t"], prm=["x"])
    return model([("T", State("T", None, [("n", nat()), ("t", nat())]))], [("coin", nat())], start("T", p('[{"n": 0, "t": 0}]')),
                 [Edge(dn([], "T", "coin?x", "T"), "T", "T", C("Recv", "coin", "x"), TRUE, p('[{"n": n + x, "t": t}]'), e_declared=(["n"], ["n"])),
                  Edge(dn([], "T", "reset", "T"), "T", "T", C("EvName", "reset"), TRUE, p('[{"n": 0, "t": 0}]'), e_declared=([], None))], [])


def meter_py():
    """A diagram that sends 3 on coin and sets m to 3, reading nothing and declaring no writes."""
    p = lambda s: ex(s, pre=["m"], post=["m"])
    return model([("M", State("M", None, [("m", nat())]))], [("coin", nat())], start("M", p('[{"m": 0}]')),
                 [Edge(dn([], "M", "coin!3", "M"), "M", "M", C("Chan", "coin", ex("3")), TRUE, p('[{"m": 3}]'), e_declared=([], None))], [])


def two_blocks():
    """The receipts moved in two states, running and paused, whose block has no body."""
    m = receipts()
    paused = [("paused", State("Paused", None, [("receipts", dictionary("ReceiptId", "Receipt"))])),
              ("pausedReceipts", State("receipts", "paused", []))]
    return replace(m, ir_states=m.ir_states + paused,
                   ir_promotes=m.ir_promotes + [("pausedReceipts", Promote("paused", "receipts", "k", nat("ReceiptId"),
                                                                        nat("Receipt")))])


def constrained():
    """The receipts of two_blocks with a constrain of each form on the block in paused: on the event accept, on
    tau, on every value q of report and on the literal 7 of report."""
    m = two_blocks()
    (i, p), (j, q) = m.ir_promotes
    local = replace(p.p_ir, l_channels=p.p_ir.l_channels + [("report", nat())],
                    l_edges=p.p_ir.l_edges + [edge(["runningReceipts"], "accepted", "accepted", "report!amount",
                                                      C("Send", "report", ex("amount", pre=["amount"])), TRUE, TRUE)])
    cs = [(C("CEvent", "accept"), ex("True")), (C("CTau"), ex("True")), (C("CBind", "report", "q"), ex("q > 0", prm=["q"])),
          (C("CLit", "report", ex("7")), ex("True"))]
    return ir.with_hints(replace(m, ir_promotes=[(i, replace(p, p_ir=local)), (j, replace(q, p_constrains=cs))]))


def enclosed(m):
    """The diagram m as the local diagram of the dictionary areas, an area made by open and removed by close."""
    s = m.ir_start
    local = Local(m.ir_states, m.ir_channels, [LocalStartEdge(s.s_name, s.s_dst, C("EvName", "open"), TRUE, s.s_post)],
                  m.ir_edges, [LocalEndEdge(t.t_name, t.t_src, C("EvName", "close"), TRUE) for t in m.ir_ends],
                  m.ir_promotes, m.ir_syncs)
    states = [("site", State("Site", None, [("areas", dictionary("AreaId", "Area"))])),
              ("siteAreas", State("areas", "site", []))]
    return model(states, [], start("site", ex("areas' = Map.empty", post=["areas"])), [], [],
                 [("siteAreas", Promote("site", "areas", "a", nat("AreaId"), nat("Area"), local))])


def promoting():
    """The IRs of diagrams with promotes: one with a constrain (../../promotion-single), nested ones
    (../../promotion-nested), two dictionaries synced, a dictionary moved in two states, and syncs and a constrain in a
    local diagram."""
    return [receipts(), shelves(), synced(), two_blocks(), constrained(), enclosed(synced())]


if __name__ == "__main__":
    for path, text in files().items():
        with open(path, "w", encoding="utf-8") as f:
            f.write(text)
        print(os.path.relpath(path, HERE))
