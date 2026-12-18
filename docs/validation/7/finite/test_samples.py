"""The trace sampling and refusals drivers (DRIVER_ja.md, E29) on the coin box: every sample is a trace of the model
and every trace up to the depth is sampled; every refusal written is a failure of the model, and a subset-maximal one.

Counterexamples: a sampler that takes every guard as true, or that lets ✓ end every trace, writes a sample the model
does not have; a refusals driver that also takes the unstable states writes a refusal holding an event a stable state
accepts; and one that ignores the guards when it asks what a state accepts writes refusals too small."""
import json
import unittest
from dataclasses import replace

import load  # noqa: F401  (the import path)
import drivers
from failures import failures, initials, stable
from model import TICK, pattern_events_finite, internal, out_edges
from traces import traces
from typed import Defs, event_json, event_of
from typed_examples import COIN_BOX, DEFS, ALPHABET

DEPTH = 3


def bound(samples):
    return {tuple(event_of(COIN_BOX, Defs(DEFS), j) for j in s) for s in samples}


def samples_are_the_traces(samples, depth=DEPTH):
    return len(samples) == len(bound(samples)) and bound(samples) == traces(COIN_BOX.model, depth)


def refusals_are_the_maximal_failures(written, depth=DEPTH):
    """Each written (trace, refusal) is a failure of the model, and the refusals of a trace are those of its stable
    states that no other refusal of the trace contains, the empty one left out."""
    fs = failures(COIN_BOX.model, depth, [b for b in ALPHABET if b != TICK])
    got = {(bound([t]).pop(), frozenset(bound([r]).pop())) for t, r in written}
    want = set()
    for t in {t for t, _ in got}:
        rs = {r for t2, r in fs if t2 == t}
        want |= {(t, r) for r in rs if r and not any(r < r2 for r2 in rs)}
    return got == want


def all_traces(depth=DEPTH):
    return [[event_json(COIN_BOX, Defs(DEFS), b) for b in t] for t in sorted(traces(COIN_BOX.model, depth), key=repr)
            if TICK not in t]


def unguarded(t):
    return replace(t, model=replace(t.model, guard=lambda e, s, b: True, trans=lambda e, s, b: (
        t.model.trans(e, s, b) if e != "e_coin" else [("Idle", s[1] + b[1])])))


def refusals_of_every_state(t, defs, traces_json, alphabet):
    """The counterexample: R_q for every state q after the trace, stable or not."""
    out = []
    for tj in traces_json:
        for q in drivers.after(t.model, [event_of(t, defs, j) for j in tj]):
            r = [b for b in alphabet if b not in initials(t.model, q)]
            if r:
                out.append((tj, [event_json(t, defs, b) for b in r]))
    return out


def refusals_without_guards(t, defs, traces_json, alphabet):
    """The counterexample: a state accepts every event an edge out of it is labelled with, whatever the guard."""
    m, out = t.model, []
    for tj in traces_json:
        for q in drivers.after(m, [event_of(t, defs, j) for j in tj]):
            if stable(m, q):
                labelled = {b for e in out_edges(m, q) for b in pattern_events_finite(m, m.label(e)[1], lambda ks: None)
                             if not internal(b)}
                r = [b for b in alphabet if b not in labelled]
                if r:
                    out.append((tj, [event_json(t, defs, b) for b in r]))
    return out


class TraceSamplingTest(unittest.TestCase):
    def test_the_samples_are_the_traces_of_the_model_up_to_the_depth(self):
        self.assertTrue(samples_are_the_traces(drivers.tracesamp(COIN_BOX, Defs(DEFS), DEPTH)))

    def test_the_empty_trace_is_a_sample(self):
        self.assertIn([], drivers.tracesamp(COIN_BOX, Defs(DEFS), DEPTH))

    def test_counterexample_a_sampler_that_takes_every_guard_as_true_writes_a_sample_the_model_does_not_have(self):
        samples = drivers.tracesamp(unguarded(COIN_BOX), Defs(DEFS), DEPTH)
        self.assertIn([{"channel": "coin", "value": 2}] * 2, samples)
        self.assertFalse(samples_are_the_traces(samples))

    def test_counterexample_a_sampler_that_lets_tick_end_every_trace_writes_a_sample_the_model_does_not_have(self):
        samples = drivers.tracesamp(COIN_BOX, Defs(DEFS), DEPTH)
        samples += [s + [{"end": True}] for s in samples if len(s) < DEPTH and {"end": True} not in s]
        self.assertFalse(samples_are_the_traces(samples))


class RefusalsTest(unittest.TestCase):
    def test_the_refusals_are_the_maximal_failures_of_the_model(self):
        written = drivers.refusals(COIN_BOX, Defs(DEFS), all_traces(), ALPHABET)
        self.assertTrue(written)
        self.assertTrue(refusals_are_the_maximal_failures(written))

    def test_after_a_refund_the_box_refuses_vend_and_tick_only(self):
        c1, c2 = {"channel": "coin", "value": 1}, {"channel": "coin", "value": 2}
        self.assertEqual(drivers.refusals(COIN_BOX, Defs(DEFS), [[c1, c2]], ALPHABET),
                         [([c1, c2], [{"event": "vend"}, {"end": True}])])

    def test_counterexample_refusals_of_unstable_states_hold_an_event_a_stable_state_accepts(self):
        written = refusals_of_every_state(COIN_BOX, Defs(DEFS), all_traces(), ALPHABET)
        self.assertFalse(refusals_are_the_maximal_failures(written))

    def test_counterexample_refusals_that_ignore_the_guards_are_too_small(self):
        written = refusals_without_guards(COIN_BOX, Defs(DEFS), all_traces(), ALPHABET)
        self.assertFalse(refusals_are_the_maximal_failures(written))


class PipelineTest(unittest.TestCase):
    """The lines the samplers write are queries the trace validation executable reads: the samples of the model and
    the refusals after them are all members, so the executable ends with 0; a query of no trace ends it with 1, and
    an unknown field with 2."""

    def queries(self):
        samples = drivers.tracesamp(COIN_BOX, Defs(DEFS), DEPTH)
        written = drivers.refusals(COIN_BOX, Defs(DEFS), samples, ALPHABET)
        return ([json.dumps({"version": 1, "type": "TRACE", "events": s}) for s in samples] +
                [json.dumps({"version": 1, "type": "FAILURE", "events": t, "refusals": r}) for t, r in written])

    def test_the_samples_and_their_refusals_are_all_members(self):
        status, out = drivers.trace_validation_lines(COIN_BOX, Defs(DEFS), self.queries())
        self.assertEqual(status, 0)
        self.assertEqual(len(out), len(self.queries()))

    def test_a_query_of_no_trace_ends_with_1(self):
        bad = json.dumps({"version": 1, "type": "TRACE", "events": [{"event": "vend"}]})
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(DEFS), self.queries() + [bad])[0], 1)

    def test_an_unknown_field_ends_with_2(self):
        bad = json.dumps({"version": 1, "type": "TRACE", "events": [], "guard": True})
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(DEFS), [bad])[0], 2)


if __name__ == "__main__":
    unittest.main()
