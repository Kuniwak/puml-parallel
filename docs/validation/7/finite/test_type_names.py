"""The serialize and the deserialize of a value are those of the type declared for its state variable or field
(DEFS_ja.md): two state variables of two types hold the same language value and have two JSONs. A type with type
arguments, a builtin tuple or dict, has no name of its own: its serialize and deserialize are made of those of its type
arguments, which DEFS names by the name table (to_json_<T>, from_json_<T>), and give the JSON of BUILTIN_ja.md.

Counterexamples: a serialize chosen by the type of the value in the language, not by the declared one, gives the two
state variables one JSON; and a driver that asks DEFS for a name made from a type with type arguments (a mangled name)
finds no definition in a DEFS that names its type names alone."""
import unittest
from types import SimpleNamespace

import load  # noqa: F401  (the import path)
from typed import Defs, Missing, Typed, deserializer, serializer, state_json, state_of

# val is String string | Int int | ...: its Int values are the language's ints, and its JSON tags them.
DEFS = {"to_json_nat": lambda v: v, "from_json_nat": lambda j: j,
        "to_json_val": lambda v: {"Int": v}, "from_json_val": lambda j: j["Int"]}

PAIR = ("tuple", "nat", "val")
TYPED = Typed(model=SimpleNamespace(state_id=lambda s: s[0]), channel_types={},
              var_types={"state1": {"x": "nat"}, "state2": {"y": "val"}, "state3": {"z": PAIR}},
              vars_of=lambda s: {{"state1": "x", "state2": "y", "state3": "z"}[s[0]]: s[1]},
              make_state=lambda sid, vs: (sid, *vs.values()))


def by_language_type(t, defs, s):
    """The counterexample: each value serialized by the name of its type in the language."""
    return {"state_id": s[0], "vars": {v: defs("to_json_" + {int: "nat"}[type(x)])(x) for v, x in t.vars_of(s).items()}}


class DeclaredTypeTest(unittest.TestCase):
    def test_each_state_variable_takes_the_serialize_of_its_declared_type(self):
        self.assertEqual(state_json(TYPED, Defs(DEFS), ("state1", 3)), {"state_id": "state1", "vars": {"x": 3}})
        self.assertEqual(state_json(TYPED, Defs(DEFS), ("state2", 3)), {"state_id": "state2", "vars": {"y": {"Int": 3}}})

    def test_each_state_variable_takes_the_deserialize_of_its_declared_type(self):
        for s in [("state1", 3), ("state2", 3)]:
            with self.subTest(state=s):
                self.assertEqual(state_of(TYPED, Defs(DEFS), state_json(TYPED, Defs(DEFS), s)), s)

    def test_counterexample_a_serialize_chosen_by_the_type_in_the_language_gives_one_json_to_both(self):
        self.assertEqual(by_language_type(TYPED, Defs(DEFS), ("state2", 3))["vars"]["y"], 3)


class TypeArgumentsTest(unittest.TestCase):
    def test_a_tuple_is_serialized_by_the_serializes_of_its_type_arguments(self):
        defs = Defs(DEFS)
        self.assertEqual(state_json(TYPED, defs, ("state3", (3, 3))), {"state_id": "state3", "vars": {"z": [3, {"Int": 3}]}})
        self.assertEqual(defs.used, {"to_json_nat", "to_json_val"})

    def test_a_dict_is_serialized_and_deserialized_by_those_of_its_type_arguments(self):
        t = ("dict", "val", PAIR)
        v = {2: (1, 1), 10: (0, 5)}
        j = serializer(Defs(DEFS), t)(v)
        self.assertEqual(j, [[{"Int": 10}, [0, {"Int": 5}]], [{"Int": 2}, [1, {"Int": 1}]]])
        self.assertEqual(deserializer(Defs(DEFS), t)(j), v)

    def test_counterexample_a_driver_that_asks_for_a_mangled_name_finds_none(self):
        with self.assertRaises(Missing):
            Defs(DEFS)("to_json_tuple_nat_val")


if __name__ == "__main__":
    unittest.main()
