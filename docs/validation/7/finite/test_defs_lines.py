"""DRIVER_ja.md lists in each driver's section, on its "DEFS：" line, the DEFS definitions the driver needs. For each
driver with a prototype here, the test reads the line, runs the prototype on the coin box with DEFS holding the listed
names only, and checks that every listed name is needed (without it the prototype cannot give its output, as the
build that links it fails) and that the list is complete (the prototype asks for no other name)."""
import os
import re
import unittest

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs, Missing
from typed_examples import COIN_BOX, LAX_COIN_BOX, DEFS, ALPHABET

DRIVER = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "DRIVER_ja.md")
MONITOR, OBJECTIVE = "vended", "mcdc"
COIN2 = {"channel": "coin", "value": 2}


def defs_lines():
    """{section title: the text after "DEFS："}."""
    out, title = {}, None
    with open(DRIVER, encoding="utf-8") as f:
        lines = f.readlines()
    for line in lines:
        if line.startswith("#"):
            title = line.lstrip("#").strip()
        elif line.startswith("DEFS："):
            out[title] = line[len("DEFS："):].strip()
    return out


def listed(text, t):
    """(required names, optional names) the line lists, for the typed model t."""
    var_types = sorted({ty for vs in t.var_types.values() for ty in vs.values()})
    chan_types = sorted(set(t.channel_types.values()))
    required, _, optional = text.partition("任意で")

    def names(part):
        out = set()
        for phrase in re.split("[、。]", part):
            types = (var_types if "状態変数の型" in phrase or "状態変数と" in phrase else []) + \
                    (chan_types if "チャネルパラメータ" in phrase else [])
            if re.search("(?<!de)serialize", phrase):
                out |= {"to_json_" + ty for ty in types}
            if "deserialize" in phrase:
                out |= {"from_json_" + ty for ty in types}
            if "モニターが読む状態変数の宣言" in phrase:
                out.add("monitor_reads_" + MONITOR)
            elif "モニター" in phrase:
                out.add("monitor_" + MONITOR)
            if "目的関数" in phrase:
                out.add("objective_" + OBJECTIVE)
            if "対称判定子" in phrase:
                out |= {"is_symmetric_" + ty for ty in sorted(set(var_types) | set(chan_types))}
        return out

    return names(required), names(optional)


def animation(defs):
    return drivers.animation(COIN_BOX, defs, [("INIT",), ("MOVES",), ("FIRE", COIN2),
                                               ("SET", {"state_id": "Idle", "vars": {"n": 1}})])


def testgen_steps():
    return drivers.testgen_driver(COIN_BOX, Defs(DEFS), OBJECTIVE, 6)


# The scenario of each section: a run of its prototype that takes every path that asks DEFS for a name.
SCENARIOS = {
    "アニメーションドライバー": animation,
    "WASM アニメーションドライバー": animation,
    "有界モデル検査ドライバー": lambda defs: drivers.bmc(COIN_BOX, defs, MONITOR),
    "ガード網羅判定ドライバー": lambda defs: drivers.guard_coverage(COIN_BOX, defs, {"version": 1, "events": [COIN2]}),
    "差分テストドライバー": lambda defs: [drivers.difftest(COIN_BOX, defs, r) for r in
                                  [("INIT",), ("INPUT", "coin"),
                                   ("TRANS", "Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x",
                                    {"state_id": "Idle", "vars": {"n": 0}}, COIN2)]],
    "トレースバリデーションドライバー": lambda defs: [drivers.trace_validation(COIN_BOX, defs, q) for q in
                                          [{"version": 1, "type": "TRACE", "events": [COIN2]},
                                           {"version": 1, "type": "FAILURE", "events": [COIN2],
                                            "refusals": [{"channel": "coin", "value": 2}]}]],
    "トレース標本ドライバー": lambda defs: drivers.tracesamp(COIN_BOX, defs, 2),
    "拒否集合ドライバー": lambda defs: drivers.refusals(COIN_BOX, defs, [[], [COIN2]], ALPHABET),
    "遷移表ドライバー": lambda defs: drivers.transtable(COIN_BOX, defs),
    "実装ドライバー": lambda defs: drivers.impl(COIN_BOX, defs, ['{"channel": "coin", "value": 2}', '{"event": "vend"}']),
    "テスト生成ドライバー": lambda defs: drivers.testgen_driver(COIN_BOX, defs, OBJECTIVE, 6),
    "テストドライバー": lambda defs: drivers.test_driver(COIN_BOX, defs, drivers.ModelAdapter(LAX_COIN_BOX, ALPHABET),
                                                testgen_steps(), ALPHABET),
}


def only(names):
    return Defs({n: DEFS[n] for n in names})


class DefsLineTest(unittest.TestCase):
    def test_every_section_with_a_prototype_has_a_defs_line(self):
        self.assertLessEqual(set(SCENARIOS), set(defs_lines()))

    def test_the_prototype_asks_for_no_name_its_line_does_not_list(self):
        for title, run in SCENARIOS.items():
            with self.subTest(title):
                required, optional = listed(defs_lines()[title], COIN_BOX)
                d = only(required | optional)
                run(d)
                self.assertLessEqual(d.used, required | optional)

    def test_without_any_one_required_name_the_prototype_cannot_give_its_output(self):
        for title, run in SCENARIOS.items():
            required, optional = listed(defs_lines()[title], COIN_BOX)
            for name in sorted(required):
                with self.subTest(title, missing=name):
                    with self.assertRaises(Missing):
                        run(only((required | optional) - {name}))

    def test_without_the_optional_names_the_prototype_gives_the_same_output(self):
        for title, run in SCENARIOS.items():
            required, optional = listed(defs_lines()[title], COIN_BOX)
            with self.subTest(title):
                self.assertEqual(run(only(required)), run(only(required | optional)))

    def test_counterexample_a_line_without_a_name_the_prototype_needs_fails_the_check(self):
        required, optional = listed("チャネルパラメータの型の serialize。", COIN_BOX)
        d = only(required)
        with self.assertRaises(Missing):
            drivers.refusals(COIN_BOX, d, [[COIN2]], ALPHABET)

    def test_counterexample_a_line_with_a_name_the_prototype_does_not_need_fails_the_check(self):
        required, _ = listed("チャネルパラメータの型の serialize と deserialize。", COIN_BOX)
        d = only(required)
        drivers.tracesamp(COIN_BOX, d, 2)
        self.assertNotEqual(d.used, required)


if __name__ == "__main__":
    unittest.main()
