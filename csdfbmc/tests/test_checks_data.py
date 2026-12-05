import json
import os
import tempfile
import unittest

from csdfbmc import checks_data
from csdfbmc.values import FrozenMap, OnDemandRecord, Sample, beyond_samples


def data(**rest):
    return {"csdf-checks": 1, "types": {}, **rest}


class VersionTest(unittest.TestCase):
    def test_another_version_is_refused(self):
        # Setup
        given = {"csdf-checks": 2, "types": {}}

        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "csdf-checks 2.*reads 1"):
            checks_data.checks_of(given)

    def test_data_without_types_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "'types'"):
            checks_data.checks_of({"csdf-checks": 1})

    def test_an_unknown_key_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "'TYPES'"):
            checks_data.checks_of(data(TYPES={}))


class TypesTest(unittest.TestCase):
    def test_a_type_of_values_ranges_over_them_as_the_protocol_writes_them(self):
        # Setup
        given = data(types={"N": {"values": [0, 1]}, "P": {"values": [{"tuple": [1, "a"]}]}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertEqual(([0, 1], [(1, "a")]), (checks.carrier("N"), checks.carrier("P")))

    def test_a_sample_keeps_the_values_beyond_it(self):
        # Setup
        given = data(types={"ID": {"sample": {"values": ["a1", "a2"], "beyond": {"values": ["a3"]}}}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertIsInstance(checks.types["ID"], Sample)
        self.assertEqual(["a1", "a2", "a3"], list(beyond_samples(checks.types)["ID"]))

    def test_a_record_ranges_over_its_fields_in_order(self):
        # Setup
        given = data(types={"R": {"record": [{"name": "y", "domain": {"values": [1]}},
                                              {"name": "x", "domain": {"values": ["a", "b"]}}]}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        values = checks.carrier("R")
        self.assertEqual([FrozenMap(y=1, x="a"), FrozenMap(y=1, x="b")], values)
        self.assertEqual(["y", "x"], list(values[0]))

    def test_an_on_demand_record_lists_none(self):
        # Setup
        given = data(types={"R": {"on_demand_record": [{"name": "x", "domain": {"values": [1, 2]}}]}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertIsInstance(checks.types["R"], OnDemandRecord)

    def test_a_partial_map_of_no_size_takes_every_size(self):
        # Setup
        given = data(types={"M": {"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1, 2]}, "size": None}}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertEqual([FrozenMap(), FrozenMap(k=1), FrozenMap(k=2)], checks.carrier("M"))

    def test_a_partial_map_of_a_size_takes_at_most_that_many_entries(self):
        # Setup
        given = data(types={"M": {"partial_map": {"keys": {"values": ["k", "l"]}, "values": {"values": [1]}, "size": 1}}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertEqual([FrozenMap(), FrozenMap(k=1), FrozenMap(l=1)], checks.carrier("M"))

    def test_a_domain_of_another_shape_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "the type 'N'.*DOMAIN"):
            checks_data.checks_of(data(types={"N": [0, 1]}))

    def test_the_type_any_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "'any'"):
            checks_data.checks_of(data(types={"any": {"values": [1]}}))


class TypeReferenceTest(unittest.TestCase):
    def test_a_reference_to_a_type_is_the_same_domain(self):
        # Setup
        given = data(types={"R": {"record": [{"name": "id", "domain": {"type": "ID"}}]},
                            "ID": {"sample": {"values": ["a"], "beyond": {"values": ["b"]}}}})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertIs(checks.types["ID"], checks.types["R"].parts["id"])

    def test_a_reference_to_no_type_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "'ID'.*no type"):
            checks_data.checks_of(data(types={"R": {"type": "ID"}}))

    def test_a_cycle_of_references_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "cycle.*'A' -> 'B' -> 'A'"):
            checks_data.checks_of(data(types={"A": {"type": "B"}, "B": {"record": [{"name": "a", "domain": {"type": "A"}}]}}))


class SymmetricTest(unittest.TestCase):
    def test_the_symmetric_types_are_read(self):
        # Setup
        given = data(types={"ID": {"values": ["a"]}}, symmetric=["ID"])

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertEqual(("ID",), checks.symmetric)

    def test_symmetric_names_types_by_strings(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "symmetric"):
            checks_data.checks_of(data(symmetric=[1]))


class EnvironmentTest(unittest.TestCase):
    def test_a_truth_value_and_null_are_read_as_given(self):
        # Setup
        given = data(environment={"$_0 is open": True, "$_0 is shut": False, "$_0 is fine": None})

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertEqual({"$_0 is open": True, "$_0 is shut": False, "$_0 is fine": None}, checks.environment)

    def test_another_value_is_refused(self):
        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "'\\$_0 is open'"):
            checks_data.checks_of(data(environment={"$_0 is open": 1}))


class GhostsTest(unittest.TestCase):
    def test_a_ghost_without_updates_keeps_its_initial_value(self):
        # Setup
        given = data(ghosts=[{"name": "total", "initial": {"tuple": [0]}}])

        # Execute
        checks = checks_data.checks_of(given)

        # Assert
        self.assertEqual({"total": ((0,), {})}, checks.ghosts)


class CodeTest(unittest.TestCase):
    def test_data_naming_no_function_has_no_code(self):
        # Setup
        given = data(ghosts=[{"name": "g", "initial": 0}], environment={"f": True})

        # Execute, Assert
        self.assertEqual([], checks_data.functions(given))

    def test_the_functions_data_names_are_listed_in_order(self):
        # Setup
        given = data(ghosts=[{"name": "g", "initial": 0, "updates": {"e": "step"}}],
                     invariants=[{"name": "i", "holds": "small"}],
                     environment={"f": {"decide": "fine"}, "h": {"apply": "half"}})

        # Execute, Assert
        self.assertEqual(["step", "small", "fine", "half"], checks_data.functions(given))


class LooksLikeJSONTest(unittest.TestCase):
    def test_text_is_json_when_it_begins_with_an_object_as_coreio_looks_like_json_says(self):
        tests = {
            "an object": (b'{"csdf-checks": 1}', True),
            "an object after blanks": (b' \n\t{}', True),
            "an object after a byte order mark": (b'\xef\xbb\xbf{}', True),
            "a python module": (b'TYPES = {}', False),
            "an array": (b'[1]', False),
            "nothing": (b'', False),
        }
        for name, (raw, want) in tests.items():
            with self.subTest(name):
                # Execute, Assert
                self.assertEqual(want, checks_data.looks_like_json(raw))


class LoadTest(unittest.TestCase):
    def test_a_file_after_a_byte_order_mark_is_read_as_json(self):
        # Setup
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, "checks")
            with open(path, "wb") as f:
                f.write(b"\xef\xbb\xbf" + json.dumps(data()).encode())

            # Execute
            loaded = checks_data.load(path)

        # Assert
        self.assertEqual(data(), loaded)

    def test_a_file_is_read_as_json(self):
        # Setup
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, "checks.json")
            with open(path, "w", encoding="utf-8") as f:
                json.dump(data(types={"N": {"values": [1]}}), f)

            # Execute
            loaded = checks_data.load(path)

        # Assert
        self.assertEqual(data(types={"N": {"values": [1]}}), loaded)

    def test_a_file_that_is_not_json_is_refused(self):
        # Setup
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, "checks.json")
            with open(path, "w", encoding="utf-8") as f:
                f.write("TYPES = {}")

            # Execute, Assert
            with self.assertRaisesRegex(ValueError, "checks.json"):
                checks_data.load(path)


if __name__ == "__main__":
    unittest.main()


class ThroughTest(unittest.TestCase):
    """The code of the checks data asked of a glue: many bindings in one
    request."""

    def setUp(self):
        from csdfbmc.protocol import NO_CLOSE, Client
        from csdfbmc.python_glue import evaluator
        from csdfbmc.values import give_types
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.addCleanup(give_types, None)
        path = os.path.join(tmp.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("def step(total, n):\n    return total + n\n\ndef small(total):\n    return total < 3\n")
        handle = evaluator([path])
        self.ops = []

        def counting(request):
            self.ops.append(request.get("op"))
            return handle(request)
        self.client = Client(counting, NO_CLOSE)
        self.checks = checks_data.checks_through(data(ghosts=[{"name": "total", "initial": 0, "updates": {"e": "step"}}],
                                                      invariants=[{"name": "small", "holds": "small"}]), self.client)

    def test_the_ghosts_after_many_steps_are_asked_in_one_request(self):
        # Setup
        from csdfbmc.checks import ghosts_after_each

        # Execute
        got = ghosts_after_each(self.checks, "e", [{"total": 1, "n": 1}, {"total": 1, "n": 5}])

        # Assert
        self.assertEqual(([(2,), (6,)], 1), (got, self.ops.count("ghosts")))

    def test_the_invariants_of_many_states_are_asked_in_one_request(self):
        # Setup
        from csdfbmc.checks import broken_invariants_each

        # Execute
        got = broken_invariants_each(self.checks, [{"total": 1}, {"total": 4}])

        # Assert
        self.assertEqual(([[], ["small"]], 1), (got, self.ops.count("invariants")))
