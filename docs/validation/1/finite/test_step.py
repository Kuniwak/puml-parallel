import unittest
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from dataclasses import replace
from model import TAU, TICK, Hidden, components, internal, out_edges, no_leaf_texts
from examples import coin_box as m, shop, receipts
from step import step, terminates
from model import Model, And
from compose import compose


class TestStep(unittest.TestCase):
    def test_step(self):

        assert step(m, ("Idle", 0)) == [("e_coin", ("coin", 1), ("Idle", 1)), ("e_coin", ("coin", 2), ("Idle", 2))]
        assert step(m, ("Idle", 3)) == [("e_vend", ("vend",), ("Done", 1)), ("e_refund", TAU, ("Idle", 0))]
        assert step(m, ("Done", 1)) == [] and terminates(m, ("Done", 1))

        # The composition: coin!3 meets coin?x and binds x := 3 although the coin box samples [1, 2].
        s0 = shop.init()[0]
        first = step(shop, s0)
        assert [(b, t) for _, b, t in first] == [(("coin", 3), (("Idle", 3), ("C1",)))]
        # A synchronised edge has one name: its written form after composition.
        assert shop.name(first[0][0]) == "(Idle, C0) --> (Idle, C1) : coin!3 ; (x > 0 and n + x <= 3) and (true) ; n' = n + x"
        nxt = {(b, t) for _, b, t in step(shop, first[0][2])}
        assert (("vend",), (("Done", 1), ("C2",))) in nxt and (TAU, (("Idle", 0), ("C1",))) in nxt
        assert terminates(shop, (("Done", 1), ("C2",))) and not terminates(shop, (("Done", 1), ("C1",)))

        # Both sides receive: the composition's input alone decides the values, whichever side is left.
        def receiver(name):
            return Model(init=lambda: [("A",)], state_id=lambda s: s[0],
                         edges=[("A", name, "B")], name=lambda e: name, pattern=lambda e: ("coin", "?"), inputs={"coin": [7]},
                         guard=lambda e, s, b: True, leaves=lambda e, s, b: [], leaf_texts=no_leaf_texts, guard_tree=lambda e: And(()),
                         trans=lambda e, s, b: [("B",)])
        l, r = receiver("l"), receiver("r")
        lr, rl = compose(l, r, {"coin"}, {"coin": [5, 6]}), compose(r, l, {"coin"}, {"coin": [5, 6]})
        assert [b for _, b, _ in step(lr, lr.init()[0])] == [("coin", 5), ("coin", 6)]
        assert [b for _, b, _ in step(rl, rl.init()[0])] == [("coin", 5), ("coin", 6)]

    def test_promoted(self):
        # A promoted edge receives the pair of the key and the local value from the input of its channel.
        s0 = receipts.init()[0]
        assert [b for _, b, _ in step(receipts, s0)] == [
            ("arrive", (1, 10)), ("arrive", (1, 20)), ("arrive", (2, 10)), ("arrive", (2, 20))]
        # A promoted send fires for the listed pair whose value is the instance's own; the guard rejects the others.
        s1 = ("G", ((1, ("pending", 20)),))
        assert [(e, b) for e, b, _ in step(receipts, s1) if e == "r_accept"] == [("r_accept", ("accept", (1, 20)))]
        # A counterexample: an input that lists no pair with the instance's value tries none.
        unlisted = replace(receipts, inputs={**receipts.inputs, "accept": [(1, 10), (2, 20)]})
        assert [b for e, b, _ in step(unlisted, s1) if e == "r_accept"] == []
        # The send's value depends on the instance: each key fires with its own value.
        s2 = ("G", ((1, ("pending", 10)), (2, ("pending", 20))))
        assert [b for e, b, _ in step(receipts, s2) if e == "r_accept"] == [("accept", (1, 10)), ("accept", (2, 20))]
        # The lifted tau is internal; it receives its key on the channel rs, from the input of rs.
        s3 = ("G", ((1, ("accepted", 20)),))
        assert [(b, t) for e, b, t in step(receipts, s3) if e == "r_done"] == [(Hidden(("rs", 1)), ("G", ()))]
        assert internal(Hidden(("rs", 1))) and not internal(("rs", 1))
        only_two = replace(receipts, inputs={**receipts.inputs, "rs": [2]})
        assert [b for e, b, _ in step(only_two, s3) if e == "r_done"] == []

    def test_the_parts_are_free_outside_their_preconditions(self):
        """trans where the guard is false or for ✓, and send on an edge without a send field, give any value."""
        lax = replace(m, trans=lambda e, s, b: m.trans(e, s, b) if b != TICK and m.guard(e, s, b) else [("Done", s[1] + 1)],
                      send=lambda e, s: 99)
        for s in (("Idle", 0), ("Idle", 2), ("Idle", 3), ("Done", 1)):
            self.assertEqual(step(lax, s), step(m, s))
        # A counterexample: a step that uses the transitions whatever the guard gives post-states the guard forbids.
        s0 = ("Idle", 0)
        unguarded = [(e, b, t) for e in out_edges(lax, s0)
                     for b in lax.events(e, s0) if b != TICK for t in lax.trans(e, s0, b)]
        self.assertNotEqual(unguarded, step(m, s0))

    def test_the_step_uses_the_components_alone(self):
        for s in (("Idle", 0), ("Idle", 3), ("Done", 1)):
            self.assertEqual(step(components(m), s), step(m, s))
            self.assertEqual(terminates(components(m), s), terminates(m, s))


if __name__ == '__main__':
    unittest.main()
