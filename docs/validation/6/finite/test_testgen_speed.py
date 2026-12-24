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
        self.assertEqual((list(bodies), syncs, constrains), (["receipts", "cycles"], [("LOG", ["receipts", "cycles"])],
                                                             [("receipts", "RECEIVE"), (None, "LOG")]))
        system, edges, unread = s.system_of(bodies, syncs, constrains, 2)
        self.assertEqual((edges, unread, [len(g) for g in system.locals]), (7, 0, [3, 3]))
        # LOG is taken together from one state of a receipt, and from the first two of a cycle.
        self.assertEqual((list(system.syncs.values()), len(system.constrains)), ([(0, 1)], 2))

    def test_a_promoted_diagram_is_planned_for_and_nothing_of_it_is_printed(self):
        for name in ("RECEIPTS", "MEMBERS", "ATTEMPTS", "OPENCLOSE"):
            with self.subTest(name):
                lines = []
                self.assertEqual(s.main([os.path.join(EXAMPLES, name + ".puml")], lines.append), 0)
                self.assertRegex(lines[0], r"^promoted diagram: \d+ local diagrams, \d+ local states, \d+ local edges, "
                                           r"\d+ syncs, \d+ constrains, 0 lines not read$")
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
