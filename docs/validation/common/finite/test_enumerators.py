"""The postcondition of the value enumerator function product of DEFS_ja.md (値列挙子): the list of length
len(xs) * len(ys) whose element at i * len(ys) + j, counted from 0, is the tuple of the i-th of xs and the j-th of ys.
It fixes the order of ys as well as that of xs: a looser postcondition, all the tuples with the order of xs first,
lets a product that reverses ys pass."""
import itertools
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


if __name__ == "__main__":
    unittest.main()
