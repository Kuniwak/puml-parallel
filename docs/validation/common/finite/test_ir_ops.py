import itertools
import json
import os
import unittest
from dataclasses import replace
from unittest import mock

import load  # noqa: F401  (the import path)
import glue
import nl_glue
import ir
import ir_examples
import examples
from ir import C, State
from compose import compose
from glue import interpret, lts, evaluate, binding, fdict, load_ir, ir_json
from ir_examples import (VALIDATION, TRUE, cases, edge, enclosed, files, coin_box_py, customer_py, payer_py, receipts_py, listener_py, auditor_py, shelves_py,
                          tally_py, meter_py, synced)
from invariants import violations
from model import Model, Hidden

INPUTS = {"coin": [1, 2, 3], **examples.receipts.inputs}


def ok(r):
    assert r.tag == "Ok", r
    return r[1]


def run(m):
    return interpret(m, INPUTS)


def flat_pair(s):
    """A state of compose (a pair of states) as the state of the IR's parallel composition."""
    (a, *xs), (b, *ys) = s
    return (ir.parallel_state_id(a, b), *xs, *ys)


def mapped(result, f):
    init, steps = result
    return {f(s) for s in init}, {(f(s), b, None if t is None else f(t)) for s, b, t in steps}


def hidden(m: Model, H) -> Model:
    """Hiding on a finite-mode model: the events of H become internal events that keep the original."""
    def pattern(e):
        u = m.pattern(e)
        c = u.event if hasattr(u, "dict") else u
        return Hidden(u) if isinstance(c, tuple) and c[0] in H else u
    return replace(m, pattern=pattern)


def map_nodes(f, e):
    """Apply f to every node of an IST, children first."""
    if not isinstance(e, C):
        return e
    if e.tag in ("Opaque",):
        return f(C("Opaque", [C("Sub", map_nodes(f, p[1])) if p.tag == "Sub" else p for p in e[1]]))
    if e.tag in ("Conj", "Conjoin"):
        return f(C(e.tag, [map_nodes(f, g) for g in e[1]]))
    return f(C(e.tag, *[map_nodes(f, a) for a in e.args]))


def mutate(m, f):
    """The model m with f applied to every node of its posts."""
    return replace(m, ir_start=replace(m.ir_start, s_post=map_nodes(f, m.ir_start.s_post)),
                   ir_edges=[replace(e, e_post=map_nodes(f, e.e_post)) for e in m.ir_edges])


def d4_mismatches(fin, prd, universe):
    """The places where the finite rendering of a post lists other post-states than the infinite rendering admits
    among the candidates: (edge index or "start", pre-state, event). fin and prd are one model in the python
    and the predicate representation; universe gives the candidate values of each state variable."""
    fm = run(fin)
    names = {i: [v for v, _ in s.st_vars] for i, s in fin.ir_states}

    def candidates(i):
        return [(i, *xs) for xs in itertools.product(*[universe[v] for v in names[i]])]

    def admitted(post, env, i):
        return {t for t in candidates(i) if evaluate(post, {**env, "_post": dict(zip(names[i], t[1:]))}, predicate=True)}

    def listed(thunk):
        try:
            return set(thunk())
        except (KeyError, TypeError):
            return {"a post-state the state cannot hold"}

    bad = []
    if listed(fm.init) != admitted(prd.ir_start.s_post, {}, prd.ir_start.s_dst):
        bad.append(("start", None, None))
    for i, (fe, pe) in enumerate(zip(fin.ir_edges, prd.ir_edges)):
        for s in candidates(fe.e_src):
            for b in fm.events(i, s):
                if fm.guard(i, s, b):
                    env = {**dict(zip(names[s[0]], s[1:])), **binding(pe.e_pattern, b)}
                    if listed(lambda: fm.trans(i, s, b)) != admitted(pe.e_post, env, pe.e_dst):
                        bad.append((i, s, b))
    return bad


def hint_violations(m, universe):
    """The hints of the edges of the IR m that break model_finite_hints of MODEL_ja.md in m's finite-mode model, over the
    pre-states whose state variables take the values universe gives: (edge index, "reads" or "writes")."""
    fm = run(m)
    names = {i: [v for v, _ in s.st_vars] for i, s in m.ir_states}

    def value(s, x):
        return dict(zip(names[s[0]], s[1:])).get(x)

    def states(i):
        return [(i, *xs) for xs in itertools.product(*[universe[v] for v in names[i]])]

    bad = set()
    for i, e in enumerate(m.ir_edges):
        def compared(t):
            """The values in the post-state t of the variables whose values reads decides: writes."""
            return tuple(value(t, x) for x in e.e_writes)

        for s in states(e.e_src):
            for b in fm.events(i, s):
                if any(value(t, x) != value(s, x) for t in fm.trans(i, s, b)
                                                  for x in names[s[0]] + names[t[0]] if x not in e.e_writes):
                    bad.add((i, "writes"))
                for s2 in states(e.e_src):
                    if all(value(s, x) == value(s2, x) for x in e.e_reads) and (
                            not fm.is_event(i, s2, b) or fm.guard(i, s, b) != fm.guard(i, s2, b)
                            or {compared(t) for t in fm.trans(i, s, b)} != {compared(t) for t in fm.trans(i, s2, b)}):
                        bad.add((i, "reads"))
    return sorted(bad)


class PairIdTest(unittest.TestCase):
    """The state ID of a product state, which the user sees in the diagram written and in the traces, tells apart
    every pair of state IDs: parallel_escape_state_id keeps __ for the separator alone."""
    PAIRS = [("a_", "b"), ("a", "_b"), ("a__b", "c"), ("a", "b__c")]

    def test_distinct_pairs_of_state_ids_give_distinct_ids(self):
        self.assertEqual(len({ir.parallel_state_id(a, b) for a, b in self.PAIRS}), len(self.PAIRS))

    def test_counterexample_ids_joined_without_esc_collide(self):
        with mock.patch.object(ir, "parallel_escape_state_id", lambda s: s):
            self.assertLess(len({ir.parallel_state_id(a, b) for a, b in self.PAIRS}), len(self.PAIRS))


class HintsTest(unittest.TestCase):
    """The hints parallel composition derives hold of the composition (model_finite_hints of MODEL_ja.md) when the operands'
    hints hold of the operands, one operand declaring writes and the other leaving them out."""
    UNIVERSE = {"n": [0, 1], "t": [0, 1], "m": [0, 3], "n_1": [0, 1], "t_1": [0, 1], "m_2": [0, 3]}

    def composition(self):
        return ok(ir.parallel(["coin"], tally_py(), meter_py()))

    def test_the_operands_hints_hold(self):
        self.assertEqual(hint_violations(tally_py(), self.UNIVERSE), [])
        self.assertEqual(hint_violations(meter_py(), self.UNIVERSE), [])

    def test_the_hints_parallel_composition_derives_hold(self):
        self.assertEqual(hint_violations(self.composition(), self.UNIVERSE), [])

    def test_a_state_variable_the_source_alone_has_is_among_the_writes_of_an_edge_without_a_declaration(self):
        ex, dn = ir_examples.ex, ir_examples.dn
        states = [("A", ir.State("A", None, [("n", C("TyName", "nat"))])), ("B", ir.State("B", None, []))]
        go = ir.Edge(dn([], "A", "go", "B"), "A", "B", C("EvName", "go"), TRUE, ex("[{}]", pre=["n"]), e_declared=([], None))
        m = ir_examples.model(states, [], ir_examples.start("A", ex('[{"n": 0}]', post=["n"])), [go], [])
        self.assertEqual(hint_violations(ok(ir.parallel([], m, meter_py())), self.UNIVERSE), [])

    def test_counterexample_every_variable_as_the_writes_of_a_composed_edge_breaks_its_reads(self):
        m = self.composition()
        copied = replace(m, ir_edges=[replace(e, e_writes=ir.all_hints(m.ir_states, e)[1]) for e in m.ir_edges])
        self.assertEqual(hint_violations(copied, self.UNIVERSE), [(0, "reads"), (1, "reads")])

class CaptureTest(unittest.TestCase):
    """A name that render would write where the same name means another thing: a composition renames the receive
    variable, and refuses to compose when only a state variable or a constant could be renamed."""

    def one(self, name, pattern, guard, vars=(), prm=(), e_vars=()):
        """The diagram of one state and one edge, whose guard is the text guard."""
        g = glue.parse(guard, pre=vars, prm=prm)
        st = ir.State(name, None, [(v, C("TyName", "nat")) for v in vars])
        return ir.with_hints(ir.IR([(name, st)], [("c", C("TyName", "nat"))] if pattern.tag != "EvName" else [],
                     ir.StartEdge(C("Written", [], "[*]", [], name), name, glue.parse("")),
                     [ir.Edge(C("Written", [], name, ["l"], name), name, name, pattern, g, glue.parse(""))], [], [], []))

    def lifted_guard(self, key, guard):
        """The python text of the guard of the only edge of a local diagram with the state variable q, promoted with the
        key named key, and the variable the edge receives."""
        local = ir.Local([("s", ir.State("s", None, [("q", C("TyName", "row"))]))], [],
                         [ir.LocalStartEdge(C("Written", ["p"], "[*]", ["new"], "s"), "s", C("EvName", "new"), glue.parse("True"), glue.parse("True"))],
                         [ir.Edge(C("Written", ["p"], "s", ["go"], "s"), "s", "s", C("EvName", "go"), glue.parse(guard, pre=["q"]), glue.parse("True"))],
                         [], [], [])
        m = ir.IR([("m", ir.State("m", None, [("d", C("TyName", "rows"))])), ("p", ir.State("d", "m", []))], [],
                  ir.StartEdge(C("Written", [], "[*]", [], "m"), "m", glue.parse("True")), [], [],
                  [("p", ir.Promote("m", "d", key, C("TyName", "K"), C("TyName", "row"), local, []))], [])
        r = ir.promote_all(ir.with_hints(m))
        if r.tag == "Err":
            return r[1]
        e = r[1].ir_edges[1]
        return e.e_pattern[2], e.e_guard[1][1]

    def held(self, key, guard, q):
        x, g = self.lifted_guard(key, guard)
        return glue.evaluate(g, {"d": glue.fdict({7: ("s", glue.fdict(q=q))}), x: 7})

    GUARD = "all(q[i] > 0 for i in range(3))"

    def test_a_key_named_as_a_bound_variable_of_the_local_diagram_is_renamed(self):
        self.assertEqual(self.lifted_guard("i", self.GUARD)[0], "i_1")
        self.assertEqual([self.held("i", self.GUARD, q) for q in ((5, 5, 5), (5, 0, 5))], [True, False])

    def test_a_key_that_clashes_with_nothing_keeps_its_name(self):
        self.assertEqual(self.lifted_guard("k", self.GUARD)[0], "k")

    def test_the_new_name_is_none_the_edge_uses(self):
        self.assertEqual(self.lifted_guard("i", "all(q[i] > i_1 for i in range(3))")[0], "i_2")

    def test_counterexample_the_key_kept_is_read_as_the_bound_variable(self):
        with mock.patch.object(ir, "avoid_capture", lambda sts, e: e):
            self.assertRaises(KeyError, self.held, "i", self.GUARD, (5, 5, 5))

    def test_a_dictionary_named_as_a_bound_variable_is_an_error(self):
        self.assertEqual(self.lifted_guard("k", "all(q[d] > 0 for d in range(3))"), "a name is captured")

    def test_a_key_named_as_a_builtin_function_is_renamed(self):
        self.assertEqual(self.lifted_guard("atlocal", "True")[0], "atlocal_1")

    def test_a_state_variable_renamed_to_a_constant_is_an_error(self):
        l = self.one("a", C("EvName", "e"), "n < n_1", vars=["n"])
        r = self.one("b", C("EvName", "f"), "True")
        self.assertEqual(ir.parallel([], l, r), ir.err("a name is captured"))
        self.assertEqual(ir.parallel([], r, l).tag, "Ok")  # n becomes n_2, which is not the constant

    def test_a_receive_variable_renamed_to_a_constant_is_renamed_again(self):
        l = self.one("a", C("Recv", "c", "x"), "x < x_1", prm=["x"])
        m = ok(ir.parallel([], l, self.one("b", C("EvName", "f"), "True")))
        self.assertEqual(m.ir_edges[0].e_pattern, C("Recv", "c", "x_1_1"))

    def test_a_sent_constant_named_as_a_bound_variable_of_the_receiver_is_an_error(self):
        l = self.one("a", C("Send", "c", glue.parse("K")), "True")
        for bound, tag in (("K", "Err"), ("j", "Ok")):
            r = self.one("b", C("Recv", "c", "x"), "any(%s > x for %s in range(3))" % (bound, bound), prm=["x"])
            self.assertEqual(ir.parallel(["c"], l, r).tag, tag)

    def test_a_constant_the_two_diagrams_share_is_no_capture(self):
        l = self.one("a", C("Send", "c", glue.parse("LIMIT")), "0 < LIMIT")
        self.assertEqual(ir.parallel(["c"], l, self.one("b", C("Recv", "c", "x"), "x < LIMIT", prm=["x"])).tag, "Ok")


class GeneratedFilesTest(unittest.TestCase):
    def test_the_json_and_the_isabelle_check_are_what_ir_examples_writes(self):
        for path, text in files().items():
            with self.subTest(path=path), open(path, encoding="utf-8") as f:
                self.assertEqual(f.read(), text, "run python3 ir_examples.py")

    def test_the_operations_run_over_the_json(self):
        ops = {"hide": lambda j: lambda ms: ir.hide(j["hide"], *ms), "parallel": lambda j: lambda ms: ir.parallel(j["sync"], *ms),
               "rename": lambda j: lambda ms: ir.rename([(r["from"], r["to"]) for r in j["map"]], *ms),
               "promote": lambda j: lambda ms: ir.promote_all(*ms)}
        for d, op, run, call, args, operands in cases():
            with self.subTest(example=d):
                with open(os.path.join(VALIDATION, d, "input.json"), encoding="utf-8") as f:
                    j = json.load(f)
                models = [load_ir(m) for m in (j["operands"] if "operands" in j else [j["operand"]])]
                self.assertEqual(models, operands)
                with open(os.path.join(VALIDATION, d, "output.json"), encoding="utf-8") as f:
                    self.assertEqual(ir_json(ok(ir.with_field_types(ops[j["operation"]](j), models))), json.load(f))


class ReadBackTest(unittest.TestCase):
    """The output of Promotion, written as the IR JSON and read back with the names each text may refer to
    (INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前), composes as the output itself: an identifier the operation
    generates is read back as the identifier it is."""

    def assert_read_back_composes_alike(self, S, L, R):
        def read_back(m):
            return load_ir(ir_json(m))
        self.assertEqual(ir_json(ok(ir.parallel(S, read_back(L), read_back(R)))), ir_json(ok(ir.parallel(S, L, R))))

    def test_a_promoted_send_read_back_composes_as_the_promoted_send(self):
        self.assert_read_back_composes_alike(["accept"], ok(ir.promote_all(receipts_py())), listener_py())

    def test_two_promoted_receives_read_back_compose_as_the_promoted_receives(self):
        self.assert_read_back_composes_alike(["accept"], ok(ir.promote_all(receipts_py())), ok(ir.promote_all(auditor_py())))

    def test_counterexample_a_guard_read_without_the_identifier_its_event_binds_composes_otherwise(self):
        def unbound(j, pre):
            return glue._event(j, pre), []
        with mock.patch.object(glue, "_scoped_event", unbound), self.assertRaises(AssertionError):
            self.assert_read_back_composes_alike(["accept"], ok(ir.promote_all(receipts_py())), listener_py())


class TypedValuesTest(unittest.TestCase):
    """The commands write the type of the channel at the value of a literal or a send where they put it into a guard: a
    text such as 1 - 2 has a value of its own at each numeric type of Isabelle, and only the channel tells the type.
    The event of the edge keeps the text of the diagram, so that a further command writes the type once too."""
    GUARD = "(1 - 2 :: int) < 0"

    def diagram(self, state, event, guard):
        prm = ir.recv_vars_of(event)
        return ir_examples.model([(state, ir.State(state))], [("big", C("TyName", "int"))], ir_examples.start(state, ir_examples.TRUE),
                                 [ir_examples.edge([], state, state, "big", event, glue.parse(guard, prm=prm), ir_examples.TRUE)], [])

    def sender(self, tag):
        return self.diagram("s", C(tag, "big", glue.parse("1 - 2")), "True")

    def receiver(self, state="r"):
        return self.diagram(state, C("Recv", "big", "x"), "x < 0")

    def composed(self, l, r):
        """The one edge, in the IR JSON, of what csdfirparallel -sync big writes for the IRs l and r."""
        out = ir_json(ok(ir.with_field_types(lambda ms: ir.parallel_all(["big"], ms[0], ms[1:]), [l, r])))
        [e] = out["edges"]
        return out, e

    def test_a_value_put_into_a_guard_has_the_type_of_its_channel_and_the_event_keeps_the_text(self):
        both = "(1 - 2 :: int) = (1 - 2 :: int)"
        for name, left, right, guard, value in (
                ("send and receive", self.sender("Send"), self.receiver(), self.GUARD, "expr"),
                ("literal and receive", self.sender("Chan"), self.receiver(), self.GUARD, "literal"),
                ("send and literal", self.sender("Send"), self.sender("Chan"), both, "literal")):
            with self.subTest(name):
                _, e = self.composed(left, right)
                self.assertIn(guard, e["guard"][0])
                self.assertEqual(e["pattern"][value], ["1 - 2"])

    def test_a_composition_read_back_has_the_type_written_once(self):
        out, _ = self.composed(self.sender("Send"), self.receiver())
        _, e = self.composed(load_ir(out), self.receiver("q"))
        self.assertEqual(e["guard"][0].count(self.GUARD), 2)
        self.assertEqual(e["guard"][0].count("::"), 2)

    def test_a_promoted_send_has_the_type_of_the_local_channel(self):
        d = self.sender("Send")
        local = ir.Local(d.ir_states, d.ir_channels, [], d.ir_edges, [], [], [])
        m = ir_examples.model([("p", ir.State("P", None, [("d", ir_examples.dictionary("K", "I"))])), ("pd", ir.State("d", "p"))], [],
                              ir_examples.start("p", ir_examples.TRUE), [], [],
                              [("pd", ir.Promote("p", "d", "k", C("TyName", "K"), C("TyName", "I"), local))])
        [e] = ir_json(ok(ir.with_field_types(lambda ms: ir.promote_all(ms[0]), [m])))["edges"]
        self.assertIn("(snd k) = (1 - 2 :: int)", e["guard"][0])

    def test_counterexample_a_function_over_the_untyped_values_leaves_the_type_of_the_guard_open(self):
        [e] = ir_json(ok(ir.parallel(["big"], self.sender("Send"), self.receiver())))["edges"]
        self.assertIn("(1 - 2) < 0", e["guard"][0])

    def test_a_glue_of_a_language_without_the_type_in_its_text_writes_the_value_alone(self):
        value = C("Typed", glue.parse("n - 1", pre=["n"]), C("TyName", "int"))
        self.assertEqual(glue.render_python(C("Equal", value, C("RecvVar", "x"))), "((n - 1) == x)")
        self.assertEqual(glue.render_isabelle(value), "(n - 1 :: int)")
        self.assertEqual(nl_glue.render(value), "$n - 1")

    def test_the_type_of_a_binder_is_written_of_the_whole_function(self):
        for text in ("\\<lambda>x. x", "P \\<longrightarrow> \\<forall>x. Q x"):
            with self.subTest(text):
                value = C("Typed", glue.parse(text), C("TyName", "t"))
                self.assertEqual(glue.render_isabelle(value), "((" + text + ") :: t)")

    def test_a_component_of_a_type_keeps_its_own_operators(self):
        function, nat = C("TyName", "nat \\<Rightarrow> nat"), C("TyName", "nat")
        self.assertEqual(glue.type_isabelle(C("TyTuple", function, nat)), "((nat \\<Rightarrow> nat) \\<times> nat)")
        self.assertEqual(glue.type_isabelle(C("TyDict", nat, function)), "(nat \\<rightharpoonup> (nat \\<Rightarrow> nat))")
        self.assertEqual(glue.type_isabelle(function), "nat \\<Rightarrow> nat")


class DictionaryBlocksTest(unittest.TestCase):
    """The blocks of one dictionary, moved in two states, agree on its key type and on its item type."""

    def receipts_in_two_states(self, item):
        m = ir_examples.receipts()
        paused = [("paused", ir.State("Paused", None, [("receipts", ir_examples.dictionary("ReceiptId", "Receipt"))])),
                  ("pausedReceipts", ir.State("receipts", "paused", []))]
        block = ("pausedReceipts", ir.Promote("paused", "receipts", "k", C("TyName", "ReceiptId"), C("TyName", item)))
        return replace(m, ir_states=m.ir_states + paused, ir_promotes=m.ir_promotes + [block])

    def test_blocks_that_agree_on_the_item_type_promote(self):
        self.assertEqual(ir.promote_all(self.receipts_in_two_states("Receipt")).tag, "Ok")

    def test_counterexample_blocks_that_disagree_on_the_item_type_are_an_error(self):
        self.assertEqual(ir.promote_all(self.receipts_in_two_states("OtherItem")),
                         ir.err("the blocks of a dictionary disagree on the item type"))


class VarsOrderTest(unittest.TestCase):
    """The vars of a state in the IR JSON are a list in the order the state declares them, so a writer that sorts the
    keys of the JSON keeps it; a product state lists the left operand's vars before the right operand's."""

    PRODUCT = ok(ir.parallel(["coin"], tally_py(), meter_py()))

    def test_the_vars_of_a_product_state_keep_their_order_through_a_writer_that_sorts_keys(self):
        j = json.loads(json.dumps(ir_json(self.PRODUCT), sort_keys=True))
        self.assertEqual(j["states"]["T__M"]["vars"],
                         [{"name": v, "type": {"type": "NAME", "name": ["nat"]}} for v in ("n_1", "t_1", "m_2")])

    def test_reading_the_json_back_gives_the_vars_in_their_order(self):
        self.assertEqual(load_ir(ir_json(self.PRODUCT)).ir_states, self.PRODUCT.ir_states)

    def test_counterexample_an_object_of_vars_loses_the_order_to_a_writer_that_sorts_keys(self):
        as_object = {v: glue.ty_json(t) for v, t in dict(self.PRODUCT.ir_states)["T__M"].st_vars}
        self.assertEqual(list(json.loads(json.dumps(as_object, sort_keys=True))), ["m_2", "n_1", "t_1"])

class NameClashTest(unittest.TestCase):
    """An event without a value in one operand and a channel of the same name in the other are an error, whether or
    not the composition syncs them: the composition would have the name both as an event and as a channel."""

    def ticker(self):
        """A diagram whose one edge is the event coin without a value."""
        m = meter_py()
        return replace(m, ir_channels=[], ir_edges=[replace(e, e_pattern=C("EvName", "coin")) for e in m.ir_edges])

    def test_an_event_and_a_channel_of_one_name_are_an_error_unsynced(self):
        for left, right in ((tally_py(), self.ticker()), (self.ticker(), tally_py())):
            with self.subTest(left=left.ir_states[0][0]):
                self.assertEqual(ir.parallel([], left, right), ir.err("an event and a channel share a name"))

    def test_an_event_and_a_channel_of_one_name_are_an_error_synced(self):
        self.assertEqual(ir.parallel(["coin"], tally_py(), self.ticker()), ir.err("an event and a channel share a name"))

    def test_counterexample_two_events_of_one_name_unsynced_compose(self):
        self.assertEqual(ir.parallel([], self.ticker(), self.ticker()).tag, "Ok")

    def test_a_hidden_event_and_a_channel_of_one_name_are_an_error(self):
        hidden = ok(ir.hide(["coin"], self.ticker()))
        for left, right in ((tally_py(), hidden), (hidden, tally_py())):
            with self.subTest(left=left.ir_states[0][0]):
                self.assertEqual(ir.parallel([], left, right), ir.err("an event and a channel share a name"))

    def test_a_hidden_event_and_a_channel_promotion_generates_are_an_error(self):
        m = receipts_py()
        c = ok(ir.promote_all(m)).ir_channels[0][0]
        for pattern in (C("EvName", c), C("Tau", C("Some", C("EvName", c)))):
            with self.subTest(pattern=pattern.tag):
                clashing = replace(m, ir_edges=m.ir_edges + [replace(tally_py().ir_edges[1], e_pattern=pattern)])
                self.assertEqual(ir.promote_all(clashing), ir.err("an event and a channel share a name"))

    def test_renaming_the_operand_first_lets_them_compose(self):
        renamed = ok(ir.rename([("coin", "coin_meter")], ok(ir.hide(["coin"], self.ticker()))))
        self.assertEqual(violations(ir_json(ok(ir.parallel([], tally_py(), renamed)))), [])

class RenameTest(unittest.TestCase):
    """rename gives the events and the channels of a diagram other names, all at once (CSP's P[[a <- b]]), the
    original events of taus included."""

    def transitions(self, m, inputs, names=None):
        """The transitions of m, the events named by names."""
        init, steps = lts(interpret(m, inputs))
        to = lambda b: Hidden(to(b.event)) if isinstance(b, Hidden) else (
            ((names or {}).get(b[0], b[0]),) + b[1:] if isinstance(b, tuple) else b)
        return init, {(s, to(b), t) for s, b, t in steps}

    def test_the_transitions_are_those_of_the_diagram_renamed(self):
        m = coin_box_py()
        renamed = ok(ir.rename([("coin", "money"), ("vend", "goods")], m))
        self.assertEqual(self.transitions(renamed, {"money": [1, 2, 3]}),
                         self.transitions(m, {"coin": [1, 2, 3]}, {"coin": "money", "vend": "goods"}))

    def test_renaming_hides_and_hiding_renames_alike(self):
        m = coin_box_py()
        R = [("vend", "goods")]
        self.assertEqual(ok(ir.rename(R, ok(ir.hide(["vend"], m)))), ok(ir.hide(["goods"], ok(ir.rename(R, m)))))

    def test_the_names_are_renamed_at_once(self):
        m = replace(tally_py(), ir_channels=[], ir_edges=[replace(e, e_pattern=C("EvName", n)) for e, n in
                                                        zip(tally_py().ir_edges, ("a", "b"))])
        swapped = ok(ir.rename([("a", "b"), ("b", "a")], m))
        self.assertEqual([e.e_pattern for e in swapped.ir_edges][:2], [C("EvName", "b"), C("EvName", "a")])
        one = ok(ir.rename([("b", "a")], ok(ir.rename([("a", "b")], m))))
        self.assertNotEqual(one, swapped)

    def test_two_events_renamed_to_one_are_one_event(self):
        m = replace(tally_py(), ir_channels=[], ir_edges=[replace(e, e_pattern=C("EvName", n)) for e, n in
                                                        zip(tally_py().ir_edges, ("a", "b"))])
        merged = ok(ir.rename([("a", "c"), ("b", "c")], m))
        self.assertEqual({e.e_pattern for e in merged.ir_edges[:2]}, {C("EvName", "c")})
        self.assertEqual(violations(ir_json(merged)), [])

    def test_two_channels_of_one_type_renamed_to_one_are_one_channel(self):
        m = tally_py()
        m = replace(m, ir_channels=m.ir_channels + [("bill", m.ir_channels[0][1])])
        self.assertEqual(ok(ir.rename([("bill", "coin")], m)).ir_channels, tally_py().ir_channels)

    def test_a_channel_and_an_event_or_a_channel_of_another_type_renamed_to_one_are_an_error(self):
        m = tally_py()
        self.assertEqual(ir.rename([("reset", "coin")], m), ir.err("an event and a channel share a name"))
        hidden = ok(ir.hide(["reset"], m))
        self.assertEqual(ir.rename([("reset", "coin")], hidden), ir.err("an event and a channel share a name"))
        other = replace(m, ir_channels=m.ir_channels + [("flag", C("TyName", "bool"))])
        self.assertEqual(ir.rename([("flag", "coin")], other), ir.err("channel type mismatch"))

    def test_a_name_renamed_twice_an_unknown_name_tau_and_a_promote_are_errors(self):
        m = tally_py()
        self.assertEqual(ir.rename([("coin", "a"), ("coin", "b")], m), ir.err("a name is renamed twice"))
        self.assertEqual(ir.rename([("ping", "a")], m), ir.err("a renamed name is neither an event nor a channel"))
        self.assertEqual(ir.rename([("coin", "tau")], m), ir.err("a new name is not a name"))
        for bad in ("", "1st", "a b", "お金"):
            with self.subTest(to=bad):
                self.assertEqual(ir.rename([("coin", bad)], m), ir.err("a new name is not a name"))
        self.assertEqual(ir.rename([], receipts_py()), ir.err("Promotion before renaming"))

    def test_counterexample_leaving_the_originals_of_taus_breaks_the_invariant_on_channels(self):
        m = ok(ir.hide(["coin"], tally_py()))
        left = replace(ok(ir.rename([("coin", "money")], m)), ir_edges=m.ir_edges)
        self.assertEqual(violations(ir_json(left)), [7])

class UnknownNameTest(unittest.TestCase):
    """A hidden or a synced name that no operand has as an event without a value or as a channel is an error, so that
    a pipeline of the commands rejects what the composition tree rejects."""

    def test_a_hidden_name_no_event_or_channel_has_is_an_error(self):
        self.assertEqual(ir.hide(["ping"], tally_py()), ir.err("a hidden name is neither an event nor a channel"))

    def test_a_synced_name_no_operand_has_is_an_error(self):
        self.assertEqual(ir.parallel_all(["ping"], tally_py(), [meter_py()]),
                         ir.err("a synced name is neither an event nor a channel"))

    def test_tau_is_no_name_to_sync_or_to_hide(self):
        self.assertEqual(ir.parallel_all(["tau"], tally_py(), [meter_py()]),
                         ir.err("a synced name is neither an event nor a channel"))
        self.assertEqual(ir.hide(["tau"], tally_py()), ir.err("a hidden name is neither an event nor a channel"))

    def test_the_names_of_the_events_and_of_the_channels_are_known(self):
        self.assertEqual(ir.parallel_all(["coin"], tally_py(), [meter_py()]), ir.parallel(["coin"], tally_py(), meter_py()))
        self.assertEqual(ir.hide(["reset", "coin"], tally_py()).tag, "Ok")

    def test_counterexample_a_name_only_the_third_operand_has_is_known_to_the_fold(self):
        pinger = replace(meter_py(), ir_edges=[replace(e, e_pattern=C("EvName", "ping")) for e in meter_py().ir_edges])
        self.assertEqual(ir.parallel_all(["ping"], tally_py(), [meter_py(), pinger]).tag, "Ok")

class TickTest(unittest.TestCase):
    """✓ has no name (pattern_name): no string names it, so a sync set or a hiding set that holds ✓ is an error, and
    tick names the event tick; the end edges synchronise whatever the sync set, and hiding leaves them as they are
    (INTERNAL_REPRESENTATION_ja.md#合成)."""

    def ending(self, m):
        return replace(m, ir_ends=[ir_examples.end(m.ir_states[0][0])])

    def test_tick_is_no_name_to_sync_or_to_hide(self):
        self.assertEqual(ir.parallel_all(["✓"], self.ending(tally_py()), [self.ending(meter_py())]),
                         ir.err("a synced name is neither an event nor a channel"))
        self.assertEqual(ir.hide(["✓"], self.ending(tally_py())), ir.err("a hidden name is neither an event nor a channel"))

    def test_the_end_edges_synchronise_whatever_the_sync_set(self):
        a, b = self.ending(tally_py()), self.ending(meter_py())
        for S in ([], ["coin"]):
            with self.subTest(sync=S):
                self.assertEqual(ok(ir.parallel_all(S, a, [b])).ir_ends,
                                 [ir.EndEdge(C("GeneralisedParallelSync", a.ir_ends[0].t_name, b.ir_ends[0].t_name), "T__M")])

    def test_hiding_leaves_the_end_edges(self):
        m = self.ending(tally_py())
        self.assertEqual(ok(ir.hide(["coin", "reset"], m)).ir_ends, m.ir_ends)

    def test_counterexample_tick_names_the_event_tick_and_not_the_end_edges(self):
        m = self.ending(tally_py())
        m = replace(m, ir_edges=[replace(e, e_pattern=C("EvName", "tick")) if e.e_pattern == C("EvName", "reset") else e
                                for e in m.ir_edges])
        hidden = ok(ir.hide(["tick"], m))
        self.assertIn(C("Tau", C("Some", C("EvName", "tick"))), [e.e_pattern for e in hidden.ir_edges])
        self.assertEqual(hidden.ir_ends, m.ir_ends)

class ConstrainTest(unittest.TestCase):
    """A constrain belongs to the dictionary: written on one block, it holds on the dictionary's edges of every block."""

    def receipts_in_two_states(self, constrains):
        m = ir_examples.receipts()
        paused = [("paused", ir.State("Paused", None, [("receipts", ir_examples.dictionary("ReceiptId", "Receipt"))])),
                  ("pausedReceipts", ir.State("receipts", "paused", []))]
        block = ("pausedReceipts", ir.Promote("paused", "receipts", "k", C("TyName", "ReceiptId"), C("TyName", "Receipt"),
                                              None, constrains))
        (i, p), = m.ir_promotes
        return replace(m, ir_states=m.ir_states + paused, ir_promotes=[(i, replace(p, p_constrains=[])), block])

    def guards(self, m, name):
        """The source and the last conjunct of the guard of each edge promote gives m on the channel name."""
        return [(e.e_src, e.e_guard[1][-1]) for e in ok(ir.promote_all(m)).ir_edges if e.e_pattern == C("Recv", name, "k")]

    def test_a_constrain_on_the_block_without_body_holds_in_every_state_of_the_dictionary(self):
        m = self.receipts_in_two_states([(C("CBind", "arrive", "q"), glue.parse("q > 0", prm=["q"]))])
        held = C("Opaque", [C("Sub", C("Snd", C("RecvVar", "k"))), C("Text", " > 0")])
        self.assertEqual(self.guards(m, "arrive"), [("running", held), ("paused", held)])

    def test_a_constrain_on_an_event_without_a_value_holds_on_the_edges_of_the_event(self):
        cond = glue.parse("cond")
        m = self.receipts_in_two_states([(C("CEvent", "accept"), cond)])
        self.assertEqual(self.guards(m, "accept"), [("running", cond), ("paused", cond)])

    def test_a_constrain_on_tau_holds_on_the_edges_of_the_local_tau(self):
        cond = glue.parse("cond")
        m = self.receipts_in_two_states([(C("CTau"), cond)])
        self.assertEqual([(e.e_src, e.e_guard[1][-1]) for e in ok(ir.promote_all(m)).ir_edges if ir.pattern_name(e.e_pattern) is None],
                         [("running", cond), ("paused", cond)])

    def test_the_guard_of_a_constrain_refers_to_the_state_variables_every_state_of_its_dictionary_holds(self):
        m = self.receipts_in_two_states([])
        (i, p), block = m.ir_promotes
        running = replace(m.ir_states[0][1], st_vars=m.ir_states[0][1].st_vars + [("total", C("TyName", "nat"))])
        constrains = [(C("CEvent", "accept"), glue.parse("total < receipts"))]
        m = replace(m, ir_states=[("running", running)] + m.ir_states[1:],
                    ir_promotes=[(i, replace(p, p_constrains=constrains)), block])
        guard = load_ir(ir_json(m)).ir_promotes[0][1].p_constrains[0][1]
        self.assertEqual(guard, C("Opaque", [C("ConstText", "total", "total"), C("Text", " < "), C("Sub", C("PreVar", "receipts"))]))

    def keyed(self):
        """receipts_in_two_states whose block in paused names its key j, with a constrain on accept that reads the key."""
        m = self.receipts_in_two_states([])
        (i, p), (j, q) = m.ir_promotes
        cs = [(C("CEvent", "accept"), glue.parse("j > 0", prm=["j"]))]
        return replace(m, ir_promotes=[(i, p), (j, replace(q, p_id_param="j", p_constrains=cs))])

    def keyed_guards(self, m):
        """The source, the key and the last conjunct of the guard of each edge promote gives m on the local event accept."""
        return [(e.e_src, e.e_pattern[2], e.e_guard[1][-1]) for e in ok(ir.promote_all(m)).ir_edges
                if ir.pattern_name(e.e_pattern) == "accept"]

    def test_the_guard_of_a_constrain_reads_the_key_its_block_names_as_the_key_of_each_lifted_edge(self):
        def held(k):
            return C("Opaque", [C("Sub", C("RecvVar", k)), C("Text", " > 0")])
        self.assertEqual(self.keyed_guards(self.keyed()), [("running", "k", held("k")), ("paused", "j", held("j"))])

    def test_the_glue_reads_the_key_in_the_guard_of_a_constrain(self):
        m = self.keyed()
        guard = load_ir(ir_json(m)).ir_promotes[1][1].p_constrains[0][1]
        self.assertEqual(guard, C("Opaque", [C("Sub", C("RecvVar", "j")), C("Text", " > 0")]))

    def test_counterexample_a_constrain_whose_key_is_not_renamed_reads_a_name_the_lifted_edge_does_not_bind(self):
        kept = ir.dict_constrains
        with mock.patch.object(ir, "dict_constrains", lambda ps, d: [("", others, f, g) for a, others, f, g in kept(ps, d)]):
            got = self.keyed_guards(self.keyed())
        self.assertEqual(got[0][:2], ("running", "k"))
        self.assertEqual(got[0][2][1][0][1], C("RecvVar", "j"))

    def test_a_receive_constrain_whose_argument_is_named_as_the_key_reads_the_received_value(self):
        m = self.receipts_in_two_states([(C("CBind", "arrive", "k"), glue.parse("k > 0", prm=["k"]))])
        held = C("Opaque", [C("Sub", C("Snd", C("RecvVar", "k"))), C("Text", " > 0")])
        self.assertEqual(self.guards(m, "arrive"), [("running", held), ("paused", held)])

    def test_a_constrain_with_an_identifier_holds_on_the_edges_of_every_pattern_with_a_value(self):
        kappa, g, loc = [], glue.parse("q > 0", prm=["q"]), lambda v: v
        f = C("CBind", "e", "q")
        for pattern, value in ((C("Recv", "e", "x"), C("RecvVar", "x")), (C("Send", "e", glue.parse("n", pre=["n"])), glue.parse("n", pre=["n"])),
                               (C("Chan", "e", glue.parse("7")), glue.parse("7"))):
            with self.subTest(pattern=pattern.tag):
                self.assertEqual(ir.constrain_guard(loc, kappa, f, g, pattern), ir.subst_recv_vars([("q", value)], g))
        for pattern in (C("Recv", "d", "x"), C("EvName", "e"), C("Tau", C("Some", C("Recv", "e", "x")))):
            with self.subTest(pattern=pattern):
                self.assertIsNone(ir.constrain_guard(loc, kappa, f, g, pattern))

    def test_counterexample_a_constrain_on_an_event_without_a_value_matches_no_receive(self):
        m = self.receipts_in_two_states([(C("CEvent", "arrive"), glue.parse("cond"))])
        self.assertEqual(ir.promote_all(m), ir.err("a constrain matches no edge"))

class CrossCheckTest(unittest.TestCase):
    """The operations of ir.py, read as finite-mode models, against the models compose.py and examples.py build."""

    def assert_parallel_is_compose(self, S, L, R):
        self.assertEqual(lts(run(ok(ir.parallel(S, L, R)))),
                         mapped(lts(compose(run(L), run(R), set(S), INPUTS)), flat_pair))

    def test_a_receive_synchronises_with_a_literal(self):
        self.assert_parallel_is_compose(["coin", "vend"], coin_box_py(), customer_py())

    def test_a_receive_synchronises_with_a_send_whose_value_the_model_gives(self):
        self.assert_parallel_is_compose(["coin", "vend"], coin_box_py(), payer_py())

    def test_two_sends_synchronise_when_their_values_agree(self):
        self.assert_parallel_is_compose(["coin", "vend"], payer_py(), payer_py())

    def test_a_promoted_send_synchronises_with_a_plain_receive_of_the_key_and_the_value(self):
        self.assert_parallel_is_compose(["accept"], ok(ir.promote_all(receipts_py())), listener_py())

    def test_two_promoted_receives_synchronise_on_one_key(self):
        self.assert_parallel_is_compose(["accept"], ok(ir.promote_all(receipts_py())), ok(ir.promote_all(auditor_py())))

    def test_counterexample_a_composition_without_an_edge_differs(self):
        m = ok(ir.parallel(["coin", "vend"], coin_box_py(), payer_py()))
        self.assertNotEqual(lts(run(replace(m, ir_edges=m.ir_edges[1:]))),
                            mapped(lts(compose(run(coin_box_py()), run(payer_py()), {"coin", "vend"}, INPUTS)), flat_pair))

    def test_hide_makes_the_hidden_events_internal(self):
        m = coin_box_py()
        self.assertEqual(lts(run(ok(ir.hide(["vend"], m)))), lts(hidden(run(m), {"vend"})))

    def test_counterexample_hiding_nothing_differs(self):
        m = coin_box_py()
        self.assertNotEqual(lts(run(ok(ir.hide([], m)))), lts(hidden(run(m), {"vend"})))

    def test_promote_is_the_receipts_of_examples(self):
        def as_examples(s):
            return s[0], tuple(sorted((k, (st, r["n"])) for k, (st, r) in s[1].items()))
        self.assertEqual(mapped(lts(run(ok(ir.promote_all(receipts_py())))), as_examples), lts(examples.receipts))

    def test_counterexample_a_promotion_that_keeps_a_removed_instance_differs(self):
        m = ok(ir.promote_all(receipts_py()))
        kept = mutate(m, lambda e: ir.keep_var("rs") if e.tag == "RemoveVars" else e)

        def as_examples(s):
            return s[0], tuple(sorted((k, (st, r["n"])) for k, (st, r) in s[1].items()))
        self.assertNotEqual(mapped(lts(run(kept)), as_examples), lts(examples.receipts))


class D4Test(unittest.TestCase):
    """D4: the finite rendering of a composed post lists exactly the post-states its infinite rendering admits,
    when the finite and the infinite posts of the operands agree."""
    PAR = {"n_1": range(0, 7), "m_2": [3, 4]}
    _inst = [None] + [(st, fdict({"n": v})) for st in ("pending", "accepted") for v in (10, 20)]
    RS = {"rs": [fdict({k: x for k, x in zip((1, 2), xs) if x is not None}) for xs in itertools.product(_inst, _inst)],
          "total": [0, 1]}

    def par(self, pred):
        return ok(ir.parallel(["coin", "vend"], coin_box_py(pred), payer_py(pred)))

    def rc(self, pred):
        return ok(ir.promote_all(receipts_py(pred, total=True)))

    def test_parallel_lists_exactly_the_admitted_post_states(self):
        self.assertEqual(d4_mismatches(self.par(False), self.par(True), self.PAR), [])

    def nested(self, pred):
        """The coin box and the payer composed, composed again with a coin box: the posts of the first composition
        renamed twice."""
        return ok(ir.parallel([], self.par(pred), coin_box_py(pred)))

    NESTED = {"n_1_1": range(0, 4), "m_2_1": [3, 4], "n_2": range(0, 4)}

    def test_a_nested_parallel_lists_exactly_the_admitted_post_states_with_the_names_in_keepvars_kept(self):
        self.assertEqual(d4_mismatches(self.nested(False), self.nested(True), self.NESTED), [])

    def test_counterexample_a_parallel_that_also_renames_the_names_in_keepvars_renames_them_twice(self):
        renamed = lambda e: C("KeepVars", e[1] + "_1", e[2], e[3]) if e.tag == "KeepVars" else e
        self.assertNotEqual(d4_mismatches(mutate(self.nested(False), renamed), self.nested(True), self.NESTED), [])

    def test_promote_lists_exactly_the_admitted_post_states(self):
        self.assertEqual(d4_mismatches(self.rc(False), self.rc(True), self.RS), [])

    def test_counterexample_a_side_without_the_frame_of_the_other_side(self):
        no_keep = lambda e: C("Conjoin", [f for f in e[1] if f.tag != "KeepVars"]) if e.tag == "Conjoin" else e
        self.assertNotEqual(d4_mismatches(mutate(self.par(False), no_keep), mutate(self.par(True), no_keep), self.PAR), [])

    def test_counterexample_a_side_whose_post_states_keep_the_names_of_the_operand(self):
        no_relabel = lambda e: e[1] if e.tag == "RenameVars" else e
        self.assertNotEqual(d4_mismatches(mutate(self.par(False), no_relabel), mutate(self.par(True), no_relabel), self.PAR), [])

    def test_counterexample_a_put_whose_infinite_rendering_lets_the_other_instances_change(self):
        loose = lambda e: C("Conj", [C("AtLocal", e[2], e[4], e[5]), e[6]]) if e.tag == "PutVars" else e
        self.assertNotEqual(d4_mismatches(self.rc(False), mutate(self.rc(True), loose), self.RS), [])

    def test_counterexample_a_promotion_without_the_frame_of_the_other_state_variables(self):
        no_keep = lambda e: C("Conjoin", [f for f in e[1] if f.tag != "KeepVars"]) if e.tag == "Conjoin" else e
        self.assertNotEqual(d4_mismatches(mutate(self.rc(False), no_keep), mutate(self.rc(True), no_keep), self.RS), [])


def fired(fm, s):
    """The events the finite-mode model fm binds at the state s whose guards hold, each with a post-state."""
    return [(b, t) for src, i, dst in fm.edges if src == s[0] and not isinstance(i, tuple)
            for b in fm.events(i, s) if fm.guard(i, s, b)
            for t in fm.trans(i, s, b)]


def instances(**xs):
    """The value of the dictionary rs of receipts_py: each key with its local state and its n."""
    return fdict({int(k[1:]): (st, fdict({"n": n})) for k, (st, n) in xs.items()})


class PromotedEventsTest(unittest.TestCase):
    """In finite mode, a lifted edge receives the global value of its channel from the channel's input enumerator:
    the pair of the key and the local value, or the key. A local send is tried only for the pairs the input lists."""
    NONE = {"arrive": [], "accept": [], "rs": []}

    def fire(self, inputs, s, channel):
        fm = interpret(ok(ir.promote_all(receipts_py())), {**self.NONE, **inputs})
        return [(b, t) for b, t in fired(fm, s) if (b.event if isinstance(b, Hidden) else b)[0] == channel]

    def test_a_promoted_send_fires_when_the_input_lists_the_key_and_the_sent_value(self):
        s = ("G", instances(k1=("pending", 20)))
        self.assertEqual(self.fire({"accept": [(1, 20)]}, s, "accept"),
                         [(("accept", (1, 20)), ("G", instances(k1=("accepted", 20))))])

    def test_counterexample_a_promoted_send_does_not_fire_when_the_input_lists_other_pairs(self):
        s = ("G", instances(k1=("pending", 20)))
        self.assertEqual(self.fire({"accept": [(1, 10), (2, 20)]}, s, "accept"), [])

    def test_a_lifted_tau_binds_its_key_from_the_input_of_the_dictionary_and_removes_that_instance(self):
        s = ("G", instances(k1=("accepted", 10), k2=("accepted", 20)))
        self.assertEqual(self.fire({"rs": [2]}, s, "rs"), [(Hidden(("rs", 2)), ("G", instances(k1=("accepted", 10))))])

    def test_the_guard_of_a_lifted_tau_reads_the_instance_of_its_key(self):
        s = ("G", instances(k1=("pending", 10), k2=("accepted", 20)))
        self.assertEqual(self.fire({"rs": [1, 2]}, s, "rs"), [(Hidden(("rs", 2)), ("G", instances(k1=("pending", 10))))])


class NestedPromotionTest(unittest.TestCase):
    """Nested Promotion lifts the lifted pattern again: the global value of a box's store is (shelf, (box, weight))."""
    INPUTS = {"install": [1], "retire": [], "take": []}

    def store(self, value):
        fm = interpret(ok(ir.promote_all(shelves_py())), {**self.INPUTS, "store": [value]})
        (_, installed), = fired(fm, fm.init()[0])
        return [(b, t) for b, t in fired(fm, installed) if b[0] == "store"]

    def test_the_channel_of_a_nested_receive_nests_the_outer_key_outside(self):
        self.assertEqual(dict(ok(ir.promote_all(shelves_py())).ir_channels)["store"],
                         C("TyTuple", C("TyName", "ShelfId"), C("TyTuple", C("TyName", "BoxId"), C("TyName", "nat"))))

    def test_a_nested_receive_reads_the_shelf_the_box_and_the_weight_from_the_global_value(self):
        boxes = fdict({7: ("stored", fdict({"weight": 5}))})
        self.assertEqual(self.store((1, (7, 5))), [(("store", (1, (7, 5))), ("G", fdict({1: ("open", fdict({"boxes": boxes}))})))])

    def test_counterexample_the_keys_innermost_first_name_a_shelf_that_is_not_installed(self):
        self.assertEqual(self.store((7, (1, 5))), [])


class SyncTest(unittest.TestCase):
    """A sync names its dictionaries alone: the edge it combines receives the global value into the ID argument name of
    its first dictionary, the identifier the lifted edges of that dictionary receive into."""

    def patterns(self, m, name):
        return [e.e_pattern for e in ok(ir.promote_all(m)).ir_edges if ir.pattern_name(e.e_pattern) == name]

    def test_a_combined_edge_receives_where_the_lifted_edges_of_the_first_dictionary_receive(self):
        self.assertEqual(self.patterns(synced(), "arrive"), [C("Recv", "arrive", "k")])
        self.assertEqual(self.patterns(synced(), "accept"), [C("Recv", "accept", "k")])

    def test_a_combined_edge_receives_into_the_id_argument_name_its_first_dictionary_declares(self):
        m = synced()
        (i, p), b = m.ir_promotes
        self.assertEqual(self.patterns(replace(m, ir_promotes=[(i, replace(p, p_id_param="r")), b]), "accept"),
                         [C("Recv", "accept", "r")])

    def test_counterexample_the_id_argument_name_of_a_later_dictionary_names_no_combined_edge(self):
        m = synced()
        self.assertEqual(self.patterns(replace(m, ir_syncs=[(c, ["audits", "receipts"]) for c, ds in m.ir_syncs]), "accept"),
                         [C("Recv", "accept", "j")])


class SyncedConstrainTest(unittest.TestCase):
    """A constrain on a synced event reads the key of each dictionary of the sync, by the ID argument name of the promote
    that moves it in the state of the constrain's own promote."""

    def constrained(self, form, guard, prm, at=0, names=("k", "j")):
        """synced() with the constrain on the promote at, the ID arguments of the receipts and the audits named names."""
        m = synced()
        ps = [(i, replace(p, p_id_param=x, p_constrains=[])) for (i, p), x in zip(m.ir_promotes, names)]
        i, p = ps[at]
        ps[at] = i, replace(p, p_constrains=[(form, glue.parse(guard, prm=prm))])
        return replace(m, ir_promotes=ps)

    def last(self, m, name="accept"):
        e, = [e for e in ok(ir.promote_all(m)).ir_edges if ir.pattern_name(e.e_pattern) == name]
        return e.e_pattern, e.e_guard

    def test_the_guard_reads_the_keys_of_both_dictionaries(self):
        held = C("Opaque", [C("Sub", C("Fst", C("RecvVar", "k"))), C("Text", " == "), C("Sub", C("Snd", C("RecvVar", "k")))])
        for at in (0, 1):
            with self.subTest(promote=at):
                p, g = self.last(self.constrained(C("CEvent", "accept"), "k == j", ["k", "j"], at))
                self.assertEqual(p, C("Recv", "accept", "k"))
                self.assertIn(str(held), str(g))

    def test_the_glue_reads_the_key_of_the_other_dictionary_in_the_guard_on_a_synced_event_alone(self):
        def read(form):
            m = self.constrained(form, "k == j", ["k", "j"])
            return load_ir(ir_json(m)).ir_promotes[0][1].p_constrains[0][1]
        both = glue.parse("k == j", prm=["k", "j"])
        self.assertEqual(read(C("CEvent", "accept")), both)
        self.assertEqual(read(C("CBind", "arrive", "v")), glue.parse("k == j", prm=["k"]))  # arrive moves a receipt alone
        self.assertEqual(read(C("CTau")), glue.parse("k == j", prm=["k"]))

    def test_a_name_the_promote_shares_with_another_is_its_own_key(self):
        for at, key in ((0, "Fst"), (1, "Snd")):
            with self.subTest(promote=at):
                _, g = self.last(self.constrained(C("CEvent", "accept"), "k > 0", ["k"], at, names=("k", "k")))
                self.assertIn(str(C("Opaque", [C("Sub", C(key, C("RecvVar", "k"))), C("Text", " > 0")])), str(g))

    def test_a_name_two_other_dictionaries_share_is_an_error_when_the_guard_reads_it(self):
        def unclear(guard, dicts, form=C("CEvent", "e")):
            return ir.constrain_key_unclear([("e", dicts)], "a", ("k", [("b", "j"), ("c", "j")], form, glue.parse(guard, prm=["k", "j"])))
        self.assertTrue(unclear("j > 0", ["a", "b", "c"]))
        self.assertFalse(unclear("k > 0", ["a", "b", "c"]))
        self.assertFalse(unclear("j > 0", ["a", "b"]))
        self.assertFalse(unclear("j > 0", ["a", "b", "c"], C("CBind", "e", "j")))

    def test_counterexample_on_an_event_of_one_dictionary_the_names_may_be_alike(self):
        self.assertEqual(ir.promote_all(self.constrained(C("CBind", "arrive", "v"), "k > 0", ["k"], names=("k", "k"))).tag, "Ok")

    def test_the_other_key_is_the_one_named_in_the_state_of_the_constrain(self):
        # The audits are named j in running and h in paused; the constrain of the receipts of paused reads h.
        m = self.constrained(C("CEvent", "accept"), "0 == 0", [])
        (i, p), (j, q) = m.ir_promotes
        paused = [("paused", replace(m.ir_states[0][1], st_name="Paused")), ("pausedReceipts", State("receipts", "paused", [])),
                  ("pausedAudits", State("audits", "paused", []))]
        cs = [(C("CEvent", "accept"), glue.parse("k == h", prm=["k", "h"]))]
        m = replace(m, ir_states=m.ir_states + paused, ir_promotes=[
            (i, replace(p, p_constrains=[])), (j, q), ("pausedReceipts", replace(p, p_parent="paused", p_ir=None, p_constrains=cs)),
            ("pausedAudits", replace(q, p_parent="paused", p_ir=None, p_id_param="h"))])
        self.assertEqual(load_ir(ir_json(m)).ir_promotes[2][1].p_constrains, cs)
        es = [e for e in ok(ir.promote_all(m)).ir_edges if ir.pattern_name(e.e_pattern) == "accept"]
        held = C("Opaque", [C("Sub", C("Fst", C("RecvVar", "k"))), C("Text", " == "), C("Sub", C("Snd", C("RecvVar", "k")))])
        self.assertEqual([e.e_src for e in es], ["running", "paused"])
        for e in es:
            self.assertIn(str(held), str(e.e_guard))


class LiftedNameTest(unittest.TestCase):
    """A lifted event receives on the channel of its name, so an event of the enclosing diagram without a value and of
    the same name is an error: the promoted diagram would have the name both as an event and as a channel."""

    def enclosing(self, event):
        """The receipts whose enclosing diagram has the event without a value as an edge of its own."""
        m = receipts_py()
        return replace(m, ir_edges=[edge([], "running", "running", event, C("EvName", event), TRUE, TRUE)])

    def test_an_event_of_the_enclosing_diagram_named_as_a_lifted_event_is_an_error(self):
        self.assertEqual(ir.promote_all(self.enclosing("accept")), ir.err("an event and a channel share a name"))

    def test_the_same_in_a_local_diagram_is_an_error(self):
        m = enclosed(self.enclosing("accept"))
        self.assertEqual(ir.promote_all(m), ir.err("an event and a channel share a name"))

    def test_counterexample_an_event_of_another_name_promotes(self):
        self.assertEqual(ir.promote_all(self.enclosing("rest")).tag, "Ok")


class DictionaryNameTest(unittest.TestCase):
    """A lifted tau receives the key on the channel of its dictionary's name, so a dictionary named as a channel of
    the enclosing or of the local diagram is an error."""

    def named(self, d, channels=()):
        m = receipts_py()
        (i, p), = m.ir_promotes
        return replace(m, ir_channels=list(channels), ir_promotes=[(i, replace(p, p_dict=d))])

    def test_a_dictionary_named_as_a_channel_of_its_local_diagram_is_an_error(self):
        self.assertEqual(ir.promote_all(self.named("accept")), ir.err("a dictionary and a channel share a name"))

    def test_a_dictionary_named_as_a_channel_of_the_enclosing_diagram_is_an_error(self):
        self.assertEqual(ir.promote_all(self.named("rs", [("rs", C("TyName", "Key"))])), ir.err("a dictionary and a channel share a name"))

    def test_counterexample_a_dictionary_named_apart_from_every_channel_promotes_with_its_channel(self):
        self.assertIn(("rs", C("TyName", "Key")), ok(ir.promote_all(self.named("rs"))).ir_channels)


class KeyTypesTest(unittest.TestCase):
    """Two promoted diagrams whose dictionaries have different key types compose: each lifted tau receives its key on
    the channel of its own dictionary's name, whose type is that dictionary's key type."""

    def receipts_as(self, d, key, suffix):
        """ir_examples.receipts without its constrain, with the dictionary d of the key type key, and its local events
        renamed with suffix."""
        def renamed(e):
            if e.tag in ("EvName", "Chan", "Recv", "Send"):
                return C(e.tag, e[1] + suffix, *e[2:])
            return e
        m = ir_examples.receipts()
        (i, p), = m.ir_promotes
        L = p.p_ir
        L = replace(L, l_channels=[(c + suffix, t) for c, t in L.l_channels],
                    l_starts=[replace(s, ls_pattern=renamed(s.ls_pattern)) for s in L.l_starts],
                    l_edges=[replace(e, e_pattern=renamed(e.e_pattern)) for e in L.l_edges],
                    l_ends=[replace(e, le_pattern=renamed(e.le_pattern)) for e in L.l_ends])
        return ok(ir.promote_all(replace(m, ir_promotes=[(i, replace(p, p_dict=d, p_id_type=C("TyName", key), p_ir=L,
                                                                p_constrains=[]))])))

    def test_two_promoted_diagrams_whose_dictionaries_have_different_key_types_compose(self):
        r = ir.parallel([], self.receipts_as("receipts", "ReceiptId", ""), self.receipts_as("orders", "OrderId", "_b"))
        self.assertEqual(r.tag, "Ok")
        self.assertTrue({("receipts", C("TyName", "ReceiptId")), ("orders", C("TyName", "OrderId"))} <= set(r[1].ir_channels))

    def test_counterexample_the_taus_lifted_onto_one_channel_tau_clash_on_its_type(self):
        def one_tau(m, d):
            def lifted(e):
                o = ir.inner_pattern(e)
                return C("Tau", C("Some", C("Recv", "tau", o[2]))) if e.tag == "Tau" and o[:2] == ("Recv", d) else e
            return replace(m, ir_channels=[("tau" if c == d else c, t) for c, t in m.ir_channels],
                           ir_edges=[replace(e, e_pattern=lifted(e.e_pattern)) for e in m.ir_edges])
        a = one_tau(self.receipts_as("receipts", "ReceiptId", ""), "receipts")
        b = one_tau(self.receipts_as("orders", "OrderId", "_b"), "orders")
        self.assertEqual(ir.parallel([], a, b), ir.err("channel type mismatch"))


class SyncKeyNameTest(unittest.TestCase):
    """A synced edge receives the global value into the ID argument name of the first dictionary, whatever that name is: the
    names lift_synced_edges gives to the local receives on the way are apart from it."""

    def guard_of_arrive(self, x):
        """The guard of the edge that arrive synced of two dictionaries gives, the first with the ID argument name x."""
        m = ir_examples.receipts()
        (i, p), = m.ir_promotes
        p = replace(p, p_constrains=[])
        ps = [(i, replace(p, p_id_param=x)), ("runningCopies", replace(p, p_dict="copies", p_id_param="j"))]
        m = ok(ir.promote_all(replace(m, ir_promotes=ps, ir_syncs=[(c, ["receipts", "copies"]) for c in ("arrive", "accept", "remove")])))
        e, = [e for e in m.ir_edges if ir.pattern_name(e.e_pattern) == "arrive"]
        self.assertEqual(e.e_pattern, C("Recv", "arrive", x))
        return e.e_guard

    def test_the_guard_reads_the_keys_whatever_the_id_argument_name(self):
        for x in ("v", "v_1", "v_2", "v_v_1", "k_1"):
            with self.subTest(name=x):
                self.assertEqual(ir.subst_recv_vars([(x, C("RecvVar", "k"))], self.guard_of_arrive(x)), self.guard_of_arrive("k"))


class DictionaryKeyTypeTest(unittest.TestCase):
    """The blocks of one dictionary, moved in two states, agree on its key type."""

    def test_counterexample_blocks_that_disagree_on_the_key_type_are_an_error(self):
        m = DictionaryBlocksTest().receipts_in_two_states("Receipt")
        (i, p), (j, q) = m.ir_promotes
        m = replace(m, ir_promotes=[(i, p), (j, replace(q, p_id_type=C("TyName", "OtherId")))])
        self.assertEqual(ir.promote_all(m), ir.err("the blocks of a dictionary disagree on the key type"))


if __name__ == "__main__":
    unittest.main()
