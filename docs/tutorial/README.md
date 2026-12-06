# The tutorial

The tutorial is written once per language, each in a directory of its own:
`ja/` in Japanese, the language it is written in first, and `en/` in
English, translated from it. A language has its own diagrams, since their
events and their clauses are written in it, and so its own scenario, whose
actions name them. `csdftutor -help` gives the format of a scenario.

```console
$ csdftutor -lang ja -evaluator-module csdfbmc.python_glue -puml-exec "sh $PWD/docs/tutorial/render.sh ja" docs/tutorial/ja/scenario.json > tutorial.html
```

In each language:

- `scenario.json` lists the chapters and their steps: the text of each, the
  diagram it shows and what the animator of the diagram is put into.
- `steps/C-S.md` is the text of the step S of the chapter C.
- `diagrams/` holds the diagrams the chapters show, but for those of
  `examples`; `formal/` the formal twins of those whose clauses the
  animator reads, the same diagrams line for line with their clauses in
  Python, and `checks.py` the checks module the animator suggests their
  values with.
- `diagrams/system.json` is the composition tree of the client and the
  server whose program the last step of chapter 9 generates by `csdfimpl`;
  a test of `csdf/impl/golang` runs that program as the step does.

`compose.sh LANG` writes the diagrams of chapters 7 and 8 that are made of
others, `7_composed.puml`, `7_deadlock.puml` and the `8_*_hidden.puml`
ones, by `csdfparallel` and `csdfhide`; run it again after changing a
diagram they are made of.

`render.sh LANG` draws a diagram decorated by `csdfdecorate` in LANG, the
local diagrams of a promotion included, with `pumllayout` and `pumllayoutsvg`
rather than PlantUML; the three must be on the PATH.

`npm test`, at the root of the work tree, shows every step and fails on one
the animator cannot be put into.
