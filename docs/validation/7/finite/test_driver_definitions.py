"""DRIVER_ja.md shows in each driver's section the table of the definitions of DEFS and of the model extension file the
driver needs, or says that it needs none. For each driver with a prototype here, the test reads the table, runs the
prototype on the components of the coin box with the listed names of each file only, and checks that every listed name
is needed (without it the prototype cannot give its output, as the build that links it fails) and that the table is
complete (the prototype asks for no other name)."""
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
import drivers
from anim import Animation
from dataclasses import replace
from model import components
from typed import Defs, Missing
from typed_examples import LAX_COIN_BOX, DEFS, MODEL_DEFS, LINKED, ALPHABET
from typed_examples import COIN_BOX as PATTERNED

DRIVER = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "DRIVER_ja.md")
# The coin box as a driver gets it: its components alone.
COIN_BOX = replace(PATTERNED, model=components(PATTERNED.model))
COIN2 = {"type": "CHANNEL", "name": "coin", "value": 2}


COIN_EDGE = "Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x"
IDLE0 = {"state_id": "Idle", "vars": {"n": 0}}


NONE = "このドライバーは、DEFS とモデル拡張ファイルの定義を要しない。"
HEAD = ["定義", "ファイル", "必須"]  # of the table of the definitions a driver needs
# The third cell of a definition that a driver needs only when it is built with a reduction, with a run of that driver.
WHEN_BUILT_WITH = {
    "`symmetry` を有効にするとき": lambda defs: drivers.bmc(COIN_BOX, defs, **drivers.symmetry_reduction(defs, lambda s: [])),
    "`hints` を有効にするとき": lambda defs: drivers.bmc(drivers.with_hints(COIN_BOX, defs), defs),
}
NEEDED = {"はい": True, **{when: when for when in WHEN_BUILT_WITH}}  # what the third cell says
FILES = {"DEFS": DEFS, "モデル拡張ファイル": MODEL_DEFS}


def tables():
    """{section title: [(definition, file, when the driver needs it: True for always, or a key of WHEN_BUILT_WITH)]}, [] for
    the section that says it needs none."""
    out, title, inside = {}, None, False
    with open(DRIVER, encoding="utf-8") as f:
        for line in f:
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            if line.startswith("## "):
                title = line[3:].strip()
            elif line.startswith(NONE):
                out[title] = []
            elif cells == HEAD:
                out[title], inside = [], True
            elif inside and not line.startswith("|"):
                inside = False
            elif inside and not cells[0].startswith(":"):
                out[title].append((cells[0], cells[1], NEEDED[cells[2]]))
    return out


def listed(rows, t):
    """The names the rows list for the typed model t, that the driver always needs. A name its row's file does not define
    is lost, so that the prototype misses it."""
    return listed_when(True, rows, t)


def listed_when(when, rows, t):
    return set().union(*(names_of(d, t) & set(FILES[f]) for d, f, needed in rows if needed == when))


def names_of(definition, t):
    """The names of the definition a row lists."""
    for phrase, name in (("モニターが読む状態変数の宣言", "csdf_monitor_reads"),
                         ("補助の状態の変換子", "csdf_monitor_permute"), ("モニターの初期化子", "csdf_monitor_init"),
                         ("モニターの更新子", "csdf_monitor"), ("目的関数", "csdf_objective"), ("項目列挙子", "csdf_items"),
                         ("網羅判定子", "csdf_covers"), ("項目の serialize", "csdf_item_json")):
        if phrase in definition:
            return {name}
    of = {"状態変数の型の": {ty for vs in t.var_types.values() for ty in vs.values()},
          "フィールドの型の": set(t.channel_types.values())}
    prefix = {"serialize": "to_json_", "deserialize": "from_json_", "対称判定子": "is_symmetric_"}
    [(types, kind)] = [(of[o], definition[len(o):]) for o in of if definition.startswith(o)]
    return {prefix[re.sub(r"\[(.*?)\]\(.*?\)", r"\1", kind).strip()] + ty for ty in types}


def animation(defs):
    a = Animation(COIN_BOX, defs)
    return [a.handle({"version": 1, **r}) for r in
            [{"method": "NEW"}, {"method": "CHOOSE_INITIAL_STATE", "choice": 0}, {"method": "CHOOSE_EVENT", "event": COIN2, "choice": 0}]]


STEPS = [json.dumps({"version": 1, "steps": [drivers.perform(COIN2)]})]


# The scenario of each section: a run of its prototype that takes every path that asks DEFS for a name.
SCENARIOS = {
    "アニメーションドライバー": animation,
    "WASM アニメーションドライバー": animation,
    "有界モデル検査ドライバー": lambda defs: drivers.bmc(COIN_BOX, defs),
    "ガード網羅判定ドライバー": lambda defs: drivers.guard_coverage_lines(COIN_BOX, defs, STEPS),
    "差分テストドライバー": lambda defs: [drivers.difftest(COIN_BOX, defs, r) for r in
                                  [{"version": 1, "method": "INIT"},
                                   {"version": 1, "method": "EVENTS", "edge": COIN_EDGE, "state": IDLE0},
                                   {"version": 1, "method": "TRANS", "edge": COIN_EDGE, "state": IDLE0, "event": COIN2}]],
    "トレースバリデーションドライバー": lambda defs: [drivers.trace_validation(COIN_BOX, defs, q) for q in
                                          [{"version": 1, "events": [COIN2]},
                                           {"version": 1, "events": [COIN2],
                                            "refusals": [{"type": "CHANNEL", "name": "coin", "value": 2}]}]],
    "トレース標本ドライバー": lambda defs: drivers.tracesamp(COIN_BOX, defs, 2),
    "拒否集合ドライバー": lambda defs: drivers.refusals(COIN_BOX, defs, [[], [COIN2]], ALPHABET),
    "実装ドライバー": lambda defs: drivers.impl(COIN_BOX, defs, ['{"type": "CHANNEL", "name": "coin", "value": 2}', '{"type": "EVENT", "name": "vend"}']),
    "テスト生成ドライバー": lambda defs: drivers.testgen_driver(COIN_BOX, defs, 6, 100, 100, STEPS),
    "テストドライバー": lambda defs: drivers.test_driver(COIN_BOX, defs, drivers.ModelAdapter(LAX_COIN_BOX, defs, ALPHABET),
                                                STEPS, ALPHABET),
}


def only(names):
    return Defs({n: LINKED[n] for n in names})


class DriverDefinitionsTest(unittest.TestCase):
    def test_every_section_with_a_prototype_has_a_table(self):
        self.assertLessEqual(set(SCENARIOS), set(tables()))

    def test_the_prototype_asks_for_no_name_its_table_does_not_list(self):
        for title, run in SCENARIOS.items():
            with self.subTest(title):
                required = listed(tables()[title], COIN_BOX)
                d = only(required)
                run(d)
                self.assertLessEqual(d.used, required)

    def test_without_any_one_required_name_the_prototype_cannot_give_its_output(self):
        for title, run in SCENARIOS.items():
            required = listed(tables()[title], COIN_BOX)
            for name in sorted(required):
                with self.subTest(title, missing=name):
                    with self.assertRaises(Missing):
                        run(only(required - {name}))

    def test_a_driver_built_with_a_reduction_needs_the_name_listed_for_it_and_no_other(self):
        rows = tables()["有界モデル検査ドライバー"]
        self.assertEqual({needed for _, _, needed in rows} - {True}, set(WHEN_BUILT_WITH))
        for when, run in WHEN_BUILT_WITH.items():
            with self.subTest(when):
                required, more = listed(rows, COIN_BOX), listed_when(when, rows, COIN_BOX)
                run(only(required | more))
                with self.assertRaises(Missing):
                    run(only(required))

    def test_counterexample_a_table_without_a_name_the_prototype_needs_fails_the_check(self):
        required = listed([("フィールドの型の serialize", "DEFS", True)], COIN_BOX)
        d = only(required)
        with self.assertRaises(Missing):
            drivers.refusals(COIN_BOX, d, [[COIN2]], ALPHABET)

    def test_counterexample_a_monitor_in_defs_fails_the_check(self):
        required = listed([(d, "DEFS", n) for d, _, n in tables()["有界モデル検査ドライバー"]], COIN_BOX)
        with self.assertRaises(Missing):
            drivers.bmc(COIN_BOX, only(required))

    def test_counterexample_a_table_with_a_name_the_prototype_does_not_need_fails_the_check(self):
        required = listed([("フィールドの型の serialize", "DEFS", True), ("フィールドの型の deserialize", "DEFS", True)], COIN_BOX)
        d = only(required)
        drivers.tracesamp(COIN_BOX, d, 2)
        self.assertNotEqual(d.used, required)


if __name__ == "__main__":
    unittest.main()
