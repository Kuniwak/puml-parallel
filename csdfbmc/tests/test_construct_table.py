import unittest

from csdfbmc import construct_table as table


class ArgumentsOfTest(unittest.TestCase):
    """The arguments a FORM object gives are its fields in order, an
    optional last field left out, as the Go table reads them
    (constructs.Row.Arguments)."""

    def test_arguments_of_a_form_object(self):
        promote = table.CONSTRUCTS["promote"]
        cases = {
            "every field": ({"map": 1, "key": 2, "source": "a", "target": "b", "body": 3}, [1, 2, "a", "b", 3], None),
            "the body left out": ({"map": 1, "key": 2, "source": "a", "target": "b"}, [1, 2, "a", "b"], None),
            "a field it may not leave out": ({"map": 1, "key": 2, "source": "a"}, None,
                                             "the construct promote is given no 'target', a field it may not leave out"),
            "a field left out before one given": ({"map": 1, "key": 2, "source": "a", "body": 3}, None,
                                                  "the construct promote is given no 'target', a field it may not leave out"),
        }
        for name, (form, want, error) in cases.items():
            with self.subTest(name):
                if error is not None:
                    with self.assertRaisesRegex(ValueError, error):
                        table.arguments_of(promote, form)
                    continue
                self.assertEqual(want, table.arguments_of(promote, form))


class CheckTest(unittest.TestCase):
    """A row that may leave out shapes has a phrase for that in every
    language it has a template in (constructs.Row.Check)."""

    def test_check_refuses_a_language_without_an_omitted_template(self):
        promote = table.CONSTRUCTS["promote"]
        cases = {
            "no optional shape": (table.CONSTRUCTS["eq"], None),
            "an omitted template in each language": (promote, None),
            "a language without one": (table.Construct(**{**promote.__dict__, "omitted_templates": {"en": "x"}}),
                                       "no omitted template in ja"),
        }
        for name, (c, error) in cases.items():
            with self.subTest(name):
                if error is not None:
                    with self.assertRaisesRegex(ValueError, error):
                        table.check(c)
                    continue
                self.assertIsNone(table.check(c))


if __name__ == "__main__":
    unittest.main()
