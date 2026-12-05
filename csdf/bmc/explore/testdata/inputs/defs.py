"""The definitions of csdf/bmc/explore/testdata/inputs/INPUTS.puml, given to the reference
glue as DEFS: its input function Jobs."""


def Jobs(n):
    return [(n + 1,)] if n < 3 else []
