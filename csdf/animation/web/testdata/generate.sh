#!/bin/sh
# Writes testdata/pumllayoutsvg/PATH.svg, the drawing of each diagram PATH.puml
# listed in testdata/pumllayoutsvg/DIAGRAMS (a path from the root of the
# repository a line), as pumllayout and pumllayoutsvg draw it:
# pumllayout PATH.puml | pumllayoutsvg. The drawings keep the paths of their
# diagrams, so no two of them share a name.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
out=$here/pumllayoutsvg
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd "$root" && go build -o "$tmp/" ./tools/pumllayout ./tools/pumllayoutsvg)
find "$out" -name '*.svg' -type f -exec rm -f {} +
while IFS= read -r path; do
	[ -n "$path" ] || continue
	svg=$out/${path%.puml}.svg
	(cd "$root" && "$tmp/pumllayout" "$path") > "$tmp/layout.json"
	"$tmp/pumllayoutsvg" "$tmp/layout.json" > "$tmp/drawing.svg"
	mkdir -p "$(dirname "$svg")"
	mv "$tmp/drawing.svg" "$svg"
done < "$out/DIAGRAMS"
find "$out" -type d -empty -delete
