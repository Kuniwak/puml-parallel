"""The checks module of FIELDS.puml here, and the constants its clauses
name."""
from csdfbmc.values import FrozenMap, on_demand_record, record

START = {"k1": {"a": 1, "b": "x"}, "k2": {"a": 2, "b": "y"}}
RSTART = {FrozenMap(a=1, b="x"): 1, FrozenMap(a=2, b="y"): 2}

TYPES = {
    "Small": [0, 1, 2],
    "Key": ["k1", "k2", "k3"],
    "Pair": record(b=["x", "y"], a=[0, 1, 2]),
    "Lazy": on_demand_record(b=["x", "y"], a=[0, 1, 2]),
}
