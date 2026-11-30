#!/bin/sh
# The -puml-exec of the tutorial: reads a diagram on the standard input and
# writes its drawing, decorated by csdfdecorate in Japanese, as SVG. A
# diagram holding promotion directives, which csdfdecorate refuses, is drawn
# as written: the arrows of its local diagrams carry events alone. Needs
# csdfdecorate ($CSDFDECORATE, else on the PATH) and plantuml.
set -eu

src="$(mktemp)"
decorated="$(mktemp)"
err="$(mktemp)"
trap 'rm -f "$src" "$decorated" "$err"' EXIT
cat > "$src"
if "${CSDFDECORATE:-csdfdecorate}" -lang ja < "$src" > "$decorated" 2> "$err"; then
  plantuml -pipe -tsvg < "$decorated"
elif grep -q "promotion directives" "$err"; then
  plantuml -pipe -tsvg < "$src"
else
  cat "$err" >&2
  exit 1
fi
