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
from model import TICK, internal, out_edges
from traces import traces
from typed import Defs, event_json, event_of
from typed_examples import COIN_BOX, LINKED, ALPHABET, LAX_COIN_BOX

DEPTH = 3


def bound(samples):
    return {tuple(event_of(COIN_BOX, Defs(LINKED), j) for j in s) for s in samples}


def samples_are_the_traces(samples, depth=DEPTH):
    return len(samples) == len(bound(samples)) and bound(samples) == traces(COIN_BOX.model, depth)


def refusals_are_the_maximal_failures(written, depth=DEPTH):
    """Each written (trace, refusal) is a failure of the model, and the refusals of a trace are those of its stable
    states that no other refusal of the trace contains."""
    fs = failures(COIN_BOX.model, depth, [b for b in ALPHABET if b != TICK])
    got = {(bound([t]).pop(), frozenset(bound([r]).pop())) for t, r in written}
    want = set()
    for t in {t for t, _ in got}:
        rs = {r for t2, r in fs if t2 == t}
        want |= {(t, r) for r in rs if not any(r < r2 for r2 in rs)}
    return got == want


def all_traces(depth=DEPTH):
    return [[event_json(COIN_BOX, Defs(LINKED), b) for b in t] for t in sorted(traces(COIN_BOX.model, depth), key=repr)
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
                labelled = {b for e in out_edges(m, q) for b in m.events(e, q)
                             if not internal(b)}
                r = [b for b in alphabet if b not in labelled]
                if r:
                    out.append((tj, [event_json(t, defs, b) for b in r]))
    return out


class TraceSamplingTest(unittest.TestCase):
    def test_the_samples_are_the_traces_of_the_model_up_to_the_depth(self):
        self.assertTrue(samples_are_the_traces(drivers.tracesamp(COIN_BOX, Defs(LINKED), DEPTH)))

    def test_the_empty_trace_is_a_sample(self):
        self.assertIn([], drivers.tracesamp(COIN_BOX, Defs(LINKED), DEPTH))

    def test_counterexample_a_sampler_that_takes_every_guard_as_true_writes_a_sample_the_model_does_not_have(self):
        samples = drivers.tracesamp(unguarded(COIN_BOX), Defs(LINKED), DEPTH)
        self.assertIn([{"type": "CHANNEL", "name": "coin", "value": 2}] * 2, samples)
        self.assertFalse(samples_are_the_traces(samples))

    def test_counterexample_a_sampler_that_lets_tick_end_every_trace_writes_a_sample_the_model_does_not_have(self):
        samples = drivers.tracesamp(COIN_BOX, Defs(LINKED), DEPTH)
        samples += [s + [{"type": "TICK"}] for s in samples if len(s) < DEPTH and {"type": "TICK"} not in s]
        self.assertFalse(samples_are_the_traces(samples))


class RefusalsTest(unittest.TestCase):
    def test_the_refusals_are_the_maximal_failures_of_the_model(self):
        written = drivers.refusals(COIN_BOX, Defs(LINKED), all_traces(), ALPHABET)
        self.assertTrue(written)
        self.assertTrue(refusals_are_the_maximal_failures(written))

    def test_after_a_refund_the_box_refuses_vend_and_tick_only(self):
        c1, c2 = {"type": "CHANNEL", "name": "coin", "value": 1}, {"type": "CHANNEL", "name": "coin", "value": 2}
        self.assertEqual(drivers.refusals(COIN_BOX, Defs(LINKED), [[c1, c2]], ALPHABET),
                         [([c1, c2], [{"type": "EVENT", "name": "vend"}, {"type": "TICK"}])])

    def test_a_stable_state_that_refuses_nothing_gives_the_empty_refusal(self):
        self.assertEqual(drivers.refusals(COIN_BOX, Defs(LINKED), [[]], [("coin", 1)]), [([], [])])

    def test_counterexample_the_empty_refusal_left_out_misses_a_specification_that_diverges(self):
        # Idle of the specification refunds for ever: after the empty trace it has no stable state, so no failure.
        diverging = replace(COIN_BOX, model=replace(
            COIN_BOX.model, guard=lambda e, s, b: True if e == "e_refund" else COIN_BOX.model.guard(e, s, b)))
        alphabet, spec = [("coin", 1)], replace(COIN_BOX, model=diverging.model)
        query = lambda t, r: json.dumps({"version": 1, "events": t, "refusals": r})
        found = [query(t, r) for t, r in drivers.refusals(COIN_BOX, Defs(LINKED), [[]], alphabet)]
        self.assertEqual(drivers.trace_validation_lines(spec, Defs(LINKED), found)[0], 6)
        self.assertEqual(drivers.trace_validation_lines(spec, Defs(LINKED), [q for q in found if json.loads(q)["refusals"]])[0], 0)

    def test_counterexample_refusals_of_unstable_states_hold_an_event_a_stable_state_accepts(self):
        written = refusals_of_every_state(COIN_BOX, Defs(LINKED), all_traces(), ALPHABET)
        self.assertFalse(refusals_are_the_maximal_failures(written))

    def test_counterexample_refusals_that_ignore_the_guards_are_too_small(self):
        written = refusals_without_guards(COIN_BOX, Defs(LINKED), all_traces(), ALPHABET)
        self.assertFalse(refusals_are_the_maximal_failures(written))


class PipelineTest(unittest.TestCase):
    """The lines the samplers write are queries the trace validation executable reads: the samples of the model and
    the refusals after them are all members, so the executable ends with 0; a query of no trace ends it with 6, and
    an unknown field with 4, with or without a query of no trace."""

    def queries(self):
        samples = drivers.tracesamp(COIN_BOX, Defs(LINKED), DEPTH)
        written = drivers.refusals(COIN_BOX, Defs(LINKED), samples, ALPHABET)
        return ([json.dumps({"version": 1, "events": s}) for s in samples] +
                [json.dumps({"version": 1, "events": t, "refusals": r}) for t, r in written])

    def test_the_samples_and_their_refusals_are_all_members(self):
        status, out = drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), self.queries())
        self.assertEqual(status, 0)
        self.assertEqual(len(out), len(self.queries()))

    def test_a_misspelt_refusals_is_unreadable_not_a_trace(self):
        bad = json.dumps({"version": 1, "events": [], "refusal": []})
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), [bad])[0], 4)

    def test_a_query_of_no_trace_ends_with_6(self):
        bad = json.dumps({"version": 1, "events": [{"type": "EVENT", "name": "vend"}]})
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), self.queries() + [bad])[0], 6)

    def test_an_unknown_field_ends_with_4_even_with_a_query_of_no_trace(self):
        bad = json.dumps({"version": 1, "events": [], "guard": True})
        no = json.dumps({"version": 1, "events": [{"type": "EVENT", "name": "vend"}]})
        for lines in ([bad], [bad, no], [no, bad]):
            with self.subTest(lines=lines):
                self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), lines)[0], 4)


class SampledAlphabetTest(unittest.TestCase):
    """The alphabet made of the events of the samples of the specification, one event deeper than the samples of the
    implementation, finds what the alphabet of every event finds (the example of DRIVER_ja.md's 拒否集合ドライバー).

    Counterexamples: after coin.2 the box vends and STUCK does not. The samples of STUCK have no vend, and neither have
    those of the box up to the depth of the samples of STUCK, so either alphabet misses the refusal of vend."""
    # An implementation of the coin box that never vends.
    STUCK = replace(COIN_BOX, model=replace(COIN_BOX.model, guard=lambda e, s, b: (
        e != "e_vend" and COIN_BOX.model.guard(e, s, b))))

    def alphabet(self, t, depth):
        events = {event_of(t, Defs(LINKED), j) for s in drivers.tracesamp(t, Defs(LINKED), depth) for j in s}
        return sorted(events, key=repr)

    def status(self, impl, depth, alphabet):
        """The status of the trace validation executable of the box on the refusals of impl."""
        samples = drivers.tracesamp(impl, Defs(LINKED), depth)
        written = drivers.refusals(impl, Defs(LINKED), samples, alphabet)
        return drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), [
            json.dumps({"version": 1, "events": t, "refusals": r}) for t, r in written])[0]

    def test_the_deeper_samples_of_the_specification_find_what_every_event_finds(self):
        for name, impl, want in (("box", COIN_BOX, 0), ("stuck", self.STUCK, 6), ("lax", LAX_COIN_BOX, None)):
            for depth in range(1, DEPTH + 1):
                with self.subTest(impl=name, depth=depth):
                    got = self.status(impl, depth, self.alphabet(COIN_BOX, depth + 1))
                    self.assertEqual(got, self.status(impl, depth, ALPHABET))
                    if want is not None:
                        self.assertEqual(got, want)

    def test_counterexample_the_samples_of_the_implementation_miss_the_event_it_never_takes(self):
        for depth in range(1, DEPTH + 1):
            with self.subTest(depth=depth):
                self.assertEqual(self.status(self.STUCK, depth, self.alphabet(self.STUCK, depth + 1)), 0)

    def test_counterexample_samples_of_the_specification_no_deeper_miss_the_event_after_the_longest_trace(self):
        self.assertEqual(self.status(self.STUCK, 1, self.alphabet(COIN_BOX, 1)), 0)


if __name__ == "__main__":
    unittest.main()
