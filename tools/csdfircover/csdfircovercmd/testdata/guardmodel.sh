#!/bin/sh
# A stand-in of a built model's guard judge for the tests: it wants
# --guard-traces - --max-runs N, refusing N not positive as the driver
# does, reads the trace list, and prints a line
# per trace, the edge #1's leaf true covered by every run and the edge
# #0's leaf false by some.
[ "$1 $2 $3" = "--guard-traces - --max-runs" ] || { echo "unexpected arguments: $*" >&2; exit 3; }
[ "$4" -gt 0 ] || { echo "--max-runs $4 is not positive" >&2; exit 2; }
read -r header
while read -r path; do
  printf '{"trace":"%s","runs":2,"all":[{"edge":1,"conjunct":0,"leaf":"leaf","value":true}],"some":[{"edge":0,"conjunct":0,"leaf":"leaf","value":false}]}\n' "$path"
done
