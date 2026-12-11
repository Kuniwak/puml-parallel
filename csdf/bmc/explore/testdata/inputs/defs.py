"""The definitions of csdf/bmc/explore/testdata/inputs/INPUTS.puml, given to the reference
glue as DEFS: its input function Jobs."""


def Jobs(n):
    return [(n + 1,)] if n < 3 else []


# The types the checks data names.
def N():
    return (0, 1, 2, 3)


def Job():
    return tuple(range(0, 1000))


def K():
    return ("k1", "k2")
