"""The tables and the lists of names the commands take (COMMAND_LINE_ja.md), and the exit status that tells an answer
of no from a failure."""
import json
import os
import shlex
import subprocess
import unittest

from command_line import ArgumentError, InputError, names, pairs, table, words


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

    JQ = r'''def quoted: "\"" + gsub("\""; "\"\"") + "\""; ["event"], .[] | map(quoted) | join("\t")'''
    VALUES = ["coin", "a\tb", 'q"r', '"all"', "c\\d", "x\ny", ""]

    def jq(self, program):
        """The table jq -r writes by the program for a row of each value."""
        return subprocess.run(["jq", "-r", program], input=json.dumps([[v] for v in self.VALUES]), capture_output=True,
                              text=True, check=True).stdout

    def test_jq_writes_every_value_by_the_filter_of_the_document(self):
        self.assertEqual(table(self.jq(self.JQ), ["event"]), [[v] for v in self.VALUES])

    def test_the_document_shows_the_filter(self):
        with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "COMMAND_LINE_ja.md"), encoding="utf-8") as f:
            self.assertIn(self.JQ.split(";")[0], f.read())

    def test_counterexamples_tsv_and_join_of_jq_do_not_write_every_value(self):
        for last in ("@tsv", 'join("\t")'):
            with self.subTest(last):
                try:
                    self.assertNotEqual(table(self.jq('["event"], .[] | ' + last), ["event"]), [[v] for v in self.VALUES])
                except InputError:
                    pass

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

    def test_the_statuses_of_the_errors_are_none_a_language_ends_a_crash_with(self):
        self.assertEqual((ArgumentError.status, InputError.status), (3, 4))


class PairsTest(unittest.TestCase):
    def test_a_pair_by_hand_is_a_line_and_the_pairs_of_the_table_follow(self):
        self.assertEqual(pairs("coin,coin_a\nvend,vend_a", None, ["from", "to"]), [["coin", "coin_a"], ["vend", "vend_a"]])
        self.assertEqual(pairs("a,b", "to\tfrom\nd\tc\n", ["from", "to"]), [["a", "b"], ["c", "d"]])
        self.assertEqual(pairs(None, None, ["from", "to"]), [])

    def test_a_command_is_a_value_of_a_pair(self):
        [[lang, command]] = pairs("lean,csdfglue-lean -defs 'My Defs.lean'", None, ["lang", "command"])
        self.assertEqual((lang, words(command)), ("lean", ["csdfglue-lean", "-defs", "My Defs.lean"]))

    def test_a_backslash_is_read_as_it_is(self):
        self.assertEqual(pairs(r"lean,a\nb", None, ["lang", "command"]), [["lean", r"a\nb"]])

    def test_counterexamples_a_line_of_another_number_of_values_is_an_error(self):
        for text in ("coin", "coin,coin_a,vend,vend_a", "coin=coin_a", "a,b\nc"):
            with self.subTest(text), self.assertRaises(ArgumentError):
                pairs(text, None, ["from", "to"])


class WordsTest(unittest.TestCase):
    GOOD = ["csdfglue-go", "  a   b ", "glue -defs 'My Defs.lean'", 'glue "it\'s"', "a'b c'\"d e\"f", "a '' \"\"", "--x=y {z} 50% a]b",
            "ssh host './driver -listen /tmp/a.sock | cat'", "グルー '定 義'",
            'glue -defs "$V/My Defs.lean"', 'a "${V}b" "$V" x"$V"y', "a '$V' '\\'", 'a "$V}" "$V-b" "| *"', '"glue$EMPTY" "$EMPTY" b']
    ENVIRONMENT = {"V": "/a  b/*", "EMPTY": "", "PATH": os.environ["PATH"]}

    def test_a_command_is_split_as_a_posix_shell_splits_it(self):
        for text in self.GOOD:
            with self.subTest(text):
                sh = subprocess.run(["sh", "-c", "for x in " + text + "; do printf '%s\\0' \"$x\"; done"], capture_output=True, text=True,
                                    env=self.ENVIRONMENT)
                self.assertEqual(words(text, self.ENVIRONMENT), sh.stdout.split("\0")[:-1])
                if "$" not in text:
                    self.assertEqual(words(text), shlex.split(text))

    def test_counterexamples_what_a_shell_would_act_on_is_an_error(self):
        for text in ("", "  ", "a | b", "$HOME/glue", "~/glue", "a `b`", "$V", '"$5"', '"$"', '"${V"', '"${V:-a}"', '"$(b)"', '"$UNSET"', "a\x01", "a\x7f", "a\\ b", '"a\\b"', "a *.lean", "a # b", "a; b",
                     "a 'b", 'a "b', "a\nb", "a\tb", "a > b", "(a)", "a &", "a?", "[a]"):
            with self.subTest(text), self.assertRaises(ArgumentError):
                words(text, self.ENVIRONMENT)


if __name__ == "__main__":
    unittest.main()
