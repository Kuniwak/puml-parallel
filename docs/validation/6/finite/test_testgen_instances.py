"""Planning by instances on models whose guards and posts are evaluated."""
import os
import random
import subprocess
import sys
import unittest
from collections import Counter
from dataclasses import replace

import testgen
import testgen_instances as t

import ir
from glue import interpret, parse as ex
from ir import C, Edge, Local, LocalEndEdge, LocalStartEdge, Promote, State
from ir_examples import TAU, TRUE, dn, edge, model, nat, receipts_py, start

DEFS = {"DAY": {1: "mon", 2: "tue"}}  # the day a receipt of the number belongs to


def logged(constrain="DAY[v] == c"):
    """Receipts and the tallies of the days: log takes a receipt and the tally of its day together. A tally may be fixed by
    a tau, after which it is reported with its total and gone."""
    rs, cs = ["Grs"], ["Gcs"]
    recv = lambda channel, x: C("Recv", channel, x)
    receipt = Local([("got", State("got", None, [("n", nat())])), ("logged", State("logged", None, []))], [("arrive", nat()), ("log", nat())],
                    [LocalStartEdge(dn(rs, "[*]", "arrive?v", "got"), "got", recv("arrive", "v"), ex("v > 0", prm=["v"]),
                                    ex('[{"n": v}]', post=["n"], prm=["v"]))],
                    [edge(rs, "got", "logged", "log!n", C("Send", "log", ex("n", pre=["n"])), TRUE, ex("[{}]"))],
                    [LocalEndEdge(dn(rs, "logged", "shelve", "[*]"), "logged", C("EvName", "shelve"), TRUE)], [], [])
    tally = Local([("open", State("open", None, [("total", nat())])), ("fixed", State("fixed", None, [("total", nat())]))],
                  [("log", nat()), ("report", nat())],
                  [LocalStartEdge(dn(cs, "[*]", "log?v", "open"), "open", recv("log", "v"), TRUE,
                                  ex('[{"total": v}]', post=["total"], prm=["v"]))],
                  [edge(cs, "open", "open", "log?v", recv("log", "v"), ex("total + v <= 3", pre=["total"], prm=["v"]),
                        ex('[{"total": total + v}]', pre=["total"], post=["total"], prm=["v"])),
                   edge(cs, "open", "fixed", "tau", TAU, TRUE, ex('[{"total": total}]', pre=["total"], post=["total"]))],
                  [LocalEndEdge(dn(cs, "fixed", "report!total", "[*]"), "fixed", C("Send", "report", ex("total", pre=["total"])), TRUE)], [], [])
    # The constrain reads the value v that both take, the key c of the tally and the key r of the receipt.
    cons = [(C("CBind", "log", "v"), ex(constrain, prm=["v", "c", "r"]))] if constrain else []
    return model([("G", State("G", None, [("rs", nat("dict")), ("cs", nat("dict"))])), ("Grs", State("rs", "G", [])), ("Gcs", State("cs", "G", []))],
                 [], start("G", ex('[{"rs": fdict(), "cs": fdict()}]', post=["rs", "cs"])), [], [],
                 [("Grs", Promote("G", "rs", "r", nat("Id"), nat("Receipt"), receipt, [])),
                  ("Gcs", Promote("G", "cs", "c", nat("Day"), nat("Tally"), tally, cons))], [("log", ["rs", "cs"])])


def valued():
    """big is taken with n = 2 alone, which the shortest way to b, by 0 first, does not give, and
    the edge never with none."""
    sc = ["Gd"]
    n = lambda text, **k: ex(text, post=["n"], **k)
    local = Local([(q, State(q, None, [("n", nat())])) for q in ("a", "b")], [("make", nat())],
                  [LocalStartEdge(dn(sc, "[*]", "make?v", "a"), "a", C("Recv", "make", "v"), TRUE, n('[{"n": v}]', prm=["v"]))],
                  [edge(sc, "a", "b", "go", C("EvName", "go"), TRUE, n('[{"n": n}]', pre=["n"])),
                   edge(sc, "b", "b", "big", C("EvName", "big"), ex("n == 2", pre=["n"]), n('[{"n": n}]', pre=["n"])),
                   edge(sc, "b", "b", "never", C("EvName", "never"), ex("n == 9", pre=["n"]), n('[{"n": n}]', pre=["n"]))], [], [], [])
    return model([("G", State("G", None, [("d", nat("dict"))])), ("Gd", State("d", "G", []))], [], start("G", n('[{"d": fdict()}]')), [], [],
                 [("Gd", Promote("G", "d", "k", nat("Id"), nat("D"), local, []))])


VALUED_INPUTS = {"make": [(1, v) for v in range(8)], "go": [1], "big": [1], "never": [1]}


def cancelling():
    """Items and the cancellations of them: cancel takes the set of the keys of the pending items, and keeps it. A
    cancellation of some item can be told; one of none can not."""
    items, cancels = ["Gitems"], ["Gcancels"]
    item = Local([("pending", State("pending", None, []))], [], [LocalStartEdge(dn(items, "[*]", "order", "pending"), "pending",
                 C("EvName", "order"), TRUE, ex("[{}]"))], [], [], [], [])
    cancel = Local([("kept", State("kept", None, [("of", nat("Ids"))]))], [("cancel", nat("Ids"))],
                   [LocalStartEdge(dn(cancels, "[*]", "cancel?v", "kept"), "kept", C("Recv", "cancel", "v"), TRUE,
                                   ex('[{"of": v}]', post=["of"], prm=["v"]))],
                   [edge(cancels, "kept", "kept", "tell", C("EvName", "tell"), ex("len(of) > 0", pre=["of"]),
                         ex('[{"of": of}]', pre=["of"], post=["of"]))], [], [], [])
    cons = [(C("CBind", "cancel", "v"), ex("v == frozenset(items)", pre=["items"], prm=["v"]))]
    return model([("G", State("G", None, [("items", nat("dict")), ("cancels", nat("dict"))])),
                  ("Gitems", State("items", "G", [])), ("Gcancels", State("cancels", "G", []))],
                 [], start("G", ex('[{"items": fdict(), "cancels": fdict()}]', post=["items", "cancels"])), [], [],
                 [("Gitems", Promote("G", "items", "i", nat("Id"), nat("Item"), item, [])),
                  ("Gcancels", Promote("G", "cancels", "c", nat("Id"), nat("Cancel"), cancel, cons))], [])


CANCELLING_INPUTS = {"order": [1, 2], "tell": [1], "cancel": [(1, frozenset(of)) for of in ((), (1,), (2,), (1, 2))]}


def audited():
    """cancelling with an edge of the whole diagram, where there is an item or a cancellation."""
    names = ["items", "cancels"]
    audit = edge([], "G", "G", "audit", C("EvName", "audit"), ex("len(items) > 0 or len(cancels) > 0", pre=names),
                 ex('[{"items": items, "cancels": cancels}]', pre=names, post=names))
    return replace(cancelling(), ir_edges=[replace(audit, e_reads=names, e_writes=[])])


def crowded():
    """Counters and tokens: a counter adds and closes at 3, by 1 alone where there is no token. The shortest way to 3 is to
    add 2, which needs a token."""
    counters, tokens = ["Gcounters"], ["Gtokens"]
    recv = lambda channel: C("Recv", channel, "v")
    counter = Local([("on", State("on", None, [("n", nat())]))], [("add", nat()), ("close", nat())],
                    [LocalStartEdge(dn(counters, "[*]", "open", "on"), "on", C("EvName", "open"), TRUE, ex('[{"n": 1}]', post=["n"]))],
                    [edge(counters, "on", "on", "add?v", recv("add"), ex("n + v <= 3", pre=["n"], prm=["v"]),
                          ex('[{"n": n + v}]', pre=["n"], post=["n"], prm=["v"]))],
                    [LocalEndEdge(dn(counters, "on", "close?v", "[*]"), "on", recv("close"), ex("n == 3", pre=["n"]))], [], [])
    token = Local([("there", State("there", None, []))], [], [LocalStartEdge(dn(tokens, "[*]", "put", "there"), "there",
                  C("EvName", "put"), TRUE, ex("[{}]"))], [], [], [], [])
    cons = [(C("CBind", channel, "v"), ex("len(tokens) > 0 or v == 1", pre=["tokens"], prm=["v"])) for channel in ("add", "close")]
    return model([("G", State("G", None, [("counters", nat("dict")), ("tokens", nat("dict"))])),
                  ("Gcounters", State("counters", "G", [])), ("Gtokens", State("tokens", "G", []))],
                 [], start("G", ex('[{"counters": fdict(), "tokens": fdict()}]', post=["counters", "tokens"])), [], [],
                 [("Gcounters", Promote("G", "counters", "k", nat("Id"), nat("Counter"), counter, cons)),
                  ("Gtokens", Promote("G", "tokens", "t", nat("Id"), nat("Token"), token, []))], [])


CROWDED_INPUTS = {"open": [1], "put": [1], "add": [(1, 1), (1, 2)], "close": [(1, 1), (1, 2)]}


RECEIPTS_INPUTS = {"arrive": [(k, v) for k in (1, 2) for v in (10, 20)], "accept": [(k, v) for k in (1, 2) for v in (10, 20)], "rs": [1, 2]}


LOGGED_INPUTS = {"arrive": [(r, v) for r in (1, 2) for v in (0, 1, 2)], "shelve": [1, 2], "cs": ["mon", "tue"],
                 "log": [(r, (c, v)) for r in (1, 2) for c in ("mon", "tue") for v in (1, 2)],
                 "report": [(c, v) for c in ("mon", "tue") for v in (1, 2, 3)]}


def run(planner, most=2000):
    while planner.events < most and planner.extend():
        pass
    return planner


def shown_along(planner):
    """The (edge, leaf) pairs that the evaluations at the places along the sequences show to decide a guard alone."""
    evaluations = set()
    for sequence in planner.sequences:
        g = planner.first
        for b in [None, *sequence]:
            g = g if b is None else planner.fire(g, b)[0]
            evaluations |= {(c, v) for c in range(len(planner.model.edges)) for s in g for v in planner.model.leaves(c, s).values()}
    return testgen.covered_leaves(planner.guard_tree, testgen.Record(evaluations=frozenset(evaluations)))


class InstancesTest(unittest.TestCase):
    def test_a_model_moves_as_the_interpreted_ir_does(self):
        whole = interpret(ir.promote_all(receipts_py())[1], RECEIPTS_INPUTS)
        x = testgen.explore(whole, 1000)
        planner = t.Planner(t.Instances(receipts_py(), RECEIPTS_INPUTS))
        self.assertEqual(planner.first, x.first)
        self.assertGreater(len(x.steps), 5)
        for place, steps in x.steps.items():
            self.assertEqual({b for c in planner.visible for b in planner._can(place, c)}, {f.event for f, _, _ in steps})
            for fire, after, _ in steps:
                self.assertEqual(planner.fire(place, fire.event)[0], after)

    def test_the_parts_and_the_keys_are_read_from_the_names_and_the_events(self):
        m = t.Instances(receipts_py(), RECEIPTS_INPUTS)
        self.assertEqual(m.parts, [(t.Part("rs", None, "pending", "arrive?v"),), (t.Part("rs", "pending", "accepted", "accept!n"),),
                                   (t.Part("rs", "accepted", None, "tau"),)])
        self.assertEqual((m.dicts, m.keys), (["rs"], {"rs": [1, 2]}))
        self.assertEqual(m.keys_of(1, ("accept", (2, 10))), (2,))

    def test_a_constrain_on_a_synced_event_allows_the_keys_its_guard_ties(self):
        def logs(m):
            planner = run(t.Planner(t.Instances(m, LOGGED_INPUTS, DEFS)))
            return {(b[1][0], b[1][1][0]) for q in planner.sequences for b in q if b[0] == "log"}
        self.assertEqual(logs(logged("DAY[r] == c")), {(1, "mon"), (2, "tue")})
        self.assertGreater(len(logs(logged(None))), 2)

    def test_the_leaves_of_a_guard_are_those_python_evaluates(self):
        m = t.Instances(receipts_py(), RECEIPTS_INPUTS)
        s = m.steps(0, m.init[0])[("arrive", (1, 10))][0]
        self.assertEqual(m.guards[1].texts, ["atlocal(rs, k[0], 'pending')", "True", "k[1] == rs[k[0]][1]['n']"])
        self.assertEqual(set(m.leaves(1, m.init[0]).values()), {(False, None, None)})  # n of no receipt
        self.assertEqual(m.leaves(1, s), {("accept", (1, 10)): (True, True, True), ("accept", (1, 20)): (True, True, False),
                                          ("accept", (2, 10)): (False, None, None), ("accept", (2, 20)): (False, None, None)})

    def test_an_instance_is_seen_and_put(self):
        m = t.Instances(receipts_py(), RECEIPTS_INPUTS)
        s = m.steps(0, m.init[0])[("arrive", (1, 10))][0]
        self.assertEqual((m.view(s, "rs", 1)[0], m.view(s, "rs", 2)), ("pending", None))
        self.assertEqual(m.put(s, "rs", 1, None), m.init[0])


class SampleTest(unittest.TestCase):
    def test_it_keeps_the_items_up_to_the_most_and_some_of_more(self):
        for added, kept in ((2, 2), (3, 3), (50, 3)):
            with self.subTest(added=added):
                sample = t.Sample(3, random.Random(0))
                for n in range(added):
                    sample.add(n)
                self.assertEqual((len(sample.items), len(set(sample.items)), set(sample.items) <= set(range(added))), (kept, kept, True))


class PlannerTest(unittest.TestCase):
    def test_every_edge_is_taken_but_those_in_never(self):
        for name, m, inputs, never in (("a way is searched with the values", valued(), VALUED_INPUTS, ["never"]),
                                       # tell needs a cancellation of some item, and cancel can be taken with no item too.
                                       ("an edge makes another instance of another surrounding", cancelling(), CANCELLING_INPUTS, [])):
            with self.subTest(name):
                planner = run(t.Planner(t.Instances(m, inputs)))
                self.assertEqual({i for i in planner.left if i[0] == "edge"}, set())
                self.assertEqual([planner.model.parts[c][0].name for c in sorted(planner.never)], never)

    def test_the_listing_tells_whether_a_limit_left_something_out(self):
        for around, never, cut in ((0, ["tell"], True), (4, [], False)):
            with self.subTest(around=around):
                planner = t.Planner(t.Instances(cancelling(), CANCELLING_INPUTS), around=around)
                self.assertEqual(([planner.model.parts[c][0].name for c in sorted(planner.never)], planner.cut), (never, cut))

    def test_all_edges_are_taken_and_every_sequence_can_be(self):
        planner = run(t.Planner(t.Instances(receipts_py(), RECEIPTS_INPUTS)))
        self.assertEqual({item for item in planner.left if item[0] != "pair"}, set())
        self.assertEqual({item for item in planner.items if item[0] == "false"}, {("false", 1)})  # the others have no condition
        for sequence in planner.sequences:
            g = planner.first
            for b in sequence:
                self.assertTrue(any(b in planner._can(g, c) for c in planner._edges_of(b)))
                g = planner.fire(g, b)[0]
                self.assertTrue(g)


    def test_every_condition_of_a_guard_is_shown_to_decide_it_alone(self):
        constrain = "DAY[v] == c and r <= 1"
        for name, m, inputs, conditions in (
                ("the conditions of a constrain, of each edge it is on", logged(constrain), LOGGED_INPUTS, [
                    ("log", "DAY[rs[r[0]][1]['n']] == r[1][0]", 2), ("log", "r[0] <= 1", 2)]),
                ("a disjunction in a constrain", logged("DAY[v] == c or r > 1"), LOGGED_INPUTS, [
                    ("log", "DAY[rs[r[0]][1]['n']] == r[1][0]", 2), ("log", "r[0] > 1", 2)]),
                ("a condition of a local diagram", logged(constrain), LOGGED_INPUTS, [
                    ("arrive", "r[1] > 0", 1), ("log", "cs[r[1][0]][1]['total'] + rs[r[0]][1]['n'] <= 3", 1)]),
                ("the values a sync ties", logged(constrain), LOGGED_INPUTS, [("log", "r[1][1] == rs[r[0]][1]['n']", 2)]),
                ("the state an edge leaves", logged(constrain), LOGGED_INPUTS, [("shelve", "atlocal(rs, r, 'logged')", 1)]),
                ("a condition the others need", logged(constrain), LOGGED_INPUTS, [("log", "atlocal(rs, r[0], 'got')", 2)]),
                ("a constrain on another dictionary", cancelling(), CANCELLING_INPUTS, [
                    ("cancel", "c[1] == frozenset(items)", 1)]),
                ("an edge that moves no instance", audited(), CANCELLING_INPUTS, [
                    ("audit", "len(items) > 0", 1), ("audit", "len(cancels) > 0", 1)]),
                ("no instance of another dictionary, with the shortest way to the values needing one", crowded(), CROWDED_INPUTS, [
                    ("close", "len(tokens) > 0", 1), ("close", "k[1] == 1", 1)])):
            with self.subTest(name):
                planner = t.Planner(t.Instances(m, inputs, DEFS))
                run(planner)
                shown = Counter((ir.original_name(planner.model.edges[c].e_pattern), planner.model.guards[c].texts[i])
                                for c, i in shown_along(planner))
                self.assertEqual({(channel, x): shown[channel, x] for channel, x, _ in conditions},
                                 {(channel, x): n for channel, x, n in conditions})
                self.assertEqual({i for i in planner.left if i[0] == "leaf"}, set())

    def test_the_plan_does_not_depend_on_the_hash_seed(self):
        plan = "import test_testgen_instances as x; print(x.run(x.t.Planner(x.t.Instances(x.valued(), x.VALUED_INPUTS))).sequences)"
        here = os.path.dirname(os.path.abspath(__file__))
        plans = {subprocess.run([sys.executable, "-c", plan], cwd=here, env={**os.environ, "PYTHONHASHSEED": str(seed)},
                                check=True, capture_output=True, text=True).stdout for seed in range(5)}
        self.assertEqual(len(plans), 1)

    def test_a_condition_found_to_decide_nothing_alone_is_told(self):
        planner = t.Planner(t.Instances(valued(), VALUED_INPUTS))
        self.assertIn("d[k][1]['n'] == 9", {planner.model.guards[c].texts[i] for c, i in planner.undecided})  # no n is 9
        self.assertEqual({i[1:] for i in planner.items if i[0] == "leaf"} & planner.undecided, set())

    def test_the_report_tells_what_every_run_shows_from_what_some_run_may(self):
        def told(m, inputs):
            planner = run(t.Planner(t.Instances(m, inputs, DEFS)))
            return planner, {leaf: status for leaf, status in planner.report().items()}
        planner, got = told(valued(), VALUED_INPUTS)
        self.assertEqual({status for leaf, status in got.items() if leaf not in planner.undecided}, {"COVERED"})
        self.assertEqual({got[leaf] for leaf in planner.undecided}, {"UNKNOWN"})
        # A tally may be fixed by a tau at any time, so that what log asks of an open one may not be evaluated.
        planner, got = told(logged(), LOGGED_INPUTS)
        self.assertEqual(set(got), {(c, i) for c, g in enumerate(planner.model.guards) for i in range(len(g.texts))})
        self.assertLessEqual({"COVERED", "MAY_BE_COVERED", "UNKNOWN"}, set(got.values()))
        self.assertEqual({leaf for leaf, status in got.items() if status == "MAY_BE_COVERED"} - set(shown_along(planner)), set())

    def test_a_leaf_no_sequence_shows_yet_is_left(self):
        planner = t.Planner(t.Instances(valued(), VALUED_INPUTS))
        self.assertIn("LEFT", planner.report().values())

    def test_a_sync_takes_the_keys_the_guard_allows_alone(self):
        planner = run(t.Planner(t.Instances(logged(), LOGGED_INPUTS, DEFS)))
        logs = {b[1] for q in planner.sequences for b in q if b[0] == "log"}
        self.assertTrue(logs)
        self.assertEqual({(c, v) for _, (c, v) in logs} - {("mon", 1), ("tue", 2)}, set())
        self.assertEqual(sorted(i for i in planner.left if i[0] == "edge"), [])


if __name__ == "__main__":
    unittest.main()
