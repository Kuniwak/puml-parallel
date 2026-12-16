import unittest
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TAU
from examples import coin_box as m, shop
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
        assert shop.label(first[0][0])[0] == "(Idle, C0) --> (Idle, C1) : coin!3 ; (x > 0 and n + x <= 3) and (true) ; n' = n + x"
        nxt = {(b, t) for _, b, t in step(shop, first[0][2])}
        assert (("vend",), (("Done", 1), ("C2",))) in nxt and (TAU, (("Idle", 0), ("C1",))) in nxt
        assert terminates(shop, (("Done", 1), ("C2",))) and not terminates(shop, (("Done", 1), ("C1",)))

        # Both sides receive: the composition's input alone decides the values, whichever side is left.
        def receiver(name):
            return Model(init=lambda: [("A",)], states=["A", "B"], decl=lambda sid: [], state_id=lambda s: s[0],
                         edges=[("A", name, "B")], label=lambda e: (name, ("coin", "?")), inputs={"coin": [7]},
                         guard=lambda e, s, b: True, leaves=lambda e, s, b: [], guard_tree=lambda e: And(()),
                         guard_json=lambda e, js: True, trans=lambda e, s, b: [("B",)])
        l, r = receiver("l"), receiver("r")
        lr, rl = compose(l, r, {"coin"}, {"coin": [5, 6]}), compose(r, l, {"coin"}, {"coin": [5, 6]})
        assert [b for _, b, _ in step(lr, lr.init()[0])] == [("coin", 5), ("coin", 6)]
        assert [b for _, b, _ in step(rl, rl.init()[0])] == [("coin", 5), ("coin", 6)]


if __name__ == '__main__':
    unittest.main()
