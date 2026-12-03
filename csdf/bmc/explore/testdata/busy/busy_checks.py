"""The checks module of the diagrams busyDiagram writes
(csdf/bmc/explore/busy_test.go): instances of K, each at a local state
with the fields a, b, c and d; Pairs draws the a and b after a step."""

TYPES = {"K": ["k1", "k2", "k3", "k4"], "N": [0, 1, 2, 3], "X": [0, 1, 2, 3]}


def Pairs(a):
    return [(x, y) for x in range(4) for y in range(4) if (x + y + a) % 2 == 0]
