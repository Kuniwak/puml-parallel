#!/bin/sh
# A test stub standing for PlantUML, csdftutor's default renderer, in the
# tests of the tutorial's page: it writes the PlantUML drawing of
# testdata/../../../replweb/testdata/plantuml that the diagram read on the
# standard input is, told by a state it declares.
here="$(dirname "$0")/../../../replweb/testdata/plantuml"
if grep -q vmIdle; then cat "$here/vending_machine.svg"; else cat "$here/choice.svg"; fi
