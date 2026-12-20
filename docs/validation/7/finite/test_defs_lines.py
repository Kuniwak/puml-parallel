"""DRIVER_ja.md lists in each driver's section, on its "DEFS：" line, the DEFS definitions the driver needs, and on its
"MODEL_DEFS：" line, if any, those of the model extension file. For each driver with a prototype here, the test reads
the lines, runs the prototype on the components of the coin box with the listed names of each file only, and checks that every listed name is needed (without it the prototype cannot give its output, as the
build that links it fails) and that the list is complete (the prototype asks for no other name)."""
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
import drivers
from dataclasses import replace
from model import components
from typed import Defs, Missing
from typed_examples import LAX_COIN_BOX, DEFS, MODEL_DEFS, LINKED, ALPHABET
from typed_examples import COIN_BOX as PATTERNED

DRIVER = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "DRIVER_ja.md")
# The coin box as a driver gets it: its components alone.
COIN_BOX = replace(PATTERNED, model=components(PATTERNED.model))
COIN2 = {"channel": "coin", "value": 2}


COIN_EDGE = "Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x"
IDLE0 = {"state_id": "Idle", "vars": {"n": 0}}


def defs_lines():
    """{section title: (the text after "DEFS：", the text after "MODEL_DEFS：" or "")}."""
    out, title = {}, None
    with open(DRIVER, encoding="utf-8") as f:
        lines = f.readlines()
    for line in lines:
        if line.startswith("#"):
            title = line.lstrip("#").strip()
        elif line.startswith("DEFS："):
            out[title] = (line[len("DEFS："):].strip(), "")
        elif line.startswith("MODEL_DEFS："):
            out[title] = (out[title][0], line[len("MODEL_DEFS："):].strip())
    return out


def listed(texts, t):
    """(required names, optional names) the lines list, for the typed model t: those of the DEFS line that DEFS defines,
    and those of the MODEL_DEFS line that the model extension file defines. A name on the other file's line is lost, so
    that the prototype misses it."""
    parts = [(listed_line(text, t), table) for text, table in zip(texts, (DEFS, MODEL_DEFS))]
    return tuple(set().union(*(names[i] & set(table) for names, table in parts)) for i in (0, 1))


def listed_line(text, t):
    """(required names, optional names) one line lists."""
    var_types = sorted({ty for vs in t.var_types.values() for ty in vs.values()})
    chan_types = sorted(set(t.channel_types.values()))
    required, _, optional = text.partition("任意で")

    def names(part):
        out = set()
        for phrase in re.split("[、。]", part):
            types = (var_types if "状態変数の型" in phrase or "状態変数と" in phrase else []) + \
                    (chan_types if "フィールド" in phrase else [])
            if re.search("(?<!de)serialize", phrase):
                out |= {"to_json_" + ty for ty in types}
            if "deserialize" in phrase:
                out |= {"from_json_" + ty for ty in types}
            if "モニターが読む状態変数の宣言" in phrase:
                out.add("csdf_monitor_reads")
            elif "モニター" in phrase:
                out |= {"csdf_monitor_init", "csdf_monitor"}
            if "目的関数" in phrase:
                out.add("csdf_objective")
            if "対称判定子" in phrase:
                out |= {"is_symmetric_" + ty for ty in sorted(set(var_types) | set(chan_types))}
        return out

    return names(required), names(optional)


def animation(defs):
    return drivers.animation(COIN_BOX, defs, [("INIT",), ("MOVES",), ("FIRE", COIN2),
                                               ("SET", {"state_id": "Idle", "vars": {"n": 1}})])


def testgen_steps():
    return drivers.testgen_driver(COIN_BOX, Defs(LINKED), 6)


# The scenario of each section: a run of its prototype that takes every path that asks DEFS for a name.
SCENARIOS = {
    "アニメーションドライバー": animation,
    "WASM アニメーションドライバー": animation,
    "有界モデル検査ドライバー": lambda defs: drivers.bmc(COIN_BOX, defs),
    "ガード網羅判定ドライバー": lambda defs: drivers.guard_coverage_lines(COIN_BOX, defs, [json.dumps({"version": 1, "events": [COIN2]})]),
    "差分テストドライバー": lambda defs: [drivers.difftest(COIN_BOX, defs, r) for r in
                                  [("INIT",), ("EVENTS", COIN_EDGE, IDLE0), ("IS_EVENT", COIN_EDGE, IDLE0, COIN2),
                                   ("TRANS", COIN_EDGE, IDLE0, COIN2)]],
    "トレースバリデーションドライバー": lambda defs: [drivers.trace_validation(COIN_BOX, defs, q) for q in
                                          [{"version": 1, "type": "TRACE", "events": [COIN2]},
                                           {"version": 1, "type": "FAILURE", "events": [COIN2],
                                            "refusals": [{"channel": "coin", "value": 2}]}]],
    "トレース標本ドライバー": lambda defs: drivers.tracesamp(COIN_BOX, defs, 2),
    "拒否集合ドライバー": lambda defs: drivers.refusals(COIN_BOX, defs, [[], [COIN2]], ALPHABET),
    "実装ドライバー": lambda defs: drivers.impl(COIN_BOX, defs, ['{"channel": "coin", "value": 2}', '{"event": "vend"}']),
    "テスト生成ドライバー": lambda defs: drivers.testgen_driver(COIN_BOX, defs, 6),
    "テストドライバー": lambda defs: drivers.test_driver(COIN_BOX, defs, drivers.ModelAdapter(LAX_COIN_BOX, ALPHABET),
                                                testgen_steps(), ALPHABET),
}


def only(names):
    return Defs({n: LINKED[n] for n in names})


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
        required, optional = listed(("フィールドの型の serialize。", ""), COIN_BOX)
        d = only(required)
        with self.assertRaises(Missing):
            drivers.refusals(COIN_BOX, d, [[COIN2]], ALPHABET)

    def test_counterexample_a_monitor_on_the_defs_line_fails_the_check(self):
        required, _ = listed(("モニター、フィールドの型の serialize、状態変数とフィールドの型の対称判定子。", ""), COIN_BOX)
        with self.assertRaises(Missing):
            drivers.bmc(COIN_BOX, only(required))

    def test_counterexample_a_line_with_a_name_the_prototype_does_not_need_fails_the_check(self):
        required, _ = listed(("フィールドの型の serialize と deserialize。", ""), COIN_BOX)
        d = only(required)
        drivers.tracesamp(COIN_BOX, d, 2)
        self.assertNotEqual(d.used, required)


if __name__ == "__main__":
    unittest.main()
