"""The speed of the test generation driver on a diagram: what is read of it, and that nothing of it is printed."""
import os
import re
import tempfile
import unittest

import testgen
import testgen_speed as s

EXAMPLES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "../../../../examples/csdfpromote")

DIAGRAM = r"""@startuml secretTitle
' CSDF-REPRESENTATIONS en go
' secretComment --> inAComment : e
state "secret --> Name" as secretIdle
secretIdle : secretVar ; SecretType
state "b" as secretBusy
' CSDF-IGNORE-BEGIN
secretIgnored --> secretIgnored : e
' CSDF-IGNORE-END
[*] --> secretIdle : secretVar' is 0 \n secretVar' == 0
secretIdle --> secretBusy : secretPut?x /' secret
 --> comment '/ ; x > 0 ; secretVar' = x \n ; secretGuard ; y
secretBusy --> secretIdle : tau
secretBusy --> [*]
note as n
  channel secretPut : SecretType
end note
@enduml
"""


class TestgenSpeedTest(unittest.TestCase):
    def run_on(self, text, *args):
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, "secretPath.puml")
            with open(path, "w", encoding="utf-8") as f:
                f.write(text)
            lines = []
            return s.main([*args, path], lines.append), lines

    def test_the_edges_are_read(self):
        self.assertEqual(s.read(DIAGRAM), (["secretIdle"], [("secretIdle", "secretBusy", "secretPut"),
                                                             ("secretBusy", "secretIdle", "tau"), ("secretBusy", None, "")], 0))

    def test_a_line_that_is_not_read_is_counted(self):
        self.assertEqual(s.read(DIAGRAM.replace("note as n", "what is this\nnote as n"))[2], 1)

    def test_the_driver_is_run_and_nothing_of_the_diagram_is_printed(self):
        status, lines = self.run_on(DIAGRAM)
        self.assertEqual(status, 0)
        self.assertEqual(lines[0], "diagram: 2 states, 3 edges, 1 start edges, 0 lines not read")
        self.assertTrue(any(line.startswith("plan at most 1000 events: ") and " 3 of 3 edges" in line for line in lines), lines)
        self.assertNotRegex("\n".join(lines), re.compile("secret", re.I))

    def test_an_error_tells_nothing_of_the_diagram(self):
        status, lines = self.run_on(DIAGRAM, "-max-events", "secretNumber")
        self.assertEqual((status, len(lines)), (1, 1))
        self.assertRegex(lines[0], r"^error: ValueError at lines [\d, ]+$")

    def test_the_values_make_more_places(self):
        # Five edges in a ring, of which the first and the last change the value.
        starts, edges = ["0"], [(str(i), str((i + 1) % 5), "e") for i in range(5)]
        self.assertEqual([len(testgen.explore(s.model_of(starts, edges, n), 1000).steps) for n in (1, 3)], [5, 15])

    def test_a_promoted_diagram_is_read_with_the_diagrams_it_includes(self):
        bodies, syncs, constrains = s.read_promoted(s.lines_of(os.path.join(EXAMPLES, "RECEIPTS.puml")))
        self.assertEqual((list(bodies), syncs, constrains), (["receipts", "cycles"], [("LOG", [("receipts", "入荷ID", "LOG"), ("cycles", "基準日", "LOG")], "")],
                                                             [("receipts", "RECEIVE", ["入荷ID", "数量"], "; $数量 は箱入数の倍数である"),
                                                              (None, "LOG", ["入荷ID", "基準日", "数量"], "; $基準日 は $入荷ID の入荷日である")]))
        system, edges, unread, tied = s.system_of(bodies, syncs, constrains, 2)
        self.assertEqual((edges, unread, tied, [len(g) for g in system.locals]), (7, 0, 0, [3, 3]))
        self.assertEqual(([ds for ds in system.events.values() if len(ds) > 1], len(system.constrains)),
                         ([((0, ("LOG", 0)), (1, ("LOG", 0)))], 2))

    def test_a_sync_is_read_with_the_event_of_each_side_and_its_guard(self):
        _, syncs, _ = s.read_promoted(["sync MOVE : ships(s).SHIP, places(from).DEPART, places(to) ; ${places[from].n} > 1"])
        self.assertEqual(syncs, [("MOVE", [("ships", "s", "SHIP"), ("places", "from", "DEPART"), ("places", "to", "MOVE")],
                                  "; ${places[from].n} > 1")])

    def test_the_sides_of_a_sync_happen_in_no_other_event(self):
        bodies = {"a": ["[*] --> a0", "a0 --> a1 : BEGIN"], "b": ["[*] --> b0", "b0 --> b1 : OPEN", "b0 --> b1 : ALONE"]}
        system, *_ = s.system_of(bodies, [("BEGIN", [("a", "x", "BEGIN"), ("b", "y", "OPEN")], "")], [], 2)
        self.assertEqual(sorted(system.events.values()), [((0, ("BEGIN", 0)), (1, ("OPEN", 0))), ((1, ("ALONE", 0)),)])

    def test_keys_said_to_be_equal_are_read(self):
        for guard in ("; $a = $b", "; $b == $a", "; ${a} = ${b} ∧ $v > 0", "; csdfbuiltin.eq($a, $b)", "; Eq($b, $a)", "; $a は $b に等しい",
                      "; $a と $b は等しい", "; $a は $b である", "; $a == $b and $v > 0"):
            with self.subTest(guard):
                self.assertNotEqual(s.ties(["a", "b"], guard), [])
        for guard in ("", "; $a = $v", "; $a != $b", "; $a = $b or $v > 0", "; $a = $b.x", "; x.a = $b", "; $a = $bc", "; $a = $b + 1",
                      "; $b は $a の入荷日である", "; $a は $b と異なる", "; $a == $b[0]"):
            with self.subTest(guard):
                self.assertEqual(s.ties(["a", "b"], guard), [])

    def test_a_sync_is_tied_by_its_guard_a_constrain_one_name_or_the_flag(self):
        bodies = {d: ["[*] --> %s0" % d, "%s0 --> %s1 : LOG" % (d, d)] for d in "abc"}
        targets = [("a", "x", "LOG"), ("b", "y", "LOG"), ("c", "z", "LOG")]
        both = [[0, 1], [2]]
        for name, syncs, constrains, tie_all, want in (
                ("free", [("LOG", targets, "")], [], False, []),
                ("guard", [("LOG", targets, "; $x = $y")], [], False, [both]),
                ("constrain", [("LOG", targets, "")], [(None, "LOG", ["p", "q", "r", "v"], "; $q = $p")], False, [both]),
                ("one name", [("LOG", [targets[0], ("b", "x", "LOG"), targets[2]], "")], [], False, [both]),
                ("flag", [("LOG", targets, "")], [], True, [[[0, 1, 2]]])):
            with self.subTest(name):
                system, _, _, tied = s.system_of(bodies, syncs, constrains, 2, tie_all)
                self.assertEqual([system.groups[c] for c in system.tied], want)
                self.assertEqual((tied, system.constrains), (len(want), {}))

    def test_two_instances_of_one_dictionary_are_never_tied(self):
        self.assertIsNone(s.groups_of([("a", "x", "E"), ("a", "y", "F")], [(0, 1)]))

    def test_a_promoted_diagram_is_planned_for_and_nothing_of_it_is_printed(self):
        for name in ("RECEIPTS", "MEMBERS", "ATTEMPTS", "OPENCLOSE"):
            with self.subTest(name):
                lines = []
                self.assertEqual(s.main([os.path.join(EXAMPLES, name + ".puml")], lines.append), 0)
                self.assertRegex(lines[0], r"^promoted diagram: \d+ local diagrams, \d+ local states, \d+ local edges, "
                                           r"\d+ syncs, 0 of them with keys that are equal, \d+ constrains, 0 lines not read$")
                self.assertRegex(lines[1], r"^plan to the end: \d+ events, \d+ sequences, \d+ of \d+ edges, \d+ of \d+ pairs, "
                                           r"\d+ of \d+ meetings, [\d.]+ s, cpu [\d.]+ s$")
                self.assertEqual(lines[2], "edges given up: 0 from a state its local diagram does not lead to, 0 of a sync, "
                                           "0 under a constrain, 0 others")

    def test_a_file_that_is_not_there_is_not_named(self):
        status, lines = self.run_on('@startuml g\nstate "secret : (k : K)" as p <<promote>> {\n!include secretFile.puml\n}\n@enduml\n')
        self.assertEqual(status, 1)
        self.assertRegex(lines[0], r"^error: FileNotFoundError at lines [\d, ]+$")


if __name__ == "__main__":
    unittest.main()
