"""The symmetry reduction of the bounded model checker (DRIVER_ja.md#有界モデル検査ドライバー) maps the monitor's auxiliary
state along with the model's state, by the map the model extension file defines, and is not made without that definition.

Counterexample: a search that maps the model's state alone merges two search states whose auxiliary states tell them
apart, and misses the only counterexample."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from model import And, Model
from symmetry import canonical, permuter
from typed import Defs, Typed

# Free --take?x--> Held(x) --use--> Used(x) --rel--> Free, whose keys a and b the model does not tell apart.
EDGES = [("Free", "take", "Held"), ("Held", "use", "Used"), ("Used", "rel", "Free")]
LOCKER = Typed(
    model=Model(init=lambda: [("Free", None)], state_id=lambda s: s[0], edges=EDGES, name=lambda e: e,
                pattern=lambda e: ("take", "?") if e == "take" else (e,), inputs={"take": ["a", "b"]},
                guard=lambda e, s, b: True, leaves=lambda e, s, b: [], guard_tree=lambda e: And(()),
                trans=lambda e, s, b: {"take": lambda: [("Held", b[1])], "use": lambda: [("Used", s[1])],
                                       "rel": lambda: [("Free", None)]}[e]()),
    channel_types={"take": "Key"}, var_types={"Free": {}, "Held": {"x": "Key"}, "Used": {"x": "Key"}}, make_state=None)
PERMS = permuter(["a", "b"], lambda v, w: True, lambda r, s: (s[0], r.get(s[1], s[1])),
                 lambda r, b: b[:1] + tuple(r.get(v, v) for v in b[1:]))
DEFS = {"to_json_Key": lambda v: v, "is_symmetric_Key": lambda v, w: True}


def first_taken(g, b, s):
    """The update of the monitor that holds while every key used is the first one taken, which it keeps as the state
    that held it."""
    g = s if g is None and s[0] == "Held" else g
    return s[0] != "Used" or s[1] == g[1], g


FIRST_TAKEN = {"csdf_monitor_init": lambda s: (True, None), "csdf_monitor": first_taken}
PERMUTE = {"csdf_monitor_permute": lambda f, e, g: None if g is None else f(g)}
HOLDS = {"csdf_monitor_init": lambda s: (True, None), "csdf_monitor": lambda g, b, s: (True, None)}


def run(definitions, **options):
    """(exit status, the lines of the standard output, the statistics) of the search of the locker."""
    status, out, err = drivers.bmc_run(LOCKER, Defs({**DEFS, **definitions}), **options)
    return status, out, json.loads(err[-1])


def reduced(definitions):
    d = Defs({**DEFS, **definitions})
    return run(definitions, **drivers.symmetry_reduction(d, PERMS))


class SymmetryReductionTest(unittest.TestCase):
    def test_the_reduction_keeps_the_verdict_of_each_monitor(self):
        for name, monitor, status in (("the first key taken", FIRST_TAKEN, 6), ("no auxiliary state", HOLDS, 0)):
            with self.subTest(name):
                full, less = run(monitor), reduced({**monitor, **PERMUTE})
                self.assertEqual((full[0], less[0]), (status, status))
                self.assertEqual(less[2]["reductions"], ["SYMMETRY"])
                self.assertLess(less[2]["states"], full[2]["states"])

    def test_the_reduction_is_not_made_when_the_model_extension_file_does_not_map_the_auxiliary_state(self):
        self.assertEqual(reduced(FIRST_TAKEN), run(FIRST_TAKEN))

    def test_counterexample_a_search_that_maps_the_models_state_alone_misses_the_counterexample(self):
        state_alone = lambda s, g: (canonical(s, [f for f, _ in PERMS(s)]), g)
        self.assertEqual(run(FIRST_TAKEN, visited=state_alone)[:2], (0, []))


if __name__ == "__main__":
    unittest.main()
