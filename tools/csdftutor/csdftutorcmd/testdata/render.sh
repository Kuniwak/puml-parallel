#!/bin/sh
# Stands for PlantUML in the tests of the tutorial's page: it writes the
# drawing of testdata/../../../replweb/testdata that the diagram read on
# the standard input is, told by a state it declares.
here="$(dirname "$0")/../../../replweb/testdata"
if grep -q vmIdle; then cat "$here/vending_machine.svg"; else cat "$here/choice.svg"; fi
