#!/bin/sh
# Writes testdata/csdfsvg/PATH.svg, the drawing of each diagram PATH.puml
# listed in testdata/csdfsvg/DIAGRAMS (a path from the root of the
# repository a line), as csdflayout and csdflayoutsvg draw it:
# csdflayout PATH.puml | csdflayoutsvg. The drawings keep the paths of their
# diagrams, so no two of them share a name.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
out=$here/csdfsvg
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd "$root" && go build -o "$tmp/" ./tools/csdflayout ./tools/csdflayoutsvg)
find "$out" -name '*.svg' -type f -exec rm -f {} +
while IFS= read -r path; do
	[ -n "$path" ] || continue
	svg=$out/${path%.puml}.svg
	(cd "$root" && "$tmp/csdflayout" "$path") > "$tmp/layout.json"
	"$tmp/csdflayoutsvg" "$tmp/layout.json" > "$tmp/drawing.svg"
	mkdir -p "$(dirname "$svg")"
	mv "$tmp/drawing.svg" "$svg"
done < "$out/DIAGRAMS"
find "$out" -type d -empty -delete
