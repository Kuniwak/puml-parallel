"""The monitor and the objective are chosen by choosing the model extension file (MODEL_DEFS_ja.md): the drivers ask it
for the fixed names csdf_monitor..., csdf_objective, csdf_items, csdf_covers and csdf_item_json, and run with the DEFS of the
coin box (defs/coin_types.py) and each of the files of model_defs/, which differ in their monitor and objective.

The bounded model checking driver finds the shortest counterexample of each monitor (DRIVER_ja.md#モニター), one of them
with an auxiliary state; the test generation driver makes the sequences each objective leads to.

Counterexamples: a bounded model checker that records the states it visits without the monitor's auxiliary state misses
the counterexample of the monitor that keeps the coins paid; and a test generation driver that keeps one objective
whatever the model extension file makes the same sequences for every file."""
import importlib.util
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
import drivers
import testgen
from typed import Defs, event_json
from typed_examples import COIN_BOX

HERE = os.path.dirname(os.path.abspath(__file__))
NAMES = ["never_vends", "holds_at_most_3", "pays_at_most_3"]


def definitions(path):
    """The definitions of the file path, the names it binds."""
    spec = importlib.util.spec_from_file_location(os.path.basename(path)[:-3], path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return {k: v for k, v in vars(module).items() if not k.startswith("_")}


def load_defs(name):
    """The definitions a driver of the coin box is linked with: those of its DEFS and of model_defs/<name>.py."""
    return {**definitions(os.path.join(HERE, "defs", "coin_types.py")),
            **definitions(os.path.join(HERE, "model_defs", name + ".py"))}


def fixed_names():
    """The Python names DRIVER_ja.md gives the definitions of the model extension file."""
    with open(os.path.join(HERE, "..", "..", "..", "DRIVER_ja.md"), encoding="utf-8") as f:
        text = f.read()
    return set(re.findall(r"^\|[^|\n]*\|\s*`(\w+)`\s*\|\s*`\w+`\s*\|$", text, re.M))


def trace(*events):
    return json.dumps({"version": 1, "events": list(events)})


COIN1, COIN2, VEND = {"type": "CHANNEL", "name": "coin", "value": 1}, {"type": "CHANNEL", "name": "coin", "value": 2}, {"type": "EVENT", "name": "vend"}


class MonitorSwapTest(unittest.TestCase):
    def test_each_monitor_gives_its_verdict(self):
        want = {"never_vends": (6, [trace(COIN2, VEND)]),
                "holds_at_most_3": (0, []),
                "pays_at_most_3": (6, [trace(COIN1, COIN2, COIN1)])}
        for name in NAMES:
            with self.subTest(defs=name):
                self.assertEqual(drivers.bmc(COIN_BOX, Defs(load_defs(name))), want[name])

    def test_the_driver_asks_for_the_fixed_names_alone(self):
        for name in NAMES:
            with self.subTest(defs=name):
                d = Defs(load_defs(name))
                drivers.bmc(COIN_BOX, d)
                self.assertEqual({n for n in d.used if not n.startswith(("to_json_", "is_symmetric_"))},
                                 {"csdf_monitor_init", "csdf_monitor", "csdf_monitor_reads"})

    def test_the_fixed_names_are_those_of_the_name_table(self):
        self.assertEqual(fixed_names(), {"csdf_monitor_init", "csdf_monitor", "csdf_monitor_reads", "csdf_monitor_permute",
                                         "csdf_objective", "csdf_items", "csdf_covers", "csdf_item_json"})

    def test_counterexample_a_search_that_records_the_states_alone_misses_the_auxiliary_states_counterexample(self):
        by_state = drivers.bmc(COIN_BOX, Defs(load_defs("pays_at_most_3")), visited=lambda s, g: s)
        self.assertEqual(by_state, (0, []))


class ObjectiveSwapTest(unittest.TestCase):
    LIMITS = 6, 100, 100

    def steps(self, defs):
        return drivers.testgen_driver(COIN_BOX, Defs(defs), *self.LIMITS)[1]

    def value(self, defs, lines):
        """The value of the objective of defs on the replays of the lines."""
        seqs = [[testgen.OBSERVE if x == drivers.OBSERVED else
                 testgen.Fire(next(b for b in [("coin", 1), ("coin", 2), ("vend",), "tick"]
                                   if event_json(COIN_BOX, Defs(defs), b) == x["event"]))
                 for x in json.loads(line)["steps"]] for line in lines]
        return defs["csdf_objective"](COIN_BOX.model.guard_tree, testgen.union(testgen.certain(COIN_BOX.model, s) for s in seqs),
                                      testgen.union(testgen.record_of(testgen.replay(COIN_BOX.model, s)) for s in seqs))

    def test_the_items_are_those_of_the_model_extension_file(self):
        _, _, [report] = drivers.testgen_driver(COIN_BOX, Defs(load_defs("pays_at_most_3")), *self.LIMITS)
        self.assertEqual(json.loads(report)["items"], [{"item": {"side": "on"}, "status": "COVERED"}, {"item": {"side": "off"}, "status": "COVERED"}])

    def test_each_objective_leads_to_its_own_steps(self):
        all_defs = {name: load_defs(name) for name in NAMES}
        lines = {name: self.steps(d) for name, d in all_defs.items()}
        self.assertEqual(len({tuple(x) for x in lines.values()}), len(NAMES))
        for name, d in all_defs.items():
            with self.subTest(defs=name):
                self.assertEqual(self.value(d, lines[name]), max(self.value(d, x) for x in lines.values()))

    def test_counterexample_a_driver_that_keeps_one_objective_makes_the_same_steps_for_every_defs(self):
        kept = {name: drivers.testgen_driver(COIN_BOX, Defs({**load_defs(name), "csdf_objective": testgen.objective}), *self.LIMITS)[1]
                for name in NAMES}
        self.assertEqual(len({tuple(x) for x in kept.values()}), 1)


if __name__ == "__main__":
    unittest.main()
