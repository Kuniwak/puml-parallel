# The tutorial

`csdftutor scenario.json > tutorial.html` writes the tutorial of this
directory; `csdftutor -help` gives the format of the scenario. The page
published draws each diagram decorated, by `render.sh`:

```console
$ csdftutor -puml-exec "sh $PWD/docs/tutorial/render.sh" docs/tutorial/scenario.json > tutorial.html
```

- `scenario.json` lists the chapters and their steps: the text of each, the
  diagram it shows and what the animator of the diagram is put into.
- `steps/ja/C-S.md` is the text of the step S of the chapter C, in Japanese,
  the language the texts are written in first. `steps/en/` will hold their
  English versions, translated from the Japanese.
- `diagrams/` holds the diagrams the chapters show, but for those of
  `examples`.
- `render.sh` draws a diagram decorated by `csdfdecorate` in Japanese, and
  one holding promotion directives, which `csdfdecorate` refuses, as written.

`npm test`, at the root of the work tree, shows every step and fails on one
the animator cannot be put into.
