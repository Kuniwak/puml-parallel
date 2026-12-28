"""csdfirsort, csdfirevents, csdfirtranstable and csdfirdecorate (IR_COMMANDS_ja.md), with counterexamples."""
import copy
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import ir_tools
from csdf_text import write
import glue
import nl_glue
from builtin_json import utf16
from ir_tools import decorate, events, sort, transtable
from test_csdf_text import example


def coin_box():
    return copy.deepcopy(example("parallel", "input")["operands"][0])


def shuffled(m):
    """m with its states, channels and edges in reverse order."""
    m = copy.deepcopy(m)
    m["states"] = dict(reversed(list(m["states"].items())))
    m["channels"] = dict(reversed(list(m["channels"].items())))
    m["edges"].reverse()
    return m


def with_two_vars(m):
    """m whose state idle declares n and then a."""
    m = copy.deepcopy(m)
    v = m["states"]["idle"]["vars"]
    v.append({"name": "a", "type": copy.deepcopy(v[0]["type"])})
    return m


class SortTest(unittest.TestCase):
    def test_two_irs_that_differ_in_order_alone_are_written_alike_once_sorted(self):
        for m in (coin_box(), example("parallel", "output"), example("promotion-nested", "input")["operand"]):
            with self.subTest(states=list(m["states"])):
                self.assertEqual(sort(shuffled(m)), sort(m))
                self.assertEqual(write(sort(shuffled(m))), write(sort(m)))

    def test_a_promoted_ir_is_sorted_too(self):
        m = example("promotion-nested", "output")
        self.assertEqual(sort(shuffled(m)), sort(m))

    def test_sorting_twice_is_sorting_once(self):
        m = example("parallel", "output")
        self.assertEqual(sort(sort(m)), sort(m))

    def test_the_vars_of_a_state_keep_their_order(self):
        m = with_two_vars(coin_box())
        self.assertEqual([v["name"] for v in sort(m)["states"]["idle"]["vars"]], ["n", "a"])

    def test_counterexample_unsorted_irs_that_differ_in_order_alone_are_written_otherwise(self):
        m = coin_box()
        self.assertNotEqual(write(shuffled(m)), write(m))


class EventsTest(unittest.TestCase):
    def test_the_names_of_every_ir_or_of_all(self):
        irs = [coin_box(), example("hide", "output")]
        self.assertEqual(events(irs), ["coin", "vend"])
        self.assertEqual(events(irs, only_common=True), ["coin"])

    def test_the_names_of_a_promoted_model_are_those_of_its_local_events_and_not_the_dictionary_of_its_taus(self):
        self.assertEqual(events([example("promotion-single", "output")]), ["accept", "arrive", "remove"])

    def test_counterexample_a_lister_that_reads_the_original_of_a_tau_lists_a_hidden_event(self):
        def deep(ev):
            return deep(ev["original"]) if ev["type"] == "TAU" and ev["original"] else ev.get("name")
        with mock.patch.object(ir_tools, "pattern_name", deep):
            self.assertIn("vend", events([example("hide", "output")]))

    def test_names_are_in_the_order_of_code_points(self):
        m = coin_box()
        m["edges"][0]["pattern"]["name"], m["edges"][1]["pattern"]["name"] = "\U0001F600", "｡"
        self.assertEqual(events([m]), ["｡", "\U0001F600"])

    def test_counterexample_the_order_of_utf16_code_units_puts_them_the_other_way(self):
        self.assertEqual(sorted(["\U0001F600", "｡"], key=utf16), ["\U0001F600", "｡"])


def with_unreachable(m):
    """m with a declared state lost that no edge enters, left by an edge under a guard no state satisfies."""
    m = copy.deepcopy(m)
    m["states"]["lost"] = {"name": "Lost", "parent": None, "vars": []}
    e = copy.deepcopy(m["edges"][0])
    e.update({"id": "e_lost", "src": "lost", "dst": "idle", "guard": ["False"]})
    e["name"] = dict(e["name"], src="lost")
    m["edges"].append(e)
    return m


class TranstableTest(unittest.TestCase):
    def test_a_row_per_declared_state_and_a_column_per_event_pattern(self):
        rows = transtable(coin_box())
        self.assertEqual([r[0] for r in rows[1:]], list(coin_box()["states"]))
        self.assertEqual(rows[0][:2], ["state", "name"])
        self.assertIn("coin?x", rows[0])

    def test_a_cell_lists_the_guard_and_the_destination_of_each_edge_unevaluated(self):
        rows = transtable(with_unreachable(coin_box()))
        lost = next(r for r in rows if r[0] == "lost")
        self.assertEqual(lost[rows[0].index("coin?x")], "[False] → idle")

    def test_an_empty_cell_is_an_event_pattern_the_state_has_no_edge_of(self):
        rows = transtable(coin_box())
        done = next(r for r in rows if r[0] == "done")
        self.assertEqual(done[rows[0].index("coin?x")], "")

    def test_the_chosen_representation_writes_the_cells(self):
        m = coin_box()
        m["langs"] = m["langs"] * 2
        for e in m["edges"]:
            e["guard"] = [e["guard"][0], "g"]
            for f in ("free_ident", "literal", "expr"):
                if f in e["pattern"]:
                    e["pattern"][f] = e["pattern"][f] * 2
        self.assertTrue(all(c == "" or c.startswith("[g] ") for r in transtable(m, 1)[1:] for c in r[2:-1]))

    def test_a_promoted_ir_is_an_error(self):
        with self.assertRaises(ValueError):
            transtable(example("promotion-single", "input")["operand"])

    def test_counterexample_a_table_of_the_reachable_states_drops_a_declared_state(self):
        m = with_unreachable(coin_box())
        reachable = {m["start_edge"]["dst"]} | {e["dst"] for e in m["edges"] if e["src"] != "lost"}
        self.assertNotIn("lost", reachable)
        self.assertIn("lost", [r[0] for r in transtable(m)])


def edge_line(text, head):
    """The line of the diagram text that starts with head."""
    return next(x for x in text.splitlines() if x.startswith(head))


ISABELLE = {"parse": glue.parse, "render": glue.render_isabelle}


class DecorateTest(unittest.TestCase):
    def test_a_label_is_the_event_then_a_line_per_conjunct_of_the_guard_and_of_the_post(self):
        out = decorate(coin_box(), **ISABELLE)
        self.assertEqual(edge_line(out, "idle --> idle : event: coin"),
                         r"idle --> idle : event: coin?x\nif: 0 < x\nif: n + x <= 3\nthen: n' = n + x")
        self.assertEqual(edge_line(out, "[*] --> idle"), r"[*] --> idle : then: n' = 0")

    def test_the_rest_of_the_diagram_is_as_csdfir_writes_it(self):
        m = coin_box()
        written, out = write(m).splitlines(), decorate(m, **ISABELLE).splitlines()
        self.assertEqual([x for x in written if " : isabelle: " not in x or " --> " not in x],
                         [x for x in out if " --> " not in x or " : " not in x])

    def test_an_empty_post_keeps_the_variables_of_both_states(self):
        m = coin_box()
        m["edges"][0]["post"] = [""]
        self.assertEqual(edge_line(decorate(m, **ISABELLE), "idle --> idle : event: coin"),
                         r"idle --> idle : event: coin?x\nif: 0 < x\nif: n + x <= 3\nkeeps: n")

    def test_a_clause_a_composing_command_generated_is_a_line_as_render_wrote_it(self):
        out = decorate(example("parallel", "output"), **ISABELLE)
        self.assertIn(r"\nthen: (n_1' = n_1 + (3 :: nat))\nthen: True", out)

    def test_the_title_is_kept(self):
        self.assertTrue(decorate({**coin_box(), "name": "BOX"}, **ISABELLE)
                        .startswith("@startuml BOX\n"))

    def test_the_headings_are_in_the_language_lang_names(self):
        out = decorate(coin_box(), lang="ja", **ISABELLE)
        self.assertEqual(edge_line(out, "idle --> done"), r"idle --> done : イベント：vend\n条件：2 <= n\n変化：n' = n - 2")

    def test_the_glue_of_the_chosen_representation_splits_the_lines(self):
        m = coin_box()
        m["langs"] = ["ja"]
        m["edges"][1]["guard"] = ["[|$n は 2 以上|] かつ [|$n は 9 以下|]"]
        out = decorate(m, parse=nl_glue.parse, render=nl_glue.render)
        self.assertIn(r"if: $n は 2 以上\nif: $n は 9 以下", edge_line(out, "idle --> done"))

    def test_a_promoted_ir_an_unknown_lang_and_an_index_out_of_the_representations_are_errors(self):
        for m, kw in ((example("promotion-single", "input")["operand"], {}), (coin_box(), {"lang": "fr"}),
                      (coin_box(), {"k": 1})):
            with self.subTest(kw=kw), self.assertRaises(ValueError):
                decorate(m, **kw, **ISABELLE)

    def test_counterexample_splitting_the_text_at_every_conjunction_word_cuts_a_disjunct(self):
        m = coin_box()
        m["edges"][1]["guard"] = [r"(2 <= n \<and> n < 9) \<or> n = 0"]
        line = edge_line(decorate(m, **ISABELLE), "idle --> done")
        self.assertEqual(line.count(r"\nif: "), 1)
        self.assertEqual(len(m["edges"][1]["guard"][0].split(r" \<and> ")), 2)


if __name__ == "__main__":
    unittest.main()
