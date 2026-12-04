#!/bin/sh
# Writes into the directory given the tutorial of docs/tutorial in each
# language, under a directory of the language, with the web animator pages
# of the examples its last step links to, and the index, next to this
# script, which goes to either, from the root of the work tree. Needs go
# on the PATH; csdflayout and csdflayoutsvg draw every diagram, so no PlantUML.
set -eu

site="$1"
bin="$(mktemp -d)"
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/csdfreplweb" ./tools/csdfreplweb
go build -o "$bin/csdftutor" ./tools/csdftutor
go build -o "$bin/csdfdecorate" ./tools/csdfdecorate
go build -o "$bin/csdflayout" ./tools/csdflayout
go build -o "$bin/csdflayoutsvg" ./tools/csdflayoutsvg
go build -o "$bin/csdfparse" ./tools/csdfparse
go build -o "$bin/csdfcstinclude" ./tools/csdfcstinclude
go build -o "$bin/csdfpromote" ./tools/csdfpromote
go build -o "$bin/csdfbmc" ./tools/csdfirbmc
mkdir -p "$site"
# docs/tutorial/render.sh runs the tools built here.
PATH="$bin:$PATH"
export PATH

# shapes CHECKS DIAGRAM writes into $bin/shapes.json what the clauses of
# DIAGRAM, its promotion expanded, and the TYPES of the checks CHECKS say of
# the values of its types.
shapes() {
  "$bin/csdfparse" "$2" | "$bin/csdfcstinclude" | "$bin/csdfpromote" -evaluator-module csdfbmc.python_glue -format json > "$bin/diagram.json"
  "$bin/csdfbmc" shapes "$bin/diagram.json" "$1" > "$bin/shapes.json"
}

# checked PAGE LANG DIAGRAM CHECKS [PROSE] writes PAGE.html, in LANG, of the
# promoted DIAGRAM, whose clauses are in Python, suggesting values with the
# checks CHECKS, and showing PROSE's clauses for people, written in
# Japanese, over the formal ones.
checked() {
  shapes "$4" "$3"
  "$bin/csdfreplweb" -renderer csdflayoutsvg -lang "$2" ${5:+-prose "ja=$5" -prose-evaluator-module "ja=csdfbmc.nl_glue ja"} -shapes "$bin/shapes.json" -checks "$4" -evaluator-module "csdfbmc.python_glue $4" "$3" > "$site/$1.html"
}

# twin PAGE LANG PROSE FORMAL DEFS writes PAGE.html, in LANG, of the diagram
# FORMAL, whose clauses are in Python: its drawing is PROSE decorated in
# LANG, its clauses for people are PROSE's over the formal ones, and the
# page suggests values with the checks DEFS.
twin() {
  "$bin/csdfdecorate" -lang "$2" "$3" | "$bin/csdflayout" -base "$(dirname "$3")" | "$bin/csdflayoutsvg" > "$bin/drawing.svg"
  shapes "$5" "$4"
  "$bin/csdfreplweb" -lang "$2" -puml-exec "cat $bin/drawing.svg" -prose "$2=$3" -prose-evaluator-module "$2=csdfbmc.nl_glue $2" \
    -shapes "$bin/shapes.json" -checks "$5" -evaluator-module "csdfbmc.python_glue $5" \
    "$4" > "$site/$1.html"
}

# tutorial LANG writes the tutorial of docs/tutorial/LANG, in LANG, as
# $site/LANG/index.html.
tutorial() {
  mkdir -p "$site/$1"
  "$bin/csdftutor" -lang "$1" -evaluator-module csdfbmc.python_glue -prose-evaluator-module "$1=csdfbmc.nl_glue $1" -puml-exec "sh $PWD/docs/tutorial/render.sh $1" \
    "docs/tutorial/$1/scenario.json" > "$site/$1/index.html"
}

# Each tutorial and the pages its last step links to. RECEIPTS has its
# clauses for people in Japanese alone, so its English page shows the
# formal ones.
tutorial ja
checked ja/RECEIPTS ja examples/bmc/promote/RECEIPTS.puml examples/bmc/promote/receipts_checks.py examples/promote/RECEIPTS.puml
twin ja/vending_stock ja examples/bmc/vending_stock_ja.puml examples/bmc/vending_stock_ja_formal.puml examples/bmc/vending_stock_ja_formal_defs.py

tutorial en
checked en/RECEIPTS en examples/bmc/promote/RECEIPTS.puml examples/bmc/promote/receipts_checks.py
twin en/vending_stock en examples/bmc/vending_stock_en.puml examples/bmc/vending_stock_formal.puml examples/bmc/vending_stock_formal_defs.py

cp "$(dirname "$0")/index.html" "$site/index.html"
