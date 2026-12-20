"""The tables and the lists of names the commands take (COMMAND_LINE_ja.md), and the exit status that tells an answer
of no from a failure."""
import unittest

from command_line import ArgumentError, InputError, names, table


class TableTest(unittest.TestCase):
    def test_a_table_is_read_by_the_names_of_its_header(self):
        self.assertEqual(table("to\tnote\tfrom\na\t\tb\n", ["from", "to"]), [["b", "a"]])

    def test_a_comma_and_a_space_need_no_escape(self):
        self.assertEqual(table("path\nmy defs,v1.py\n", ["path"]), [["my defs,v1.py"]])

    def test_the_output_of_qhs_is_read_as_the_value_it_wrote(self):
        self.assertEqual(table('lang\tcommand\npython\t"csdfglue-python ""my defs.py"""\n', ["lang", "command"]),
                         [["python", 'csdfglue-python "my defs.py"']])

    def test_a_quoted_field_holds_a_tab_and_a_newline(self):
        self.assertEqual(table('a\tb\r\n"x\ty\nz"\tw\r\n', ["a", "b"]), [["x\ty\nz", "w"]])

    def test_a_table_of_no_row_is_the_empty_list(self):
        self.assertEqual(table("event\n", ["event"]), [])

    def test_counterexamples_a_table_that_is_not_one_is_an_error(self):
        for text in ("", "name\ncoin\n", "from\tto\na\n", 'event\nx "y"\n', 'event\n"x" y\n', 'event\n"x\n',
                     "event\tevent\na\tb\n"):
            with self.subTest(text=text), self.assertRaises(InputError):
                table(text, ["from", "to"] if text.startswith("from") else ["event"])

    def test_counterexample_a_backslash_jq_doubles_stays_doubled(self):
        self.assertEqual(table("command\ncsdfglue-go a\\\\ b.go\n", ["command"]), [["csdfglue-go a\\\\ b.go"]])


class NamesTest(unittest.TestCase):
    def test_the_names_given_by_hand_come_before_those_of_the_table(self):
        self.assertEqual(names("coin,vend", "event\nreset\n"), ["coin", "vend", "reset"])

    def test_no_argument_and_an_empty_one_are_the_empty_list(self):
        self.assertEqual(names(None, None), [])
        self.assertEqual(names("", None), [])

    def test_a_list_by_hand_is_a_line_of_csv(self):
        self.assertEqual(names('"coin",vend', None), ["coin", "vend"])

    def test_counterexamples_a_list_by_hand_that_is_not_a_line_of_csv_is_an_error(self):
        for text in ('"coin', '"coin" ,vend', 'co"in', "coin\nvend"):
            with self.subTest(text=text), self.assertRaises(ArgumentError):
                names(text, None)

    def test_counterexamples_a_list_by_hand_holds_names_only(self):
        for text in ("coin,", "coin, vend", "coin;vend", "coin?x", '"coin,vend"'):
            with self.subTest(text=text), self.assertRaises(ArgumentError):
                names(text, None)

    def test_an_argument_is_wrong_with_2_and_an_input_with_1(self):
        self.assertEqual((ArgumentError.status, InputError.status), (2, 1))


if __name__ == "__main__":
    unittest.main()
