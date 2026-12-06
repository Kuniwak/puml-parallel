# Adds to each row csdfircover universe or traces prints for an edge
# "(#<i>)" the "origins" of the i-th edge of the diagram $ir (the JSON
# csdfpromote -format json prints, given by --slurpfile): the local edges
# it was promoted from. Other rows pass unchanged. See README.md, Coverage
# by local diagram.
(first(.item | capture("\\(#(?<i>[0-9]+)\\)$") | .i | tonumber) // null) as $i
| if .criterion == "edge" and $i != null then . + {origins: ($ir[0].edges[$i].origins // [])} else . end
