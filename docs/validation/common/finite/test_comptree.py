"""A composition tree lists names, as the command pipeline takes them (COMPOSITION_TREE_ja.md, S-272e04c0): the tree
and the pipeline given the same names accept the same input and give the same value.

Counterexample: a tree whose elements state the kind of each name (an event or a channel) refuses a name stated as
the wrong kind, which the pipeline accepts."""
import unittest

import load  # noqa: F401  (the import path)
import ir
from comptree import evaluate
from ir_examples import coin_box_py, customer_py

MODELS = {"A.puml": coin_box_py(), "B.puml": customer_py()}


def tree(events, sync):
    return {"op": "HIDE", "events": events,
            "proc": {"op": "GENERALISED_PARALLEL", "sync": sync,
                     "procs": [{"op": "REFER", "path": "A.puml"}, {"op": "REFER", "path": "B.puml"}]}}


def pipeline(events, sync):
    """csdfirparallel -sync then csdfirhide -events (IR_COMMANDS_ja.md)."""
    p = ir.with_field_types(lambda ms: ir.parallel_all(sync, ms[0], ms[1:]), [MODELS["A.puml"], MODELS["B.puml"]])
    return ir.with_field_types(lambda ms: ir.hide(events, *ms), [p[1]]) if p.tag == "Ok" else p


def kinded(t, refer):
    """The counterexample: elements {"type": "EVENT" | "CHANNEL", "name": n}, a name of the other kind refused."""
    def kind_ok(m, x):
        channels = {c for c, _ in m.ir_channels}
        return (x["name"] in channels) == (x["type"] == "CHANNEL")
    if t["op"] == "REFER":
        return ir.ok(refer(t["path"]))
    if t["op"] == "HIDE":
        p = kinded(t["proc"], refer)
        if p.tag == "Ok" and not all(kind_ok(p[1], x) for x in t["events"]):
            return ir.err("a name of the other kind")
        return ir.hide([x["name"] for x in t["events"]], p[1]) if p.tag == "Ok" else p
    ps = [kinded(p, refer)[1] for p in t["procs"]]
    if not all(any(kind_ok(m, x) for m in ps) for x in t["sync"]):
        return ir.err("a name of the other kind")
    return ir.parallel_all([x["name"] for x in t["sync"]], ps[0], ps[1:])


class CompositionTreeTest(unittest.TestCase):
    def test_the_tree_and_the_pipeline_given_the_same_names_give_the_same_value(self):
        for events, sync in [(["vend"], ["coin", "vend"]), ([], ["coin"]), (["coin"], ["coin", "vend"]),
                             (["nothing"], ["coin"]), ([], ["nothing"])]:
            with self.subTest(events=events, sync=sync):
                self.assertEqual(evaluate(tree(events, sync), MODELS.get), pipeline(events, sync))

    def test_a_rename_gives_one_diagram_twice_with_names_of_its_own(self):
        refer = {"op": "REFER", "path": "A.puml"}
        other = {"op": "RENAME", "map": [{"from": "coin", "to": "coin_b"}, {"from": "vend", "to": "vend_b"}], "proc": refer}
        both = {"op": "GENERALISED_PARALLEL", "sync": [], "procs": [refer, other]}
        a = MODELS["A.puml"]
        self.assertEqual(evaluate(both, MODELS.get),
                         ir.parallel_all([], a, [ir.rename([("coin", "coin_b"), ("vend", "vend_b")], a)[1]]))
        self.assertEqual([c for c, _ in evaluate(both, MODELS.get)[1].ir_channels], ["coin", "coin_b"])

    def test_counterexample_a_tree_that_states_kinds_refuses_a_name_the_pipeline_accepts(self):
        wrong = tree([{"type": "EVENT", "name": "coin"}], [{"type": "CHANNEL", "name": "coin"}])
        self.assertEqual(pipeline(["coin"], ["coin"]).tag, "Ok")
        self.assertEqual(kinded(wrong, MODELS.get).tag, "Err")


if __name__ == "__main__":
    unittest.main()
