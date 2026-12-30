"""What the executable of the test generation driver reads and writes (DRIVER_ja.md, TEST_GENERATION_JSON_ja.md), on the
coin box: the file of -steps-jsonl, the lines of the standard output and the report on the standard error."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
import testgen
from typed import Defs
from typed_examples import COIN_BOX, LINKED

DEFS = Defs(LINKED)
C2, VEND = {"type": "CHANNEL", "name": "coin", "value": 2}, {"type": "EVENT", "name": "vend"}


def line(*steps, **more):
    return json.dumps({"version": 1, "steps": [drivers.perform(s) for s in steps], **more})


def run(*lines, max_events=6, max_places=100, max_items=100):
    return drivers.testgen_driver(COIN_BOX, DEFS, max_events, max_places, max_items, lines)


class TestGenerationDriverTest(unittest.TestCase):
    def test_the_given_lines_come_first_as_they_are(self):
        given = '{ "version": 1,  "steps": [] }', line(C2, VEND)
        status, out, _ = run(*given)
        self.assertEqual((status, tuple(out[:2])), (0, given))
        self.assertGreater(len(out), 2)

    def test_an_empty_file_is_as_no_file(self):
        self.assertEqual(run(), drivers.testgen_driver(COIN_BOX, DEFS, 6, 100, 100))

    def test_the_output_given_back_adds_nothing_to_an_objective_that_is_reached(self):
        defs = Defs({**LINKED, "csdf_objective": lambda guard_tree, certain, possible: testgen.edge_coverage(guard_tree, possible)})
        run = lambda *lines: drivers.testgen_driver(COIN_BOX, defs, 6, 100, 100, lines)[1]
        self.assertEqual(run(*run()), run())

    def test_every_bad_line_is_told_and_nothing_is_written(self):
        status, out, err = run(line(C2, C2), line(C2), line(C2, extra=0), line(VEND), "[]")
        self.assertEqual((status, out), (4, []))
        self.assertEqual([e.split(":")[0] for e in err], ["line 1", "line 3", "line 4", "line 5"])
        self.assertIn("step 2", err[0])
        self.assertIn("step 1", err[2])

    def test_the_report_gives_each_edge_by_its_name_and_each_leaf_by_its_number_and_its_text(self):
        [report] = run()[2]
        got = json.loads(report)
        self.assertEqual(got["version"], 1)
        coin = COIN_BOX.model.name("e_coin")
        self.assertIs(got["truncated"], False)
        self.assertEqual([x for x in got["items"] if x["item"].get("edge") == coin],
                         [{"item": {"type": "EDGE", "edge": coin}, "status": "COVERED"},
                          {"item": {"type": "LEAF", "edge": coin, "leaf": 0, "text": "x > 0"}, "status": "UNREACHABLE"},
                          {"item": {"type": "LEAF", "edge": coin, "leaf": 1, "text": "n + x <= 3"}, "status": "COVERED"}])

    def test_the_report_gives_each_pair_by_the_events_of_its_traces_alone(self):
        got = json.loads(run(max_items=10 ** 6)[2][0])["items"]
        pairs = [x["item"] for x in got if x["item"]["type"] == "BEHAVIOR"]
        # After coin.2 the box goes on as at the start: it takes coin.2 again.
        self.assertIn({"type": "BEHAVIOR", "trace": [C2], "as": []}, pairs)
        self.assertTrue(all(set(x) == {"type", "trace", "as"} for x in pairs))
        self.assertTrue(all(e["type"] in ("CHANNEL", "EVENT", "TICK") for x in pairs for e in x["trace"] + x["as"]))
        self.assertEqual(len({json.dumps(x) for x in pairs}), len(pairs))

    def test_the_report_holds_the_first_items_alone_when_there_are_more(self):
        got = json.loads(run(max_items=2)[2][0])
        self.assertEqual((got["truncated"], len(got["items"])), (True, 2))

    def test_the_status_is_0_with_items_left(self):
        status, out, [report] = run(max_events=0, max_places=0)
        self.assertEqual((status, out), (0, []))
        self.assertEqual({x["status"] for x in json.loads(report)["items"]}, {"UNKNOWN"})


if __name__ == "__main__":
    unittest.main()
