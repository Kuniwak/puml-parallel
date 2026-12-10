import json
import os
import tempfile
import unittest

from csdfbmc import checks_data
from csdfbmc.tests import fixture
from csdfbmc.values import FrozenMap, OnDemandRecord, Sample, beyond_samples


def data(**rest):
    return {"csdf-checks": 1, "types": {}, **rest}


def record_of(**fields):
    return {"record": [{"name": n, "domain": d} for n, d in fields.items()]}


def checks_of(given: dict):
    """The checks of the checks data given, naming no function."""
    return checks_data.checks_of(checks_data.read(given), checks_data.NO_FUNCTIONS, [])


def counted_checks(test, given: dict, defs: str):
    """The checks of the checks data given, their code asked of the Python
    glue given defs, and the ops of the requests it was asked, in order."""
    from csdfbmc.protocol import NO_CLOSE, Client
    from csdfbmc.python_glue import evaluator
    handle = evaluator([fixture.written(test, "defs.py", defs)])
    ops = []

    def counting(request):
        ops.append(request.get("op"))
        return handle(request)
    return checks_data.checks_through(checks_data.read(given), Client(counting, NO_CLOSE)), ops


class RefusalTest(unittest.TestCase):
    """The checks data the reader refuses, each with what its message names."""

    CASES = {
        "another version": ({"csdf-checks": 2, "types": {}}, "csdf-checks 2.*reads 1"),
        "a version true": ({"csdf-checks": True, "types": {}}, "csdf-checks True.*reads 1"),
        "a version 1.0": ({"csdf-checks": 1.0, "types": {}}, "csdf-checks 1.0.*reads 1"),
        "a size true": (data(types={"M": {"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1]}, "size": True}}}),
                        "size is a natural number"),
        "a ghost without updates": (data(ghosts=[{"name": "g", "initial": 0}]), "a ghost is"),
        "no types": ({"csdf-checks": 1}, "'types'"),
        "an unknown key": (data(TYPES={}), "'TYPES'"),
        "a domain of another shape": (data(types={"N": [0, 1]}), "the type 'N'.*DOMAIN"),
        "the type any": (data(types={"any": {"values": [1]}}), "'any'"),
        "a reference to no type": (data(types={"R": {"type": "ID"}}), "'ID'.*no type"),
        "a cycle of references": (data(types={"A": {"type": "B"}, "B": record_of(a={"type": "A"})}), "cycle.*'A' -> 'B' -> 'A'"),
        "symmetric naming a type by other than a string": (data(symmetric=[1]), "symmetric"),
        "an environment of another value": (data(environment={"$_0 is open": 1}), "'\\$_0 is open'"),
        "a function left to --env, which no longer exists": (data(environment={"$_0 is fine": None}),
                                                             "'\\$_0 is fine' null.*--env is removed.*DEFS"),
    }

    def test_malformed_data_is_refused(self):
        for name, (given, message) in self.CASES.items():
            with self.subTest(name):
                # Setup
                read = lambda: checks_of(given)

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, message):
                    read()


class DomainTest(unittest.TestCase):
    """The values each DOMAIN gives."""

    CASES = {
        "values as the protocol writes them": ({"values": [0, {"tuple": [1, "a"]}]}, [0, (1, "a")]),
        "a record, its fields in order": (record_of(y={"values": [1]}, x={"values": ["a", "b"]}),
                                          [FrozenMap(y=1, x="a"), FrozenMap(y=1, x="b")]),
        "a partial_map of every size": ({"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1, 2]}, "size": None}},
                                        [FrozenMap(), FrozenMap(k=1), FrozenMap(k=2)]),
        "a partial_map of at most a size": ({"partial_map": {"keys": {"values": ["k", "l"]}, "values": {"values": [1]}, "size": 1}},
                                            [FrozenMap(), FrozenMap(k=1), FrozenMap(l=1)]),
    }

    def test_a_domain_gives_its_values(self):
        for name, (domain, want) in self.CASES.items():
            with self.subTest(name):
                # Setup
                given = data(types={"T": domain})

                # Execute
                checks = checks_of(given)

                # Assert
                values = checks.carrier("T")
                self.assertEqual(want, values)
                self.assertEqual([list(v) for v in want if isinstance(v, FrozenMap)], [list(v) for v in values if isinstance(v, FrozenMap)])

    def test_a_sample_keeps_the_values_beyond_it(self):
        # Setup
        given = data(types={"ID": {"sample": {"values": ["a1", "a2"], "beyond": {"values": ["a3"]}}}})

        # Execute
        checks = checks_of(given)

        # Assert
        self.assertIsInstance(checks.types["ID"], Sample)
        self.assertEqual(["a1", "a2", "a3"], list(beyond_samples(checks.types)["ID"]))

    def test_an_on_demand_record_lists_none(self):
        # Setup
        given = data(types={"R": {"on_demand_record": [{"name": "x", "domain": {"values": [1, 2]}}]}})

        # Execute
        checks = checks_of(given)

        # Assert
        self.assertIsInstance(checks.types["R"], OnDemandRecord)

    def test_a_reference_to_a_type_is_the_same_domain(self):
        # Setup
        given = data(types={"R": record_of(id={"type": "ID"}), "ID": {"sample": {"values": ["a"], "beyond": {"values": ["b"]}}}})

        # Execute
        checks = checks_of(given)

        # Assert
        self.assertIs(checks.types["ID"], checks.types["R"].parts["id"])


class TablesTest(unittest.TestCase):
    def test_the_symmetric_types_are_read(self):
        # Setup
        given = data(types={"ID": {"values": ["a"]}}, symmetric=["ID"])

        # Execute
        checks = checks_of(given)

        # Assert
        self.assertEqual(("ID",), checks.symmetric)

    def test_a_truth_value_is_read_as_given(self):
        # Setup
        given = data(environment={"$_0 is open": True, "$_0 is shut": False})

        # Execute
        checks = checks_of(given)

        # Assert
        self.assertEqual({"$_0 is open": True, "$_0 is shut": False}, checks.environment)

    def test_a_ghost_of_no_updates_keeps_its_initial_value(self):
        # Setup
        given = data(ghosts=[{"name": "total", "initial": {"tuple": [0]}, "updates": {}}])

        # Execute
        checks = checks_of(given)

        # Assert
        self.assertEqual({"total": ((0,), {})}, checks.ghosts)


class CodeTest(unittest.TestCase):
    def test_the_functions_data_names_are_listed_in_order(self):
        tests = {
            "none": (data(ghosts=[{"name": "g", "initial": 0, "updates": {}}], environment={"f": True}), []),
            "each kind": (data(ghosts=[{"name": "g", "initial": 0, "updates": {"e": "step"}}], invariants=[{"name": "i", "holds": "small"}],
                               environment={"f": {"decide": "fine"}, "h": {"apply": "half"}}), ["step", "small", "fine", "half"]),
        }
        for name, (given, want) in tests.items():
            with self.subTest(name):
                # Execute
                got = list(checks_data.read(given).functions)

                # Assert
                self.assertEqual(want, got)


class LooksLikeJSONTest(unittest.TestCase):
    def test_text_is_json_when_it_begins_with_an_object_as_coreio_looks_like_json_says(self):
        tests = {
            "an object": (b'{"csdf-checks": 1}', True),
            "an object after blanks": (b' \n\t{}', True),
            "an object after a byte order mark": (b'\xef\xbb\xbf{}', True),
            "a python module": (b'TYPES = {}', False),
            "an array": (b'[1]', False),
            "nothing": (b'', False),
            "an object after unicode blanks": ('\u3000\u00a0{}'.encode(), True),
            "text that is not utf-8": (b'\xff{', False),
        }
        for name, (raw, want) in tests.items():
            with self.subTest(name):
                # Execute
                got = checks_data.looks_like_json(raw)

                # Assert
                self.assertEqual(want, got)


class LoadTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path = os.path.join(tmp.name, "checks.json")

    def write(self, raw: bytes) -> None:
        with open(self.path, "wb") as f:
            f.write(raw)

    def test_a_file_is_read_as_json(self):
        tests = {
            "plain": json.dumps(data(types={"N": {"values": [1]}})).encode(),
            "after a byte order mark": b"\xef\xbb\xbf" + json.dumps(data(types={"N": {"values": [1]}})).encode(),
        }
        for name, raw in tests.items():
            with self.subTest(name):
                # Setup
                self.write(raw)

                # Execute
                loaded = checks_data.load(self.path)

                # Assert
                self.assertEqual(data(types={"N": {"values": [1]}}), loaded.doc)

    def test_a_file_that_is_not_json_as_go_reads_it_is_refused(self):
        tests = {
            "a python module": (b"TYPES = {}", "checks.json"),
            "NaN": (b'{"csdf-checks": 1, "types": {"N": {"values": [NaN]}}}', "NaN"),
            "Infinity": (b'{"csdf-checks": 1, "types": {"N": {"values": [-Infinity]}}}', "Infinity"),
            "a key twice": (b'{"csdf-checks": 1, "types": {}, "types": {}}', "'types' twice"),
        }
        for name, (raw, message) in tests.items():
            with self.subTest(name):
                # Setup
                self.write(raw)

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, message):
                    checks_data.load(self.path)


class ThroughTest(unittest.TestCase):
    """The code of the checks data asked of a glue: many bindings in one
    request."""

    def setUp(self):
        given = data(ghosts=[{"name": "total", "initial": 0, "updates": {"e": "step"}}], invariants=[{"name": "small", "holds": "small"}])
        self.checks, self.ops = counted_checks(self, given, "def step(total, n):\n    return total + n\n\ndef small(total):\n    return total < 3\n")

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


class BatchedWalkTest(unittest.TestCase):
    """A walk asks a glue giving the checks code once per edge it takes
    steps of from a state, and once per expansion that visits new states."""

    def setUp(self):
        given = data(types={"量": {"values": [1, 2, 3]}}, ghosts=[{"name": "total", "initial": 0, "updates": {"搬入": "add"}}],
                     invariants=[{"name": "low", "holds": "low"}])
        self.checks, self.ops = counted_checks(self, given, "def add(total, 量):\n    return total + 量\n\ndef low(在庫):\n    return 在庫 < 100\n")

    def test_the_ghosts_of_the_steps_of_an_edge_are_asked_in_one_request(self):
        # Setup
        from csdfbmc.tests.test_explore import TALLY
        x = fixture.explorer(TALLY, self.checks)
        initial, = x.initial()
        self.ops.clear()

        # Execute
        taken = [t for t in x.transitions(initial) if t[0] == "搬入"]

        # Assert
        self.assertEqual((3, 1), (len(taken), self.ops.count("ghosts")))

    def test_the_invariants_of_the_states_an_expansion_visits_are_asked_in_one_request(self):
        # Setup
        from csdfbmc.tests.test_explore import TALLY
        x = fixture.explorer(TALLY, self.checks, max_states=4)

        # Execute
        result = x.run()

        # Assert: the initial state alone, then the three its expansion visits.
        self.assertEqual((4, 2), (len(result.states), self.ops.count("invariants")))


if __name__ == "__main__":
    unittest.main()


class TypesGivenTest(unittest.TestCase):
    """The checks data of a checks module's types alone, by which the
    checker gives a glue the types its type_values reads."""

    def test_the_types_given_are_listed_as_type_values_lists_them(self):
        # Setup
        from csdfbmc.values import on_demand_record, sample, type_values_of
        types = {"Prio": sample([0, 1], [2]), "Lane": ["a"], "Job": on_demand_record(n=[0])}

        # Execute
        data = checks_data.types_given(types)
        read = checks_data.checks_of(checks_data.read(data), checks_data.NO_FUNCTIONS, []).types

        # Assert
        self.assertEqual((0, 1), type_values_of(read, "Prio"))
        self.assertEqual(("a",), type_values_of(read, "Lane"))
        with self.assertRaises(TypeError):
            type_values_of(read, "Job")
