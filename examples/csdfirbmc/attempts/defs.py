"""The definitions of examples/csdfirbmc/attempts/ATTEMPTS.puml: the function its
checks data (checks.json) names, given to the reference glue as DEFS.

The map `attempts` holds, per 試行ID, an instance: its local state, which
only the builtin @at reads, and its local variables, which are all an atom,
a ghost or an invariant sees of it. The fairness assumption of the diagram
becomes the finite set of IDs: a run cannot register fresh attempts forever.
The IDs are a sample of the attempts a run may register, and t4 is one
more: once all three are used up the walk tries t4, which lets a new attempt
register, and reports the bound reached, not a deadlock. No clause tells two
attempts apart by their IDs, so --symmetry may store a state by one of its
renamings of them.
"""

from csdfbmc.values import record, sample


def 優先度は_1_以上(attempts):
    """A resubmission asks more than what it replaces, so priorities never go
    down along a chain of them; every attempt's priority is at least the base."""
    return all(r.優先度 >= 1 for r in attempts.values())


# The types the checks data names.
def AttemptId():
    return sample(("t1", "t2", "t3"), ("t4",))


def NewJob():
    return record(優先度=(1,))


def Resubmission():
    return record(置換元=AttemptId(), 優先度=(2, 3))
