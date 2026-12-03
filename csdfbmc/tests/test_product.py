"""pruned_product: the product of the levels, a prefix a check rejects
dropped, the checks asked as asking them of every complete tuple would."""
import itertools
import unittest

from csdfbmc.product import entry_levels, joined, keys_among, pruned_product


def run(levels, checks):
    """The tuples, the checks asked as (depth, prefix), and the prefixes
    pruned."""
    asked, pruned = [], []

    def at(d, check):
        return None if check is None else lambda prefix, bound: {} if asked.append((d, prefix)) or check(prefix) else None

    out = [t for t, _ in pruned_product([lambda prefix, vs=vs: vs(prefix) if callable(vs) else vs for vs in levels],
                                        [at(d, c) for d, c in enumerate(checks)], lambda prefix, kind: pruned.append(prefix))]
    return out, asked, pruned


def full(levels, checks):
    """The checks asked of every complete tuple in turn, each up to the
    first false, duplicates removed, and the tuples all hold of."""
    asked, out = [], []
    for t in itertools.product(*levels):
        for d, c in enumerate(checks):
            if c is None:
                continue
            if (d, t[:d]) not in asked:
                asked.append((d, t[:d]))
            if not c(t[:d]):
                break
        else:
            out.append(t)
    return out, asked


class PrunedProductTest(unittest.TestCase):
    def test_the_tuples_and_the_checks_asked_are_those_of_the_full_product_without_duplicates(self):
        tests = {
            "no checks": ([[1, 2], ["a", "b"]], [None, None, None]),
            "a check of the empty prefix": ([[1, 2], ["a"]], [lambda p: True, None, None]),
            "a false check of the empty prefix": ([[1, 2], ["a"]], [lambda p: False, None, None]),
            "mixed prefixes": ([[1, 2, 3], ["a", "b"], [0, 1]],
                               [None, lambda p: p[0] != 2, lambda p: p[1] == "b" or p[0] == 3, lambda p: p[2] == 1]),
            "a check only of complete tuples": ([[1, 2], [0, 1]], [None, None, lambda p: p == (2, 1)]),
        }
        for name, (levels, checks) in tests.items():
            with self.subTest(name):
                # Execute
                out, asked, _ = run(levels, checks)

                # Assert
                self.assertEqual(full(levels, checks), (out, asked))

    def test_a_prefix_rejected_is_told_and_nothing_below_it_is_enumerated(self):
        # Setup
        seen = []

        def second(prefix):
            seen.append(prefix)
            return [0, 1]

        # Execute
        out, _, pruned = run([[1, 2], second], [None, lambda p: p == (2,), None])

        # Assert
        self.assertEqual(([(2, 0), (2, 1)], [(1,)], [(1,), (2,)]), (out, pruned, seen))

    def test_a_check_is_not_asked_of_a_prefix_no_complete_tuple_extends(self):
        # Execute
        out, asked, pruned = run([[1, 2], lambda p: [] if p == (1,) else [0]], [None, lambda p: True, None])

        # Assert
        self.assertEqual(([(2, 0)], [(1, (2,))], []), (out, asked, pruned))

    def test_a_step_binds_names_the_deeper_steps_and_the_tuple_carry(self):
        # Setup
        seen = []

        def deeper(prefix, bound):
            seen.append((prefix, bound))
            return {} if bound["s"] + prefix[1] == 3 else None

        # Execute
        out = list(pruned_product([lambda p: [1, 2], lambda p: [1, 2]],
                                  [None, lambda prefix, bound: {"s": prefix[0]}, deeper], lambda p, kind: None))

        # Assert
        self.assertEqual([((1, 2), {"s": 1}), ((2, 1), {"s": 2})], out)
        self.assertEqual([((1, 1), {"s": 1}), ((1, 2), {"s": 1}), ((2, 1), {"s": 2}), ((2, 2), {"s": 2})], seen)


class KeysAmongTest(unittest.TestCase):
    def test_the_values_a_map_has_as_keys_or_the_first(self):
        tests = {
            "some keys, in the values' order": ([1, 2, 3, 4], {4: 0, 2: 0, 9: 0}, [2, 4]),
            "no key": ([1, 2], {9: 0}, [1]),
            "no values": ([], {1: 0}, []),
        }
        for name, (values, m, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, keys_among(values, m))


class EntryLevelsTest(unittest.TestCase):
    def test_each_level_gives_the_values_the_entries_agreeing_with_the_prefix_give(self):
        values = {1: [1, 2, 3], 2: ["a", "b"]}
        tests = {
            "the first level": ([{1: 3, 2: "a"}, {1: 1, 2: "b"}], 1, (0,), [1, 3]),
            "a later level after the prefix": ([{1: 3, 2: "a"}, {1: 3, 2: "b"}, {1: 1, 2: "a"}], 2, (0, 3), ["a", "b"]),
            "an entry outside the values": ([{1: 9, 2: "a"}, {1: 2, 2: "c"}, {1: 2, 2: "b"}], 1, (0,), [2]),
            "a value of another kind": ([{1: True, 2: "a"}], 1, (0,), [1]),
            "no entry": ([], 1, (0,), [1]),
            "no entry agreeing with the prefix": ([{1: 3, 2: "a"}], 2, (0, 1), ["a"]),
        }
        for name, (entries, d, prefix, want) in tests.items():
            with self.subTest(name):
                # Execute / Assert
                self.assertEqual(want, entry_levels(values, entries)[d](prefix))


class JoinedTest(unittest.TestCase):
    def test_the_entries_agreeing_on_the_depths_both_give_by_kind(self):
        # Setup
        tests = {
            "none": ([], [{}]),
            "one": ([((0,), [(1,), (2,)])], [{0: 1}, {0: 2}]),
            "apart, a product": ([((0,), [(1,), (2,)]), ((1,), [(5,)])], [{0: 1, 1: 5}, {0: 2, 1: 5}]),
            "on a shared depth": ([((0,), [(1,), (2,)]), ((1, 0), [(5, 2), (6, 3)])], [{0: 2, 1: 5}]),
            "1 and True apart": ([((0,), [(1,)]), ((0,), [(True,)])], []),
            "a duplicate once": ([((0,), [(1,), (1,)])], [{0: 1}]),
        }
        for name, (given, want) in tests.items():
            with self.subTest(name):
                # Execute
                got = joined(given)

                # Assert
                self.assertEqual(want, got)


if __name__ == "__main__":
    unittest.main()
