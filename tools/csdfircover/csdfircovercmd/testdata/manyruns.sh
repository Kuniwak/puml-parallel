#!/bin/sh
# A stand-in of a built model's guard judge refusing a trace of too many
# runs, as godriver says it.
echo "testdata/pp.json: guard.Replay: event 1: too many runs: more than $4; raise --max-runs" >&2
exit 2
