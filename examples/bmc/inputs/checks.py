"""The checks module of examples/bmc/inputs/INPUTS.puml, for its expansion
(csdfparse examples/bmc/inputs/INPUTS.puml | csdfcstinclude | csdfpromote -format json),
and the definitions of its input function Jobs.
"""

TYPES = {"N": [0, 1, 2, 3], "Job": list(range(1000)), "K": ["k1", "k2"]}


def Jobs(n):
    return [(n + 1,)] if n < 3 else []
