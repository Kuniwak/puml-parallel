#!/bin/sh
# The -puml-exec of the tutorial: reads a diagram on the standard input, in
# the directory of the diagram, and writes its drawing as SVG, decorated by
# csdfdecorate in the language given ($1, ja by default), the local
# diagrams of a promotion included, laid out by csdflayout and drawn by
# csdflayoutsvg. Needs csdfdecorate, csdflayout and csdflayoutsvg on the PATH.
set -eu

includes="$(mktemp -d)"
trap 'rm -rf "$includes"' EXIT
csdfdecorate -lang "${1:-ja}" -includes "$includes" | csdflayout | csdflayoutsvg
