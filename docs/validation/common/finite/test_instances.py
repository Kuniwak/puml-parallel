"""The components on the instances of a promoted diagram (model_instances of Model_Spec): the instance enumerator, the
instance setter and the move enumerator, as interpret writes them from the moves of the edges."""
import unittest
from dataclasses import replace

import load  # noqa: F401  (the import path)
import ir
from glue import interpret, lts
from ir_examples import coin_box_py, receipts_py, shelves_py

RECEIPTS = {"arrive": [(k, v) for k in (1, 2) for v in (10, 20)], "accept": [(k, v) for k in (1, 2) for v in (10, 20)]}
SHELVES = {"install": [1, 2], "store": [(s, (b, 3)) for s in (1, 2) for b in ("x", "y")], "take": [(s, b) for s in (1, 2) for b in ("x", "y")],
           "retire": [1, 2]}


def promoted(m, inputs):
    known = {c: [] for c, _ in ir.promote(m)[1].m_channels}
    return interpret(ir.promote(m)[1], {**known, **inputs})


def models():
    return {"receipts": promoted(receipts_py(), RECEIPTS), "shelves": promoted(shelves_py(), SHELVES)}


def reachable(m):
    init, steps = lts(m)
    return init | {t for _, _, t in steps if t is not None}


def transitions(m):
    return [(s, e, b, t) for s in reachable(m) for src, e, dst in m.edges if src == m.state_id(s) and dst is not None
            for b in m.events(e, s) if m.guard(e, s, b) for t in m.trans(e, s, b)]


def misplaced(m):
    """The transitions that do not find or leave an instance they move where moves says (moves_src and moves_dst)."""
    at = lambda s, p: dict(m.instances(s)).get(p, (None,))[0]
    return [(s, e, b, t) for s, e, b, t in transitions(m) for p, q, q2 in m.moves(e, b) if (at(s, p), at(t, p)) != (q, q2)]


def related(p, p2):
    n = min(len(p), len(p2))
    return p[:n] == p2[:n]


class InstancesTest(unittest.TestCase):
    def test_the_instances_are_those_of_every_dictionary_the_moves_go_through(self):
        m = models()["shelves"]
        paths = {tuple(d for d, _ in p) for s in reachable(m) for p, _ in m.instances(s)}
        self.assertEqual({len(p) for p in paths}, {1, 2})
        for s in reachable(m):
            self.assertEqual(len(dict(m.instances(s))), len(m.instances(s)))

    def test_a_transition_finds_and_leaves_its_instances_where_the_moves_say(self):
        for name, m in models().items():
            with self.subTest(model=name):
                self.assertTrue(any(m.moves(e, b) for _, e, b, _ in transitions(m)))
                self.assertEqual(misplaced(m), [])

    def test_counterexample_moves_that_leave_an_instance_elsewhere_are_found(self):
        m = models()["receipts"]
        still = replace(m, moves=lambda e, b: [(p, q, q) for p, q, _ in m.moves(e, b)])
        self.assertNotEqual(misplaced(still), [])

    def test_an_instance_is_replaced_and_the_others_stay(self):
        for name, m in models().items():
            with self.subTest(model=name):
                states = reachable(m)
                seen = {(tuple(d for d, _ in p), x) for s in states for p, x in m.instances(s)}
                tried = 0
                for _, e, b, s in transitions(m):
                    for p, _, _ in m.moves(e, b):
                        here = dict(m.instances(s))
                        if len(p) > 1 and p[:-1] not in here:
                            continue
                        for y in [None] + [x for names, x in seen if names == tuple(d for d, _ in p)]:
                            t = m.put(p, y, s)
                            after = dict(m.instances(t))
                            tried += 1
                            self.assertEqual((m.state_id(t), after.get(p)), (m.state_id(s), y))
                            apart = lambda i: {j: x for j, x in i.items() if not related(j, p)}
                            self.assertEqual(apart(after), apart(here))
                self.assertGreater(tried, 0)

    def test_a_diagram_drawn_without_promotion_has_no_instance(self):
        m = interpret(coin_box_py(), {"coin": [1, 2]})
        self.assertEqual({(tuple(m.instances(s)), tuple(m.moves(e, b))) for s, e, b, _ in transitions(m)}, {((), ())})


if __name__ == "__main__":
    unittest.main()
