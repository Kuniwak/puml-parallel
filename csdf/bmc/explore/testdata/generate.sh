#!/bin/sh
# Writes the diagram JSON of each diagram the tests walk, named by its path
# from the root of the repository, as
# csdfpromote -evaluator python=csdfglue-python -format json prints it,
# in the diagram's directory, with
# its markers lifted as csdfirbmc reads them (csdfbmc.lifting), so recording
# no language. Run from
# csdf/bmc/explore (go generate does).
set -eu
here=$(pwd)
root=$here/../../..
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
(cd "$root" && go build -o "$bin/" ./tools/csdfpromote ./tools/csdfglue-python)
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
for path in \
	examples/csdfirbmc/printer_formal \
	examples/csdfirbmc/printer_retry_formal \
	csdf/bmc/explore/testdata/client_server_formal \
	csdf/bmc/explore/testdata/vending_machine_formal \
	examples/csdfirbmc/vending_stock_formal \
	examples/csdfirbmc/vending_stock_ja_formal \
	csdf/bmc/explore/testdata/user_formal \
	csdf/bmc/explore/testdata/user_vending_machine_formal \
	examples/csdfirbmc/attempts/ATTEMPTS \
	csdf/bmc/explore/testdata/promote/MEMBERS \
	csdf/bmc/explore/testdata/promote/MODES \
	examples/csdfirbmc/promote/RECEIPTS \
	csdf/bmc/explore/testdata/fields/FIELDS \
	csdf/bmc/explore/testdata/waits/WAITS \
	csdf/bmc/explore/testdata/tickets/TICKETS \
	csdf/bmc/explore/testdata/bound/BOUND \
	csdf/bmc/explore/testdata/lanes/LANES \
	csdf/bmc/explore/testdata/prios/PRIOS \
	csdf/bmc/explore/testdata/inputs/INPUTS \
	csdf/bmc/explore/testdata/candidates/CANDIDATES \
	examples/csdfpromote/OPENCLOSE; do
	name=$(basename "$path")
	(cd "$root/$(dirname "$path")" && PATH="$bin:$PATH" "$bin/csdfpromote" -evaluator python=csdfglue-python -format json "$name.puml" 2>/dev/null) |
		PYTHONPATH="$root" python3 -c "$lift" > "testdata/$name.json"
done
