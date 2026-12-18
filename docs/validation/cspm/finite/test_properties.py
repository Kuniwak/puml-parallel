"""The safety and liveness properties CSPM_ja.md's fragment is for, each written as FDR's users write it, and the
diagram csdfcspmir makes of it: a mutual exclusion and a bounded buffer (traces), a request answered by its own value
(stable failures), and a deadlock-free process to refine (stable failures). Each case is checked with the edges the
property gives and, as a counterexample, the behaviour it rules out. Together they need channels with a type of
integers, the send field !e, the receive field ?x and the nondeterministic receive field $x, and nothing more."""
import unittest

import load  # noqa: F401  (the import path)
from csdfcspmir import csdfcspmir


def label(p):
    return {"EVENT": lambda: p["name"], "CHAN": lambda: "%s.%s" % (p["name"], p["literal"][0]),
            "TAU": lambda: "tau"}[p["type"]]()


class Diagram:
    """The IR csdfcspmir writes for process of script, read as a labelled transition system over the state names."""

    def __init__(self, script, process):
        self.m = csdfcspmir(script, process, ["isabelle", "python"], int_type=["int", "int"])
        n = {s: v["name"] for s, v in self.m["states"].items()}
        self.start = n["s0"]
        self.edges = [(n[e["src"]], label(e["pattern"]), n[e["dst"]]) for e in self.m["edges"]]

    def offers(self, s):
        return sorted(a for x, a, _ in self.edges if x == s)

    def after(self, s, a):
        return [y for x, b, y in self.edges if x == s and b == a]

    def traces(self, n):
        """The traces of at most n visible events (no τ in these properties but DF's)."""
        out, frontier = {()}, {((), self.start)}
        for _ in range(n):
            frontier = {(t + (a,), y) for t, s in frontier for x, a, y in self.edges if x == s and a != "tau"}
            out |= {t for t, _ in frontier}
        return out


MUTEX = """
channel enter, leave : {0..1}
MUTEX = enter?i -> leave!i -> MUTEX
"""

BUFFER = """
channel left, right : {0..1}
B0 = left?x -> B1(x)
B1(x) = right!x -> B0 [] left?y -> B2(x, y)
B2(x, y) = right!x -> B1(y)
"""

SERVER = """
channel req, resp : {0..2}
SERVER = req?x -> resp!x -> SERVER
"""

DF = """
channel a
channel c : {0..1}
DF = (a -> DF) |~| (c$x -> DF)
"""


class MutualExclusionTest(unittest.TestCase):
    """A trace specification: after enter.i, nobody enters until i leaves."""

    def test_either_process_may_enter_and_only_it_leaves_next(self):
        d = Diagram(MUTEX, "MUTEX")
        self.assertEqual(d.offers("MUTEX"), ["enter.0", "enter.1"])
        self.assertEqual(d.offers(d.after("MUTEX", "enter.1")[0]), ["leave.1"])

    def test_counterexample_no_trace_has_two_enters_in_a_row_or_a_leave_of_another(self):
        ts = Diagram(MUTEX, "MUTEX").traces(4)
        self.assertNotIn(("enter.0", "enter.1"), ts)
        self.assertNotIn(("enter.0", "leave.1"), ts)
        self.assertIn(("enter.0", "leave.0", "enter.1", "leave.1"), ts)


class BoundedBufferTest(unittest.TestCase):
    """A trace specification: a FIFO buffer of two places; the process arguments keep the values in order."""

    def test_the_states_are_the_contents_and_the_buffer_is_first_in_first_out(self):
        d = Diagram(BUFFER, "B0")
        self.assertEqual(len(d.m["states"]), 1 + 2 + 4)
        self.assertIn(("left.0", "left.1", "right.0", "right.1"), d.traces(4))

    def test_counterexample_no_third_value_is_taken_and_none_overtakes(self):
        d = Diagram(BUFFER, "B0")
        self.assertEqual(d.offers("B2(0, 1)"), ["right.0"])
        self.assertNotIn(("left.0", "left.1", "right.1"), d.traces(3))


class RequestResponseTest(unittest.TestCase):
    """A stable-failures specification: after req.x the process is stable and refuses no resp.x."""

    def test_after_a_request_the_only_offer_is_its_own_response_and_it_is_stable(self):
        d = Diagram(SERVER, "SERVER")
        s = d.after("SERVER", "req.2")[0]
        self.assertEqual(d.offers(s), ["resp.2"])

    def test_counterexample_no_response_without_a_request_and_none_of_another_value(self):
        ts = Diagram(SERVER, "SERVER").traces(2)
        self.assertNotIn(("resp.0",), ts)
        self.assertNotIn(("req.1", "resp.2"), ts)


class DeadlockFreedomTest(unittest.TestCase):
    """DF [F= P says P is deadlock free when DF offers in each stable state one event and chooses it internally."""

    def stable(self, d):
        return {s for s, _, _ in d.edges} - {s for s, a, _ in d.edges if a == "tau"}

    def test_each_stable_state_offers_exactly_one_event_and_every_event_is_reached(self):
        d = Diagram(DF, "DF")
        self.assertEqual(sorted(d.offers(s)[0] for s in self.stable(d)), ["a", "c.0", "c.1"])
        self.assertTrue(all(len(d.offers(s)) == 1 for s in self.stable(d)))

    def test_counterexample_the_receive_field_offers_every_value_at_once_and_so_is_no_df(self):
        d = Diagram(DF.replace("$", "?"), "DF")
        self.assertIn(["c.0", "c.1"], [d.offers(s) for s in self.stable(d)])


if __name__ == "__main__":
    unittest.main()
