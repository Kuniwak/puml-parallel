"""The checks module of diagram_python.json, the diagram of
csdf/bmc/explore/testdata/promote/MEMBERS.puml with CLOSE guarded further by the least
of a member's checkouts and what spare counts of it, min ordering counts,
not IDs; and by a function of the environment over the whole map of
members, which counts them. The IDs are a sample of the members, m1 to m3,
and m4 is one more."""
from csdfbmc.values import sample

TYPES = {
    "MemberId": sample(["m1", "m2", "m3"], beyond=["m4"]),
    "SuspendReason": ["延滞", "規約違反"],
}

SYMMETRIC = ["MemberId"]

ENVIRONMENT = {
    "$_0 が混んでいない": lambda members: len(members) < 3,
}
