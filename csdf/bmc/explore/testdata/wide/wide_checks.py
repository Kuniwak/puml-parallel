"""The checks module of the diagrams wideDiagram writes
(csdf/bmc/explore/wide_test.go): instances of K, each at a local state
with a count n; Next draws the count after a step, Never draws nothing."""

TYPES = {"K": ["k1", "k2", "k3"], "N": [0, 1, 2, 3], "X": list(range(10)), "Y": [0, 1, 2]}


def Next(n):
    return [((n + 1) % 4,)]


def Never(n):
    return []
