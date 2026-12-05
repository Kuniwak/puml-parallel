"""The definitions of examples/bmc/inputs/INPUTS.puml, given to the reference
glue as DEFS: its input function Jobs."""


def Jobs(n):
    return [(n + 1,)] if n < 3 else []
