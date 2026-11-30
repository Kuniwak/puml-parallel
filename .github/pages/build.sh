#!/bin/sh
# Writes the tutorial of docs/tutorial, as the index, and the web animator
# pages of the examples its last step links to into the directory given,
# from the root of the work tree. Needs go, plantuml and Graphviz on the
# PATH.
set -eu

site="$1"
bin="$(mktemp -d)"
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/csdfreplweb" ./tools/csdfreplweb
go build -o "$bin/csdftutor" ./tools/csdftutor
go build -o "$bin/csdfdecorate" ./tools/csdfdecorate
go build -o "$bin/csdfparse" ./tools/csdfparse
go build -o "$bin/csdfinclude" ./tools/csdfinclude
go build -o "$bin/csdfpromote" ./tools/csdfpromote
go build -o "$bin/csdfbmc" ./tools/csdfbmc
mkdir -p "$site"

# shapes CHECKS DIAGRAM writes into $bin/shapes.json what the clauses of
# DIAGRAM, its promotion expanded, and the TYPES of the checks CHECKS say of
# the values of its types.
shapes() {
  "$bin/csdfparse" "$2" | "$bin/csdfinclude" | "$bin/csdfpromote" -format json > "$bin/diagram.json"
  "$bin/csdfbmc" shapes "$bin/diagram.json" "$1" > "$bin/shapes.json"
}

# checked PAGE DIAGRAM CHECKS [PROSE] writes PAGE.html of the promoted
# DIAGRAM, whose clauses are in Python, suggesting values with the checks
# CHECKS, and showing PROSE's clauses for people, written in Japanese, over
# the formal ones.
checked() {
  shapes "$3" "$2"
  "$bin/csdfreplweb" ${4:+-prose "ja=$4"} -shapes "$bin/shapes.json" -checks "$3" -evaluator-module "csdfbmc.python_glue $3" "$2" > "$site/$1.html"
}

checked RECEIPTS examples/bmc/promote/RECEIPTS.puml examples/bmc/promote/receipts_checks.py examples/promote/RECEIPTS.puml

# twin PAGE LANG PROSE FORMAL DEFS writes PAGE.html of the diagram FORMAL,
# whose clauses are in Python: its drawing is PROSE decorated in LANG, its
# clauses for people are PROSE's over the formal ones, and the page suggests
# values with the checks DEFS.
twin() {
  "$bin/csdfdecorate" -lang "$2" "$3" | plantuml -pipe -tsvg > "$bin/drawing.svg"
  shapes "$5" "$4"
  "$bin/csdfreplweb" -puml-exec "cat $bin/drawing.svg" -prose "$2=$3" \
    -shapes "$bin/shapes.json" -checks "$5" -evaluator-module "csdfbmc.python_glue $5" \
    "$4" > "$site/$1.html"
}

twin vending_stock_ja ja examples/bmc/vending_stock_ja.puml examples/bmc/vending_stock_ja_formal.puml examples/bmc/vending_stock_ja_formal_defs.py

# The tutorial of docs/tutorial, the index of the site: its last step links
# to the pages above.
CSDFDECORATE="$bin/csdfdecorate" "$bin/csdftutor" -lang ja -puml-exec "sh $PWD/docs/tutorial/render.sh ja" docs/tutorial/ja/scenario.json > "$site/index.html"
