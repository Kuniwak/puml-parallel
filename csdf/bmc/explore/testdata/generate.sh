#!/bin/sh
# Writes the diagram JSON of each example of examples/bmc the tests walk, as
# csdfparse | csdfinclude | csdfpromote -format json prints it, in the
# example's directory for its !include. Run from csdf/bmc/explore (go
# generate does).
set -eu
here=$(pwd)
root=$here/../../..
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
(cd "$root" && go build -o "$bin/" ./tools/csdfparse ./tools/csdfinclude ./tools/csdfpromote)
for path in printer_formal printer_retry_formal client_server_formal vending_machine_formal vending_stock_formal vending_stock_ja_formal \
	user_formal user_vending_machine_formal attempts/ATTEMPTS promote/MEMBERS promote/MODES promote/RECEIPTS ../../csdf/bmc/explore/testdata/fields/FIELDS ../../csdf/bmc/explore/testdata/waits/WAITS ../../csdf/bmc/explore/testdata/tickets/TICKETS ../../csdf/bmc/explore/testdata/bound/BOUND ../../csdf/bmc/explore/testdata/lanes/LANES ../../csdf/bmc/explore/testdata/prios/PRIOS inputs/INPUTS candidates/CANDIDATES; do
	name=$(basename "$path")
	(cd "$root/examples/bmc/$(dirname "$path")" && "$bin/csdfparse" "$name.puml" | "$bin/csdfinclude" | "$bin/csdfpromote" -format json 2>/dev/null) > "testdata/$name.json"
done
