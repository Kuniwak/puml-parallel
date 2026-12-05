#!/bin/sh
# Writes the diagram JSON of each example of examples/bmc the tests walk, as
# csdfpromote -evaluator-module csdfbmc.python_glue -format json prints it,
# in the example's directory, with
# its markers lifted as csdfirbmc reads them (csdfbmc.lifting), so recording
# no language. Run from
# csdf/bmc/explore (go generate does).
set -eu
here=$(pwd)
root=$here/../../..
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
(cd "$root" && go build -o "$bin/" ./tools/csdfpromote)
lift='
import json, sys
from csdfbmc.lifting import lifted
from csdfbmc.protocol import start_module
client = start_module("csdfbmc.python_glue", [])
doc = lifted(json.load(sys.stdin), client)
doc.pop("language", None)
json.dump(doc, sys.stdout, ensure_ascii=False, separators=(",", ":"))
print()
client.close()
'
for path in printer_formal printer_retry_formal ../../csdf/bmc/explore/testdata/client_server_formal ../../csdf/bmc/explore/testdata/vending_machine_formal vending_stock_formal vending_stock_ja_formal \
	../../csdf/bmc/explore/testdata/user_formal ../../csdf/bmc/explore/testdata/user_vending_machine_formal attempts/ATTEMPTS ../../csdf/bmc/explore/testdata/promote/MEMBERS ../../csdf/bmc/explore/testdata/promote/MODES promote/RECEIPTS ../../csdf/bmc/explore/testdata/fields/FIELDS ../../csdf/bmc/explore/testdata/waits/WAITS ../../csdf/bmc/explore/testdata/tickets/TICKETS ../../csdf/bmc/explore/testdata/bound/BOUND ../../csdf/bmc/explore/testdata/lanes/LANES ../../csdf/bmc/explore/testdata/prios/PRIOS ../../csdf/bmc/explore/testdata/inputs/INPUTS ../../csdf/bmc/explore/testdata/candidates/CANDIDATES ../promote/OPENCLOSE; do
	name=$(basename "$path")
	(cd "$root/examples/bmc/$(dirname "$path")" && PYTHONPATH="$root" "$bin/csdfpromote" -evaluator-module csdfbmc.python_glue -format json "$name.puml" 2>/dev/null) |
		PYTHONPATH="$root" python3 -c "$lift" > "testdata/$name.json"
done
