"""The reference glue of the evaluator protocol, for atoms written in the
pure subset of Python that csdfbmc.checks.check_pure enforces.

evaluator(args) returns the handler of the protocol's requests, which
csdfirbmc loads in-process with --evaluator-module; run as a command
(python3 -m csdfbmc.python_glue), it speaks the same requests as JSON lines
on its standard input and output.

An atom is a Python expression whose holes are names of their own. An
instance of a family is the map of its fields, and at(r, VIEW, ...) says
whether it is at one of the views of its family; type_values("T") is
the values of the type T of the TYPES the checks request gave the glue,
as the checker enumerates them (its sample, where TYPES gives one). A module of the definitions is given at and
type_values, and may not define either. A guard
atom is any expression; a post atom is $x' == expression, $x' in
expression, or a tuple of every value after the step on the left, where
expression reads none of them. An input function is a function of the
definitions, given the values before the step and returning the
valuations of the fields it gives, each a tuple or a list. An atom that is not Python of the pure
subset is an error: a clause not formalised is a function of the
environment, which the checks module declares (csdfbmc.environment).

The glue provides rendering too (docs/NO_BUILTIN_SYNTAX.md): it spells the
constructs as markers, calls of csdfbuiltin (csdfbmc.python_markers), and
lifts them back; an atom reads csdfbuiltin as the marker package
(csdfbmc.csdfbuiltin), which neither a definition nor an atom may bind.

csdfglue-python runs this module, the Python sources the binary carries,
its interpreter run with the flags of csdfbmc/embed.go. csdfglue-python,
or any glue in Python, refusing `--convention` exits 2 with argparse's
`unrecognized arguments: --convention`.

TypeValues. The name the generator puts in the scope of the definitions
and the atoms is `type_values("T")`. A Python glue's `type_values` reads
the types of its session, given by the `checks` request; nothing holds
types for the process.
"""
from __future__ import annotations

import ast
import importlib.util
import re
from dataclasses import dataclass
from typing import Callable

from csdfbmc.formal import FORMAL_GLOBALS, definitions, free_names, tells_apart
from csdfbmc import csdfbuiltin, python_boundaries as boundaries, python_markers as markers
from csdfbmc.checks_requests import checks_code_handle
from csdfbmc.protocol import Rendering, atom_handler, atom_of, atom_text, combined, read_after_step, serve
from csdfbmc.checks import PurityError, check_pure
from csdfbmc.values import at, freeze, type_values_of

LANGUAGE = "python"


class Glue:
    """Atoms in the pure subset of Python. defs are the paths of modules
    whose public names every atom may use: constants and helpers shared by
    the atoms, checked against the pure subset like a checks module."""

    def __init__(self, defs: list[str]):
        # Its functions tell where an instance is by the at atoms use, as a Go
        # function does by spec.At (docs/glues/go.md).
        # They and the atoms enumerate a type of TYPES by type_values, as Go
        # ones do by TypeValues: the types of the checks data the checks
        # request carried to this glue, none before.
        self.types: dict | None = None
        given = {"at": at, "type_values": self.type_values}
        self.globals = dict(FORMAL_GLOBALS, **given)
        trees = []
        # The sources of the definitions, which --symmetry reads of the
        # checks code.
        self.sources: list[tuple[str, str]] = []
        for path in defs:
            loaded = _load_defs(path, given)
            if markers.PACKAGE in loaded:
                raise ValueError(f"{path} binds {markers.PACKAGE}, the marker package's name, which no definition may bind")
            self.globals.update(loaded)
            with open(path, encoding="utf-8") as f:
                source = f.read()
            trees.append(ast.parse(source, filename=path))
            self.sources.append((path, source))
        self.globals[markers.PACKAGE] = csdfbuiltin
        # The definitions, which the symmetric request reads.
        self.defs = definitions(trees)
        self._compiled: dict[str, object] = {}

    def type_values(self, name: str) -> tuple:
        """type_values("T") as the glue's functions and atoms read it: of the
        types of the checks data, once the checks request has carried them."""
        return type_values_of(self.types, name)

    def give_types(self, types: dict) -> None:
        """Gives type_values the types of the checks data."""
        self.types = types

    def _eval(self, source: str, binding: dict):
        if source not in self._compiled:
            _check_atom(source)
            self._compiled[source] = compile(ast.parse(source, mode="eval"), f"<atom {source!r}>", "eval")
        # The holes are globals, not locals, so that a comprehension or a
        # generator expression, a scope of its own, reads them too.
        return eval(self._compiled[source], {**self.globals, **binding})

    def atom_guard(self, atom: dict, values: list) -> bool:
        source, names = _atom_source(atom)
        if len(values) != len(names):
            raise ValueError(f"the atom has {len(names)} arguments, but was given {len(values)} values")
        return bool(self._eval(source, dict(zip(names, values))))

    def atom_symmetric(self, atom: dict, params: list[int], maps: list[int], groups: list[list[str]],
                       holding: dict) -> str | None:
        """How the atom tells two IDs of a group apart, its arguments params
        ranging over them and maps keyed by them, holding saying more of
        what may hold one (the protocol's symmetric request), or None."""
        source, names = _atom_source(atom)

        def named(key):
            return None if key not in holding else {names[i] for i in holding[key]}
        found = tells_apart(ast.parse(source, mode="eval"), {names[i] for i in params}, {names[i] for i in maps},
                            [frozenset(g) for g in groups], self.defs, fields=holding.get("fields"),
                            valued=named("valued"), scalars=named("scalars"), scalar_fields=holding.get("scalar_fields"),
                            records=named("records"))
        if found is None:
            return None
        return re.sub(rf"{_HOLE}(\d+)", r"argument \1", found[1]) + ", so the IDs are not interchangeable"

    def atom_lint(self, atom: dict, role: str) -> str | None:
        """Why the atom is not Python of the pure subset in role, guard or
        post, or reads a name that is neither a hole, a builtin nor a
        definition; None when it is not so."""
        if role not in ("guard", "post"):
            raise ValueError(f"lint asks of an atom in the role 'guard' or 'post', not {role!r}")

        def shape(source: str, names: list[str]) -> None:
            if role == "post":
                primed = [n for n, p in zip(names, atom["primed"]) if p]
                _post_shape(source, primed, [n for n in names if n not in primed])
        return self._why_not_read(atom, shape)

    def atom_lint_function(self, atom: dict, role: str) -> str | None:
        """Why the atom, a next-state function, is not Python of the pure
        subset, or reads a name that is neither a hole, a builtin nor a
        definition; None when it is not so. Whether it returns records is
        left to the run (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the
        glue)."""
        if role != "post":
            raise ValueError(f"lint_function asks of an atom in the role 'post', not {role!r}")
        why = read_after_step(atom)
        if why is not None:
            return why
        return self._why_not_read(atom, lambda source, names: None)

    def _why_not_read(self, atom: dict, shape: Callable[[str, list[str]], None]) -> str | None:
        """Why the atom is not Python of the pure subset, of the shape shape
        checks, or reads a name that is neither a hole, a builtin nor a
        definition; None when it is not so."""
        try:
            source, names = _atom_source(atom)
            _check_atom(source)
            shape(source, names)
        except SyntaxError as e:
            return f"SyntaxError: {e.msg}"
        except (PurityError, ValueError) as e:
            return str(e)
        undefined = sorted(free_names(ast.parse(source, mode="eval")) - set(self.globals) - set(names))
        if undefined:
            return f"{', '.join(undefined)} is neither a builtin nor a definition of the glue's arguments"
        return None

    def inputs(self, function: str, values: list) -> list[list]:
        """The valuations the input function of the definitions named
        function returns of values, the state before the step."""
        if function in FORMAL_GLOBALS:
            raise ValueError(f"{function} is a builtin of the glue, not an input function of the definitions; give the input function another name")
        f = self.globals.get(function)
        if not callable(f):
            raise ValueError(f"no input function {function} among the definitions; define it in a module of the glue's arguments")
        return [[freeze(v) for v in valuation] for valuation in f(*values)]

    def atom_post(self, atom: dict, values: list) -> list[list]:
        """The values after the step, of the primed arguments in order, that
        the atom allows from values, those of the others in order."""
        source, names = _atom_source(atom)
        primed = [n for n, p in zip(names, atom["primed"]) if p]
        before = [n for n, p in zip(names, atom["primed"]) if not p]
        if len(values) != len(before):
            raise ValueError(f"the atom has {len(before)} arguments before the step, but was given {len(values)} values")
        targets, chosen = _post_shape(source, primed, before)
        options = self._eval(chosen, dict(zip(before, values)))
        if targets.is_tuple:
            return [[freeze(v) for v in _ordered(targets.names, primed, o)] for o in options]
        return [[freeze(o)] for o in options]

    def atom_boundaries(self, atom: dict, role: str) -> dict | None:
        """The TREE of the atom's conditions, a guard's, and values of its
        arguments on and just off their boundaries (docs/GLUE_PROTOCOL.md,
        Boundaries); None for a post, which is no decision, and for an atom
        that is not Python of the pure subset, which the glue does not read."""
        if role not in ("guard", "post"):
            raise ValueError(f"boundaries asks of an atom in the role 'guard' or 'post', not {role!r}")
        if role == "post":
            return None
        try:
            source, names = _atom_source(atom)
            _check_atom(source)
        except (SyntaxError, PurityError, ValueError):
            return None
        return boundaries.tree(ast.parse(source, mode="eval").body, names, lambda leaf: _source_atom(leaf, atom["primed"]))

    def lift(self, atom: dict, role: str) -> dict | None:
        """The FORM the atom's markers spell, None when it holds none
        (csdfbmc.python_markers)."""
        source, _ = _atom_source(atom)
        return markers.lift(source, atom["primed"])

    def render(self, form: dict, role: str, primed: list[bool]) -> dict:
        """The atom spelling form, its arguments primed as primed says."""
        return _source_atom(markers.render(form), primed)


def _check_atom(source: str) -> None:
    """Refuses source unless it is of the pure subset and leaves the marker
    package's name bound to the package."""
    check_pure(source, f"<atom {source!r}>")
    if markers.binds_package(ast.parse(source, mode="eval")):
        raise ValueError(f"the atom {source!r} binds {markers.PACKAGE}, the marker package's name, which no atom may bind")


# The name an atom's argument i is read as; an atom's own text may not use it.
_HOLE = markers.HOLE


def _atom_source(atom: dict) -> tuple[str, list[str]]:
    """The Python an atom is, its holes read as names, and those names by
    argument index."""
    text, holes, primed = atom["text"], atom["holes"], atom["primed"]
    if len(text) != len(holes) + 1:
        raise ValueError(f"an atom has one piece of text more than it has holes, not {len(text)} pieces for {len(holes)} holes")
    for k, h in enumerate(holes):
        if not isinstance(h, int) or isinstance(h, bool) or not 0 <= h < len(primed):
            raise ValueError(f"hole {k} reads argument {h!r}, but the atom has {len(primed)} arguments")
    if any(_HOLE in t for t in text):
        raise ValueError(f"an atom of this glue may not use the names {_HOLE}N, which stand for its holes")
    names = [f"{_HOLE}{i}" for i in range(len(primed))]
    return atom_text(atom, lambda i: names[i]), names


def _source_atom(source: str, primed: list[bool]) -> dict:
    """The atom source is, its holes read as names as _atom_source reads
    them, its arguments primed as primed says."""
    return atom_of(*markers.split(source), primed)


_POST_SHAPE = ("a post atom of this glue is $x' == expression, $x' in expression, or a tuple of every "
               "value after the step, ($x', $y') == expression or in one, where expression reads none of them")


@dataclass(frozen=True)
class _Targets:
    names: tuple[str, ...]
    is_tuple: bool


def _post_shape(source: str, primed: list[str], before: list[str]) -> tuple[_Targets, str]:
    """What a post atom gives a value to, and the source of the collection
    of what it may choose for them."""
    body = ast.parse(source, mode="eval").body
    if not (isinstance(body, ast.Compare) and len(body.ops) == 1 and isinstance(body.ops[0], (ast.Eq, ast.In))):
        raise ValueError(_POST_SHAPE)
    left, right = body.left, body.comparators[0]
    if isinstance(left, ast.Name):
        targets = _Targets((left.id,), False)
    elif isinstance(left, ast.Tuple) and all(isinstance(e, ast.Name) for e in left.elts):
        targets = _Targets(tuple(e.id for e in left.elts), True)
    else:
        raise ValueError(_POST_SHAPE)
    for n in targets.names:
        if n in before:
            raise ValueError(f"argument {n[len(_HOLE):]} is a value before the step; the left of a post atom holds only "
                             f"the values after it")
    if sorted(targets.names) != sorted(primed) or free_names(right) & set(primed):
        raise ValueError(_POST_SHAPE)
    right_source = ast.unparse(right)
    return targets, (f"[{right_source}]" if isinstance(body.ops[0], ast.Eq) else right_source)


def _ordered(names: tuple[str, ...], primed: list[str], option) -> list:
    """option, a tuple of values for names, reordered as primed."""
    if len(option) != len(names):
        raise ValueError(f"the post atom chose {option!r}, {len(option)} values for {len(names)} values after the step")
    by_name = dict(zip(names, option))
    return [by_name[n] for n in primed]


def _load_defs(path: str, given: dict) -> dict:
    """The public names of the module at path, which is given the names of
    given and may not define them itself."""
    with open(path, encoding="utf-8") as f:
        check_pure(f.read(), path)
    spec = importlib.util.spec_from_file_location("csdf_clause_defs", path)
    module = importlib.util.module_from_spec(spec)
    for name, v in given.items():
        setattr(module, name, v)
    try:
        spec.loader.exec_module(module)
    except Exception as e:
        raise ValueError(f"{path}: {type(e).__name__}: {e}") from e
    for name, v in given.items():
        if getattr(module, name, None) is not v:
            raise ValueError(f"{path} defines {name}, which the glue gives its functions; give it another name")
    return {k: v for k, v in vars(module).items() if not k.startswith("_")}


def evaluator(args: list[str]) -> Callable[[dict], dict]:
    """The handler of the protocol's requests; args are the paths of the
    modules of shared definitions, which give the checks code too."""
    glue = Glue(args)
    return combined(_atoms(glue), checks_code_handle(glue.globals, glue.sources, glue.give_types))


def _atoms(glue: Glue) -> Callable[[dict], dict]:
    return atom_handler(LANGUAGE, guard=glue.atom_guard, post=glue.atom_post, symmetric=glue.atom_symmetric, lint=glue.atom_lint, lint_function=glue.atom_lint_function,
                        inputs=glue.inputs, rendering=Rendering(render=glue.render, lift=glue.lift, markers=markers.MARKERS, reads=markers.READS),
                        boundaries=glue.atom_boundaries)


def main(argv: list[str], stdin, stdout, stderr) -> int:
    """Runs the glue as the command csdfglue-python DEFS...: loads DEFS,
    refusing them with exit 2 before answering anything, then answers the
    requests of stdin on stdout."""
    try:
        handle = evaluator(argv)
    except Exception as e:
        stderr.write(f"csdfglue-python: {e}\n")
        return 2
    serve(handle, stdin, stdout)
    return 0


if __name__ == "__main__":
    import sys

    sys.exit(main(sys.argv[1:], sys.stdin, sys.stdout, sys.stderr))
