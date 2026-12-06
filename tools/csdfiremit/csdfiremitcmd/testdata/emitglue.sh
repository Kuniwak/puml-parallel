#!/bin/sh
# A glue of the language $1 providing the services $2 (default "emit"),
# answering every request after hello with the files of a model: what
# csdfiremit's tests start.
read -r line
printf '{"language": "%s", "protocol": 3, "provides": [%s]}\n' "$1" "${2:-\"emit\"}"
while read -r line; do
	printf '%s\n' '{"files": {"go.mod": "module csdfgo\n", "defs/defs.go": "package defs\n"}}'
done
