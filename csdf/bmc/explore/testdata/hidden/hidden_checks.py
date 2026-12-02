"""The checks module of HIDDEN.json here: start?job hidden, as csdfhide
prints it, job bound by ∃ in the guard and in the post, the tau taking it
among the valuations of Jobs."""

TYPES = {"N": [0, 1, 2, 3], "Job": list(range(1000))}


def Jobs(n):
    return [(n + 1,)] if n < 3 else []
