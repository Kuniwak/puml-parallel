"""The checks module of JOINED.json here, written as csdfirbmc's tests of
input functions write it (csdfbmc/tests/test_inputs.py): two input
functions of one step, as two sides of a sync give them, joined on job."""

TYPES = {"N": [0, 1, 2, 3], "Job": list(range(1000)), "Prio": [0, 1]}


def Jobs(n):
    return [(n + 1,)] if n < 3 else []


def Odd(n):
    return [(0, 1), (1, 1), (1, 3)]
