"""The postcondition of the value enumerator function product of DEFS_ja.md (値列挙子): the list of length
len(xs) * len(ys) whose element at i * len(ys) + j, counted from 0, is the tuple of the i-th of xs and the j-th of ys.
It fixes the order of ys as well as that of xs: a looser postcondition, all the tuples with the order of xs first,
lets a product that reverses ys pass.

CSDF gives no enumerator of floating-point numbers by a step: the sums lo + step + ... + step are rounded, so that such
an enumerator misses hi though hi - lo is a multiple of step; the floating-point numbers are mapped over ints."""
import itertools
import os
import re
import unittest

XS, YS = [1, 2], ["a", "b", "c"]


def product_post(xs, ys, r):
    """The postcondition of product xs ys on its result r."""
    return len(r) == len(xs) * len(ys) and all(r[i * len(ys) + j] == (x, y)
                                               for i, x in enumerate(xs) for j, y in enumerate(ys))


def loose_post(xs, ys, r):
    """All the tuples of an element of xs and one of ys, in an order that puts the order of xs first."""
    return sorted(r) == sorted(itertools.product(xs, ys)) and [x for x, _ in r] == sorted([x for x, _ in r], key=xs.index)


class ProductTest(unittest.TestCase):
    def test_the_product_of_the_language_satisfies_the_postcondition(self):
        self.assertTrue(product_post(XS, YS, list(itertools.product(XS, YS))))

    def test_counterexample_a_product_that_reverses_ys_passes_the_loose_postcondition_alone(self):
        reversed_ys = [(x, y) for x in XS for y in reversed(YS)]
        self.assertTrue(loose_post(XS, YS, reversed_ys))
        self.assertFalse(product_post(XS, YS, reversed_ys))


def defs_functions():
    """The names of the functions CSDF gives, by the table of DEFS_ja.md (値列挙子) that follows its caption."""
    with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "DEFS_ja.md"), encoding="utf-8") as f:
        text = f.read()
    table = text[text.index("CSDF が与える関数"):].split("\n\n")[1]
    return re.findall(r"^\|\s*`(\w+)[^`]*`\s*\|", table, re.M)


def floats_by_sums(lo, hi, step):
    """Floating-point numbers from lo by step up to hi, each the previous one plus step."""
    out, x = [], lo
    while x <= hi:
        out.append(x)
        x += step
    return out


def ints(lo, hi, step):
    return list(range(lo, hi + 1, step))


class FloatTest(unittest.TestCase):
    def test_csdf_gives_no_enumerator_of_floating_point_numbers(self):
        self.assertEqual(defs_functions(), ["ints", "map", "filter", "concat", "zip", "product"])

    def test_floating_point_numbers_mapped_over_ints_reach_hi(self):
        self.assertEqual([i / 10 for i in ints(0, 3, 1)], [0.0, 0.1, 0.2, 0.3])

    def test_counterexample_floats_by_sums_of_the_step_miss_hi(self):
        self.assertEqual(floats_by_sums(0.0, 0.3, 0.1), [0.0, 0.1, 0.2])


if __name__ == "__main__":
    unittest.main()
