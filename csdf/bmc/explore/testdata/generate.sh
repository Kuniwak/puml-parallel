#!/bin/sh
# Writes the diagram JSON of each example of examples/bmc the tests walk, as
# csdfparse | csdfinclude | csdfpromote -format json prints it. Run from
# csdf/bmc/explore (go generate does).
set -eu
root=../../..
for name in printer_formal printer_retry_formal client_server_formal vending_machine_formal vending_stock_formal vending_stock_ja_formal; do
	(cd "$root" && go run ./tools/csdfparse "examples/bmc/$name.puml" | go run ./tools/csdfinclude | go run ./tools/csdfpromote -format json) > "testdata/$name.json"
done
