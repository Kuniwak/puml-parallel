import dataclasses
import textwrap
import unittest

from csdfbmc.checks import NO_CODE, Checks, load_checks, PurityError
from csdfbmc.tests import fixture
from csdfbmc.values import sample


class TypesTest(unittest.TestCase):
    def test_a_type_ranges_over_the_values_types_gives_it(self):
        # Setup
        checks = Checks(code=NO_CODE, types={"会員ID": ["a1", "a2"]})

        # Execute
        values = checks.carrier("会員ID")

        # Assert
        self.assertEqual(["a1", "a2"], values)

    def test_the_samples_follow_the_types_they_are_replaced_by(self):
        # Setup
        checks = Checks(code=NO_CODE, types={"ID": sample(["a1"], beyond=["a2"])})

        # Execute
        replaced = dataclasses.replace(checks, types={"ID": ["a1", "a2"]})

        # Assert
        self.assertEqual((frozenset({"ID"}), frozenset()), (checks.samples, replaced.samples))

    def test_any_has_no_values_to_enumerate(self):
        # Setup
        checks = Checks(code=NO_CODE, types={"額": [1, 2]})

        # Execute, Assert
        with self.assertRaisesRegex(KeyError, "the type any constrains nothing and has no values to range over"):
            checks.carrier("any")

    def test_a_type_types_does_not_give_is_refused(self):
        # Setup
        checks = Checks(code=NO_CODE, types={"額": [1, 2]})

        # Execute, Assert
        with self.assertRaisesRegex(KeyError, "no type '会員ID' in TYPES"):
            checks.carrier("会員ID")


class LoadChecksTest(unittest.TestCase):
    def write(self, source):
        return fixture.written(self, "checks.py", textwrap.dedent(source))

    def test_loads_the_types_ghosts_and_invariants_of_a_module(self):
        # Setup
        path = self.write('''
            UNIT = 2
            TYPES = {"n": range(0, 4), "額": [2, 4]}
            INVARIANTS = {"額 は最小単位の倍数": lambda 額: 額 % UNIT == 0}
        ''')

        # Execute
        checks = load_checks(path)

        # Assert
        self.assertIsInstance(checks, Checks)
        self.assertEqual([2, 4], list(checks.types["額"]))
        self.assertEqual({"額 は最小単位の倍数": frozenset({"額"})}, checks.invariants)
        self.assertEqual([[], ["額 は最小単位の倍数"]], checks.code.invariants([{"額": 4}, {"額": 3}]))

    def test_refuses_a_module_that_is_not_pure(self):
        for name, body in {
            "assignment inside a function": "def f(n):\n    m = n\n    return m\n",
            "a loop": "def f(n):\n    for i in range(n):\n        pass\n    return True\n",
            "a float": "X = 0.5\n",
            "input or output": "print(1)\n",
            "randomness": "import random\n",
        }.items():
            with self.subTest(name):
                with self.assertRaises(PurityError):
                    load_checks(self.write("TYPES = {}\n" + body))

    def test_a_type_given_as_a_sample_ranges_over_its_values_and_is_known_as_a_sample(self):
        tests = {
            "a sample": ('TYPES = {"ID": sample(["a1", "a2"], beyond=["a3"]), "額": [1]}\n', {"ID"}),
            "plain values only": ('TYPES = {"ID": ["a1", "a2"], "額": [1]}\n', set()),
            "a record over a sample": ('IDS = sample(["a1", "a2"], beyond=["a3"])\nTYPES = {"ID": IDS, "額": [r.id for r in record(id=IDS)]}\n', {"ID"}),
            "a record built of a sample": ('IDS = sample(["a1", "a2"], beyond=["a3"])\nTYPES = {"ID": IDS, "Job": record(id=IDS)}\n', {"ID", "Job"}),
        }
        for name, (body, want) in tests.items():
            with self.subTest(name):
                # Setup
                path = self.write("from csdfbmc.values import record, sample\n" + body)

                # Execute
                checks = load_checks(path)

                # Assert
                self.assertEqual(["a1", "a2"], checks.carrier("ID"))
                self.assertEqual(want, set(checks.samples))

    def test_a_sample_with_no_value_beyond_it_or_one_of_its_own_is_refused(self):
        tests = {
            "no value beyond": ('TYPES = {"ID": sample(["a1"], beyond=[])}\n', "at least one value beyond"),
            "a value of the sample beyond it": ('TYPES = {"ID": sample(["a1"], beyond=["a1"])}\n', "which is a value of it"),
        }
        for name, (body, said) in tests.items():
            with self.subTest(name):
                # Setup
                path = self.write("from csdfbmc.values import sample\n" + body)

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, said):
                    load_checks(path)

    def test_loads_the_environment_of_a_module(self):
        # Setup
        path = self.write('''
            TYPES = {}
            ENVIRONMENT = {"在庫 が 十分": lambda 在庫: 在庫 > 1, "$n が 正": True}
        ''')

        # Execute
        checks = load_checks(path)

        # Assert
        self.assertEqual({"在庫 が 十分", "$n が 正"}, set(checks.environment))
        self.assertTrue(checks.environment["$n が 正"])
        self.assertTrue(checks.environment["在庫 が 十分"](在庫=2))

    def test_loads_the_symmetric_types_of_a_module(self):
        # Setup
        path = self.write('TYPES = {"k": ["a", "b"]}\nSYMMETRIC = ["k"]\n')

        # Execute
        checks = load_checks(path)

        # Assert
        self.assertEqual(("k",), checks.symmetric)

    def test_refuses_a_module_that_would_otherwise_be_misread(self):
        # Setup
        cases = [
            ("an environment value neither a truth value nor a function", 'TYPES = {}\nENVIRONMENT = {"p": 1}\n', "'p'"),
            ("a function left to --env, which no longer exists", 'TYPES = {}\nENVIRONMENT = {"p": None}\n',
             "ENVIRONMENT gives 'p' None.*--env is removed.*DEFS"),
            ("an environment name that is not text", 'TYPES = {}\nENVIRONMENT = {1: True}\n', "names a function by 1"),
            ("a module without types", "INVARIANTS = {}\n", "TYPES"),
            ("the DOMAINS an earlier csdfirbmc read, which would be ignored", 'DOMAINS = {"額": [1]}\n', "TYPES"),
            ("the TYPEOF an earlier csdfirbmc read, which the diagram's declarations replace", 'TYPES = {}\nTYPEOF = {"相手ID": "会員ID"}\n',
             "TYPEOF is no longer read; declare the type of each variable on its state line"),
            ("a type named any, which constrains nothing", 'TYPES = {"any": [1]}\n', "TYPES declares 'any'"),
            ("the CLAUSES an earlier csdfirbmc read, which a glue reads now", "TYPES = {}\nCLAUSES = {}\n", "glue"),
            ("a SYMMETRIC that lists no names", 'TYPES = {}\nSYMMETRIC = "k"\n', "SYMMETRIC must list"),
        ]
        for name, source, message in cases:
            with self.subTest(name):
                path = self.write(source)

                # Execute, Assert
                with self.assertRaisesRegex(PurityError, message):
                    load_checks(path)

if __name__ == "__main__":
    unittest.main()
