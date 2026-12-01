"""determine: the equalities of a guard that bind a field, read in the
guard's order."""
import json
import unittest

from csdfbmc.determine import Bind, Keyed, Witness, blocked, decides_early, determine, draws, keyed, part_reads, place, witness
from csdfbmc.model import App, Bound, Builtin, Exists, Field, Free, Index, Lit


def eq(x, y):
    return Builtin("eq", (x, y))


def other(*names):
    """A conjunct that reads names and binds nothing."""
    return Builtin("at", tuple(Free(n) for n in names), states=("s",))


def reads(*terms):
    """A conjunct that reads terms and binds nothing."""
    return Builtin("in", terms)


def part(f, k):
    return Index(Free(f), Lit(json.dumps(k)))


def part2(f, k, j):
    return Index(part(f, k), Lit(json.dumps(j)))


V, W, N, K = Free("v"), Free("w"), Free("n"), Free("k")


class DetermineTest(unittest.TestCase):
    def test_the_equalities_that_bind_a_field_by_their_places(self):
        tests = {
            "an equality over the state": ([eq(V, N)], {0: Bind("v", (), N)}),
            "either side": ([eq(N, V)], {0: Bind("v", (), N)}),
            "after a conjunct over the state": ([other("n"), eq(V, N)], {1: Bind("v", (), N)}),
            "after a conjunct over a later field": ([other("w"), eq(V, N)], {1: Bind("v", (), N)}),
            "after a conjunct that reads the field": ([other("v"), eq(V, N)], {1: Bind("v", (), N)}),
            "a field read before, bound": ([other("w"), eq(V, W)], {1: Bind("w", (), V)}),
            "a term over the field itself": ([eq(V, Index(V, N))], {}),
            "a term over a value after the step": ([eq(V, Free("n", primed=True))], {}),
            "a term over an unknown name": ([eq(V, Free("z"))], {}),
            "two fields, the later bound to the earlier": ([eq(V, W)], {0: Bind("w", (), V)}),
            "the first equality of a field": ([eq(V, N), eq(V, W)], {0: Bind("v", (), N), 1: Bind("w", (), V)}),
            "a field bound reads as bound": ([eq(V, N), eq(W, V)], {0: Bind("v", (), N), 1: Bind("w", (), V)}),
            "parts": ([eq(part("v", "x"), N), eq(part("v", "y"), N)],
                      {0: Bind("v", ("x",), N), 1: Bind("v", ("y",), N)}),
            "parts apart by a conjunct over others": ([eq(part("v", "x"), N), other("n", "w"), eq(part("v", "y"), N)],
                                                      {0: Bind("v", ("x",), N), 2: Bind("v", ("y",), N)}),
            "a part after a conjunct that reads the field": ([eq(part("v", "x"), N), other("v"), eq(part("v", "y"), N)],
                                                             {0: Bind("v", ("x",), N), 2: Bind("v", ("y",), N)}),
            "parts written as fields": ([eq(Field(V, "x"), N), eq(part("v", "y"), N)],
                                        {0: Bind("v", ("x",), N), 1: Bind("v", ("y",), N)}),
            "a key bound once": ([eq(part("v", "x"), N), eq(part("v", "x"), N)], {0: Bind("v", ("x",), N)}),
            "the whole after its parts": ([eq(part("v", "x"), N), eq(V, N)], {0: Bind("v", ("x",), N)}),
            "a part over another part": ([eq(part("v", "y"), Index(N, part("v", "x")))], {0: Bind("v", ("y",), Index(N, part("v", "x")))}),
            "a part over itself": ([eq(part("v", "x"), Index(N, part("v", "x")))], {}),
            "a part after a conjunct that reads another part": ([reads(part("v", "x")), eq(part("v", "y"), N)],
                                                                 {1: Bind("v", ("y",), N)}),
            "a part after a conjunct that reads it": ([reads(part("v", "x")), eq(part("v", "x"), N)], {1: Bind("v", ("x",), N)}),
            "a part a binding read before": ([eq(part("v", "y"), part("v", "x")), eq(part("v", "x"), N)],
                                             {0: Bind("v", ("y",), part("v", "x"))}),
            "the whole after a conjunct that reads a part": ([reads(part("v", "x")), eq(V, N)], {1: Bind("v", (), N)}),
            "a field a binding read before": ([eq(W, V), eq(V, N)], {0: Bind("w", (), V)}),
            "a part of a part": ([eq(part2("v", "x", "y"), N)], {0: Bind("v", ("x", "y"), N)}),
            "a part of a part written as fields": ([eq(Field(Field(V, "x"), "y"), N)], {0: Bind("v", ("x", "y"), N)}),
            "parts of a part": ([eq(part2("v", "x", "y"), N), eq(part2("v", "x", "z"), N), eq(part("v", "u"), N)],
                                {0: Bind("v", ("x", "y"), N), 1: Bind("v", ("x", "z"), N), 2: Bind("v", ("u",), N)}),
            "a part of a part over another": ([eq(part2("v", "x", "y"), part2("v", "x", "z"))],
                                              {0: Bind("v", ("x", "y"), part2("v", "x", "z"))}),
            "a part of a part over the part": ([eq(part2("v", "x", "y"), Index(N, part("v", "x")))], {}),
            "a part after a part of it": ([eq(part2("v", "x", "y"), N), eq(part("v", "x"), N)], {0: Bind("v", ("x", "y"), N)}),
            "a part of a part after the part": ([eq(part("v", "x"), N), eq(part2("v", "x", "y"), N)], {0: Bind("v", ("x",), N)}),
            "a part of a part a binding read before": ([eq(part("v", "u"), part2("v", "x", "y")), eq(part2("v", "x", "y"), N)],
                                                       {0: Bind("v", ("u",), part2("v", "x", "y"))}),
            "a part of a part a binding before reads the part of": ([eq(part("v", "u"), part("v", "x")), eq(part2("v", "x", "y"), N)],
                                                                   {0: Bind("v", ("u",), part("v", "x"))}),
            "three keys deep": ([eq(Index(part2("v", "x", "y"), Lit(json.dumps("z"))), N)], {0: Bind("v", ("x", "y", "z"), N)}),
            "a part of a part with a key not literal": ([eq(Index(part("v", "x"), N), N)], {}),
        }
        for name, (guard, want) in tests.items():
            with self.subTest(name):
                # Execute
                got = determine(tuple(guard), ["v", "w"], {"n"}, frozenset())

                # Assert
                self.assertEqual(want, got)

    def test_a_field_ranged_is_bound_by_nothing(self):
        # Execute
        got = determine((eq(V, N),), ["v"], {"n"}, frozenset({"v"}))

        # Assert
        self.assertEqual({}, got)


class BlockedTest(unittest.TestCase):
    def test_the_first_equality_a_binding_before_it_keeps_from_binding_a_part(self):
        by_x = eq(part("v", "y"), part("v", "x"))
        tests = {
            "after a binding whose term reads the part": ([by_x, eq(part("v", "x"), N)], eq(part("v", "x"), N)),
            "the first of two": ([by_x, eq(part("v", "x"), N), eq(N, part("v", "x"))], eq(part("v", "x"), N)),
            "after a conjunct that reads the field": ([other("v"), eq(part("v", "x"), N)], None),
            "an equality that binds": ([eq(part("v", "x"), N), other("v")], None),
            "another key": ([by_x, eq(part("v", "z"), N)], None),
            "no equality": ([by_x], None),
            "a part of a part": ([eq(part("v", "u"), part2("v", "x", "y")), eq(part2("v", "x", "y"), N)], eq(part2("v", "x", "y"), N)),
            "a term no order lets bind": ([by_x, eq(part("v", "x"), Free("n", primed=True))], None),
        }
        for name, (guard, want) in tests.items():
            with self.subTest(name):
                # Execute
                path = ("x", "y") if name == "a part of a part" else ("x",)
                got = blocked(tuple(guard), ["v"], {"n"}, "v", path)

                # Assert
                self.assertEqual(want, got)


class PlaceTest(unittest.TestCase):
    def test_each_conjunct_is_a_step_at_the_shallowest_depth_what_it_reads_allows(self):
        x, y = Bind("v", ("x",), N), Bind("v", ("y",), W)
        tests = {
            "no levels, so the caller's": ([other("n")], {}, [], [(0, 0, None)], 0),
            "the depth of the field read": ([other("n"), other("w")], {}, ["v", "w"], [(0, 0, None), (2, 1, None)], 1),
            "a shallower conjunct before a deeper one": ([other("w"), other("v")], {}, ["v", "w"],
                                                         [(1, 1, None), (2, 0, None)], 1),
            "a binding from a shallow field before a deeper conjunct": ([other("w"), eq(K, V), other("k")], {1: Bind("k", (), V)}, ["v", "w"],
                                                                        [(1, 1, Bind("k", (), V)), (1, 2, None), (2, 0, None)], 2),
            "a term over a field a deeper binding binds, after it": ([eq(V, W), eq(K, V)], {0: Bind("v", (), W), 1: Bind("k", (), V)}, ["n", "w"],
                                                                     [(2, 0, Bind("v", (), W)), (2, 1, Bind("k", (), V))], 2),
            "the last part after a deeper part": ([eq(part("v", "x"), W), eq(part("v", "y"), N)], {0: Bind("v", ("x",), W), 1: Bind("v", ("y",), N)}, ["w"],
                                                  [(1, 0, Bind("v", ("x",), W)), (1, 1, Bind("v", ("y",), N))], 2),
            "a binding at the last depth is asked": ([other("w"), eq(V, W), other("v")], {1: Bind("v", (), W)}, ["w"],
                                                     [(1, 0, None), (1, 1, Bind("v", (), W)), (1, 2, None)], 2),
            "a term over a field bound before": ([eq(V, N), eq(W, V)], {0: Bind("v", (), N), 1: Bind("w", (), V)}, [],
                                                 [(0, 0, Bind("v", (), N)), (0, 1, Bind("w", (), V))], 2),
            "a conjunct reading a field bound later, after the binding": ([other("v"), eq(V, N)], {1: Bind("v", (), N)}, [],
                                                                          [(0, 1, Bind("v", (), N)), (0, 0, None)], 1),
            "a conjunct reading a part bound later, after the binding": ([reads(part("v", "x")), other("n"), eq(part("v", "x"), N)],
                                                                         {2: Bind("v", ("x",), N)}, [("v", "z")],
                                                                         [(0, 1, None), (1, 2, Bind("v", ("x",), N)), (1, 0, None)], 2),
            "the last part reads the parts that range": ([eq(part("v", "x"), N), eq(part("v", "y"), W)], {0: x, 1: y},
                                                         ["w", ("v", "z")], [(0, 0, x), (2, 1, y)], 2),
        }
        for name, (guard, binds, levels, want, inside) in tests.items():
            with self.subTest(name):
                # Execute
                got = place(tuple(guard), binds, levels)

                # Assert
                self.assertEqual((want, inside), got)


class PartReadsTest(unittest.TestCase):
    def test_a_part_with_a_literal_key_is_read_as_the_part_and_anything_else_as_the_whole(self):
        parts = {("r", "a"), ("r", "b")}
        tests = {
            "a field": (Field(Free("r"), "a"), {("r", "a")}),
            "an entry with a literal key": (part("r", "a"), {("r", "a")}),
            "an entry with a key not literal": (Index(Free("r"), Free("x")), {"r", "x"}),
            "a part of a part": (Field(Field(Free("r"), "a"), "c"), {("r", "a")}),
            "a key not among the parts": (Field(Free("r"), "z"), {"r"}),
            "the variable after the step": (Field(Free("r", primed=True), "a"), set()),
            "the whole variable": (Free("r"), {"r"}),
            "a part of another variable": (Field(Free("s"), "a"), {"s"}),
        }
        for name, (t, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, part_reads(t, parts))

    def test_a_part_of_a_part_among_the_parts_is_read_as_that_part(self):
        parts = {("r", "a", "c"), ("r", "a", "d")}
        tests = {
            "as fields": (Field(Field(Free("r"), "a"), "c"), {("r", "a", "c")}),
            "as entries": (Index(part("r", "a"), Lit(json.dumps("c"))), {("r", "a", "c")}),
            "a part of it": (Field(Field(Field(Free("r"), "a"), "c"), "e"), {("r", "a", "c")}),
            "the outer part, not among them": (Field(Free("r"), "a"), {"r"}),
        }
        for name, (t, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, part_reads(t, parts))


class DecidesEarlyTest(unittest.TestCase):
    def test_a_field_s_parts_range_one_by_one_only_when_a_step_reads_one_before_the_last(self):
        levels = ["w", ("r", "a"), ("r", "b")]
        reads_a, reads_b = other_of(Field(Free("r"), "a")), other_of(Field(Free("r"), "b"))
        tests = {
            "a part before the last": ([reads_a], [(2, 0, None)], True),
            "the last part": ([reads_b], [(3, 0, None)], False),
            "a part read after the whole": ([other("r"), reads_a], [(3, 0, None), (3, 1, None)], False),
            "no step reads a part": ([other("w")], [(1, 0, None)], False),
        }
        for name, (guard, steps, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, decides_early(tuple(guard), levels, steps, "r"))


class DrawsTest(unittest.TestCase):
    def test_a_level_a_leading_membership_decides_is_drawn_from_the_map(self):
        M = Free("m")
        k = Field(Free("r"), "k")
        levels = ["v", ("r", "k"), ("r", "a"), ("r", "a", "c")]
        tests = {
            "a field": ([Builtin("in", (V, M))], {0: M}),
            "a part read as a field": ([Builtin("in", (k, M))], {1: M}),
            "a part read as an entry": ([Builtin("in", (part("r", "k"), M))], {1: M}),
            "after a conjunct over earlier levels": ([other("v"), Builtin("in", (k, M))], {1: M}),
            "the first membership of a level": ([Builtin("in", (V, M)), Builtin("in", (V, N))], {0: M}),
            "a map over a field": ([Builtin("in", (k, Free("v")))], {}),
            "a map after the step": ([Builtin("in", (V, Free("m", primed=True)))], {}),
            "not a level": ([Builtin("in", (N, M))], {}),
            "a part of a part": ([Builtin("in", (Field(k, "z"), M))], {}),
            "a non-membership": ([Builtin("notin", (V, M))], {}),
            "a part of a part that is a level": ([Builtin("in", (Field(Field(Free("r"), "a"), "c"), M))], {3: M}),
            "after a conjunct reading the level": ([other_of(k), Builtin("in", (k, M))], {1: M}),
            "after a conjunct reading the whole record": ([other("r"), Builtin("in", (k, M))], {1: M}),
            "after a conjunct reading a later level": ([other_of(Field(Free("r"), "a")), Builtin("in", (k, M))], {1: M}),
        }
        for name, (guard, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, draws(tuple(guard), levels, {"m", "n"}))


class WitnessTest(unittest.TestCase):
    def test_the_levels_an_entry_of_a_map_decides_are_drawn_from_its_entries(self):
        M, J = Free("m"), Bound(0)
        k, a, b = Field(Free("r"), "k"), Field(Free("r"), "a"), Field(Free("r"), "b")
        idk, x = Field(Index(M, J), "id"), Field(Index(M, J), "x")
        levels = ["v", ("r", "k"), ("r", "a"), ("r", "b"), ("r", "c", "d")]

        def some(*body):
            return Exists("K", (Builtin("in", (J, M)),) + body)
        tests = {
            "parts by entries": ([some(eq(k, idk), eq(a, x))], Witness(0, (1, 2), M, "K", (idk, x))),
            "either side": ([some(eq(idk, k))], Witness(0, (1,), M, "K", (idk,))),
            "a field": ([some(eq(V, idk))], Witness(0, (0,), M, "K", (idk,))),
            "after a conjunct over earlier levels": ([other("v"), some(eq(k, idk))], Witness(1, (1,), M, "K", (idk,))),
            "the levels in the guard's order": ([some(eq(a, x), eq(k, idk))], Witness(0, (2, 1), M, "K", (x, idk))),
            "levels apart": ([some(eq(k, idk), eq(b, x))], None),
            "a level twice": ([some(eq(k, idk), eq(k, x))], None),
            "no membership first": ([Exists("K", (eq(k, idk), Builtin("in", (J, M))))], None),
            "a membership of another bound name": ([Exists("K", (Builtin("in", (Bound(1), M)), eq(k, idk)))], None),
            "a map applying a function": ([Exists("K", (Builtin("in", (J, App("f", (M, N)))), eq(k, idk)))],
                                          Witness(0, (1,), App("f", (M, N)), "K", (idk,))),
            "a map over a field": ([Exists("K", (Builtin("in", (J, V)), eq(k, idk)))], None),
            "a map applying a function to a field": ([Exists("K", (Builtin("in", (J, App("f", (V,)))), eq(k, idk)))], None),
            "a map applying a function to the bound name": ([Exists("K", (Builtin("in", (J, App("f", (J,)))), eq(k, idk)))], None),
            "a term over a field": ([some(eq(k, Index(V, J)))], None),
            "a term applying a function": ([some(eq(k, App("f", (J, M))))], Witness(0, (1,), M, "K", (App("f", (J, M)),))),
            "a term applying a function to a field": ([some(eq(k, App("f", (J, V))))], None),
            "a term after the step": ([some(eq(k, Index(Free("m", primed=True), J)))], None),
            "a conjunct not an equality": ([some(eq(k, idk), other("n"))], None),
            "no equality": ([some()], None),
            "after a conjunct reading a level it binds": ([other_of(k), some(eq(k, idk))], Witness(1, (1,), M, "K", (idk,))),
            "after a conjunct reading a later level": ([other_of(b), some(eq(k, idk))], Witness(1, (1,), M, "K", (idk,))),
            "a part of a part": ([some(eq(Field(Field(Free("r"), "c"), "d"), x))], Witness(0, (4,), M, "K", (x,))),
        }
        for name, (guard, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, witness(tuple(guard), levels, {"m", "n"}))


def other_of(*terms):
    """A conjunct that reads terms and binds nothing."""
    return Builtin("at", terms, states=("s",))


class KeyedTest(unittest.TestCase):
    def test_the_parts_of_a_record_a_map_is_read_at_are_drawn_from_its_keys(self):
        M = Free("m")
        R = Free("r")
        levels = ["v", ("r", "k"), ("r", "a")]
        at = Builtin("at", (Index(M, R),), states=("s",))
        tests = {
            "an entry read by the record": ([at], Keyed(0, "r", (1, 2), ("k", "a"), M)),
            "a membership of the record": ([Builtin("in", (R, M))], Keyed(0, "r", (1, 2), ("k", "a"), M)),
            "an entry read inside a term": ([eq(Field(Index(M, R), "x"), N)], Keyed(0, "r", (1, 2), ("k", "a"), M)),
            "after a conjunct over earlier levels": ([other("v"), at], Keyed(1, "r", (1, 2), ("k", "a"), M)),
            "after a conjunct reading a part": ([eq(Field(R, "k"), N), at], Keyed(1, "r", (1, 2), ("k", "a"), M)),
            "a map over a field": ([Builtin("at", (Index(V, R),), states=("s",))], None),
            "a map after the step": ([Builtin("at", (Index(Free("m", primed=True), R),), states=("s",))], None),
            "a field not split": ([Builtin("at", (Index(M, V),), states=("s",))], None),
            "an entry read under an ∃": ([Exists("K", (Builtin("at", (Index(M, R),), states=("s",)),))], None),
        }
        for name, (guard, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, keyed(tuple(guard), levels, {"m", "n"}))

    def test_the_parts_of_a_record_some_part_of_a_part_of_which_ranges_are_not_drawn(self):
        # Execute / Assert
        self.assertIsNone(keyed((Builtin("in", (Free("r"), Free("m"))),), ["v", ("r", "a", "c"), ("r", "d")], {"m"}))


if __name__ == "__main__":
    unittest.main()
