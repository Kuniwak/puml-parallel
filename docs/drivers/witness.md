Witness search
==============


Interface
---------

| Driver | Interface | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|---|
| witness search | main, standard streams and files | `--witness DIR`, `--max-states`, `--jobs` | trace JSONs under DIR, their paths as a TSV of the column `path` on stdout, warnings on stderr | 0 written, 2 the search failed | none language-neutral (#690); a Go test of the coverage only |
