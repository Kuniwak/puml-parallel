"""The requests to the differential test driver (DIFFTEST_JSON_ja.md) on the coin box. The harness starts the driver as a
child process, and writes a request after it has read the reply to the one before.

Counterexample: a driver that replies once it has read every request leaves the harness waiting."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs
from typed_examples import COIN_BOX, LINKED

M = COIN_BOX.model
COIN = "Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x"
IDLE0, C2 = {"state_id": "Idle", "vars": {"n": 0}}, {"channel": "coin", "value": 2}


def lines(*requests):
    return [json.dumps({"version": 1, **r}) for r in requests]


def replies(ls):
    return [json.loads(x) for x in drivers.difftest_lines(COIN_BOX, Defs(LINKED), ls)]


class DifftestTest(unittest.TestCase):
    def test_a_reply_per_request_in_their_order(self):
        at = {"edge": COIN, "state": IDLE0}
        self.assertEqual(replies(lines({"op": "init"}, {"op": "is_event", **at, "event": C2}, {"op": "guard", **at, "event": C2},
                                       {"op": "trans", **at, "event": C2})),
                         [{"version": 1, "states": [IDLE0]}, {"version": 1, "holds": True}, {"version": 1, "holds": True},
                          {"version": 1, "states": [{"state_id": "Idle", "vars": {"n": 2}}]}])

    def test_an_internal_event_goes_to_the_driver_as_the_driver_wrote_it(self):
        for name in (M.name(e) for src, e, _ in M.edges if src == "Idle"):
            at = {"edge": name, "state": IDLE0}
            [events] = replies(lines({"op": "events", **at}))
            for ev in events["events"]:
                self.assertEqual(replies(lines({"op": "is_event", **at, "event": ev})), [{"version": 1, "holds": True}])

    def test_a_request_the_driver_does_not_take_is_an_error_and_the_next_is_answered(self):
        bad = [{"op": "fly"}, {"op": "init", "color": 1}, {"op": "init", "version": 2}, {"op": "init", "post_state": IDLE0},
               {"op": "events", "edge": "none", "state": IDLE0}, {"op": "events", "edge": COIN}]
        for r in bad:
            with self.subTest(r):
                error, after = replies(lines(r, {"op": "init"}))
                self.assertEqual(set(error), {"version", "error"})
                self.assertIn("states", after)

    def test_the_driver_replies_before_it_reads_the_next_request(self):
        read = []

        def requests():
            for x in lines({"op": "init"}, {"op": "edges"}):
                read.append(x)
                yield x

        next(drivers.difftest_lines(COIN_BOX, Defs(LINKED), requests()))
        self.assertEqual(len(read), 1)


if __name__ == "__main__":
    unittest.main()
