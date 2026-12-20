"""The requests to the animation driver (ANIMATION_JSON_ja.md) on the coin box, and the state transition model of the
driver in DRIVER_ja.md, which the prototype's sessions follow.

Counterexamples: a session left out that stood for the newest of several would walk another session than the one meant;
a view that offered the edges without the events whose post-condition allows no state would hide that the model is
stuck there."""
import json
import os
import re
import unittest
from dataclasses import replace

import load  # noqa: F401  (the import path)
import csdf_text
import drivers
from anim import Animation
from typed import Defs
from typed_examples import COIN_BOX, LINKED

DRIVER = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "DRIVER_ja.md")
C2, VEND, END = {"channel": "coin", "value": 2}, {"event": "vend"}, {"end": True}
OPS = ("new", "show", "choose", "back", "close")


def twice(m, edge):
    """m whose edge has two post-states: that of m, and the pre-state."""
    return replace(m, trans=lambda e, s, b: m.trans(e, s, b) + [s] if e == edge else m.trans(e, s, b))


def stuck(m, edge):
    """m whose edge's post-condition allows no state."""
    return replace(m, trans=lambda e, s, b: [] if e == edge else m.trans(e, s, b))


class AnimTest(unittest.TestCase):
    def setUp(self):
        self.a = Animation(COIN_BOX, Defs(LINKED))

    def ask(self, op, **fields):
        return self.a.handle({"version": 1, "op": op, **fields})

    def started(self):
        return self.ask("choose", session=self.ask("new")["session"], choice=0)

    def event(self, v, ev):
        """The view after the choice of the first pair of the event ev."""
        return self.ask("choose", session=v["session"], choice=[c["event"] for c in v["choices"]].index(ev))

    def walk(self, *events):
        """The view after the first initial state, and each event and its first post-state."""
        v = self.started()
        for ev in events:
            v = self.event(v, ev)
            if v["phase"] == "selecting_post_state":
                v = self.ask("choose", session=v["session"], choice=0)
        return v

    def test_a_new_session_offers_the_initial_states(self):
        v = self.ask("new")
        self.assertEqual((v["phase"], v["events"]), ("selecting_initial_state", []))
        self.assertEqual(len(v["choices"]), len(COIN_BOX.model.init()))

    def test_an_event_then_one_of_its_post_states_is_chosen(self):
        self.a = Animation(replace(COIN_BOX, model=twice(COIN_BOX.model, "e_coin")), Defs(LINKED))
        before = self.started()
        self.assertEqual(before["phase"], "selecting_event")
        chosen = self.event(before, C2)
        self.assertEqual((chosen["phase"], chosen["chosen"]["event"]), ("selecting_post_state", C2))
        self.assertEqual((chosen["state"], chosen["events"]), (before["state"], []))
        self.assertEqual(len(chosen["choices"]), 2)
        after = self.ask("choose", session=before["session"], choice=1)
        self.assertEqual((after["phase"], after["state"], after["events"]), ("selecting_event", chosen["choices"][1], [C2]))

    def test_an_event_of_no_post_state_is_offered_and_has_no_choice_after_it(self):
        self.a = Animation(replace(COIN_BOX, model=stuck(COIN_BOX.model, "e_coin")), Defs(LINKED))
        v = self.event(self.started(), C2)
        self.assertEqual((v["phase"], v["choices"], v["events"]), ("selecting_post_state", [], []))

    def test_the_end_ends_the_session_without_a_post_state(self):
        before = self.walk(C2, VEND)
        v = self.event(before, END)
        self.assertEqual((v["phase"], v["state"], v["choices"]), ("ended", before["state"], []))
        self.assertEqual(v["events"], [C2, VEND, END])

    def test_the_events_of_a_view_are_a_trace_of_the_model(self):
        v = self.walk(C2, VEND)
        line = json.dumps({"version": 1, "events": v["events"]})
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), [line])[0], 0)

    def test_an_event_by_hand_offers_the_values_the_input_enumerator_leaves_out(self):
        by_hand, v = {"channel": "coin", "value": 3}, self.walk()
        self.assertNotIn(by_hand, [c["event"] for c in v["choices"]])
        offered = self.ask("show", session=v["session"], event=by_hand)["choices"]
        self.assertEqual([c["event"] for c in offered], [by_hand])
        self.assertEqual(self.ask("choose", session=v["session"], event=by_hand, choice=0)["chosen"], offered[0])

    def test_an_event_by_hand_whose_guard_is_false_offers_nothing(self):
        v = self.ask("show", session=self.walk()["session"], event={"channel": "coin", "value": 4})
        self.assertEqual(v["choices"], [])

    def test_back_undoes_one_choice_at_a_time(self):
        views = [self.ask("new")]
        for _ in range(3):
            views.append(self.ask("choose", choice=0))
        for v in reversed(views[:-1]):
            self.assertEqual(self.ask("back"), v)

    def test_a_request_that_cannot_be_is_an_error_and_changes_nothing(self):
        v = self.ask("new")
        for op, fields in (("back", {}), ("choose", {"choice": 99}), ("choose", {"choice": -1}), ("choose", {}),
                           ("show", {"session": "none"}), ("show", {"event": C2}), ("fly", {}), ("show", {"color": 1}),
                           ("new", {"choice": 0}), ("show", {"version": 2})):
            with self.subTest(op, **fields):
                self.assertEqual(set(self.ask(op, **fields)), {"version", "error"})
        self.assertEqual(self.ask("show"), v)

    def test_the_session_may_be_left_out_only_when_there_is_one(self):
        v = self.ask("new")
        self.assertEqual(self.ask("show"), v)
        w = self.ask("new")
        self.assertIn("error", self.ask("show"))
        self.assertEqual(self.ask("list")["sessions"], [v["session"], w["session"]])
        self.assertEqual(self.ask("close", session=v["session"])["closed"], v["session"])
        self.assertEqual(self.ask("show"), w)


def diagrams():
    """{name: the IR JSON} of the diagrams DRIVER_ja.md shows."""
    with open(DRIVER, encoding="utf-8") as f:
        texts = re.findall(r"^```plantuml\n(@startuml.*?@enduml)\n```$", f.read(), re.S | re.M)
    return {m["name"]: m for m in map(csdf_text.read, texts)}


class ModelTest(unittest.TestCase):
    """The state transition model of the driver in DRIVER_ja.md against the prototype."""

    def moves(self, depth):
        """{(phase or None, operation, phase or None)}: what the requests of at most depth choices do, None standing
        for a session that is not there. A request an error answers does nothing."""
        a = Animation(COIN_BOX, Defs(LINKED))

        def ask(path):
            """The reply to the last request of path, after the others."""
            a.sessions.clear()
            for req in path:
                v = a.handle({"version": 1, **req})
            return v

        out, paths = {(None, "new", ask([{"op": "new"}])["phase"])}, [[{"op": "new"}]]
        for _ in range(depth):
            nxt = []
            for path in paths:
                v = ask(path)
                for req in [{"op": "show"}, {"op": "back"}, {"op": "close"}] + \
                        [{"op": "choose", "choice": i} for i in range(len(v["choices"]))]:
                    w = ask(path + [req])
                    if "error" not in w:
                        out.add((v["phase"], req["op"], w.get("phase")))
                        if req["op"] == "choose":
                            nxt.append(path + [req])
            paths = nxt
        return out

    def drawn(self):
        """The same of the local diagram of the sessions."""
        [p] = diagrams()["animation_driver"]["promotes"].values()
        b = csdf_text.local_of(p)
        return {(e.get("src"), e["pattern"]["name"], e.get("dst")) for e in b["start_edges"] + b["edges"] + b["end_edges"]}

    def test_the_sessions_follow_the_model(self):
        self.assertEqual(self.moves(7), self.drawn())

    def test_the_model_of_animcmd_is_a_diagram(self):
        self.assertIn("animcmd", diagrams())


if __name__ == "__main__":
    unittest.main()
