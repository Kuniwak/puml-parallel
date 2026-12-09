# Drops the maps $drop names from the JSON csdfpromote -format json prints:
# their families, the variables, and every conjunct of a guard or a post
# that reads one of them, at any depth of its arguments. Edges that come out
# alike, differing only in what was dropped, are merged into the first,
# drawn where each was (core.Dedup), as a diagram writes no edge twice. An
# over-approximation: see README.md, Dropping maps.
def reads: [.. | objects | select(.kind == "free") | .name] | any(. as $n | $drop | index($n) != null);
def kept: map(select(reads | not));
def dedup: reduce .[] as $e ([];
  (map(del(.drawn)) | index([$e | del(.drawn)])) as $i
  | if $i == null then . + [$e] else .[$i].drawn += ($e.drawn - .[$i].drawn) end);
.families |= map(select(.map as $m | $drop | index($m) == null))
| .vars |= map_values(map(select(.name as $n | $drop | index($n) == null)))
| .init_post |= kept
| .edges |= (map(.guard |= kept | .post |= kept) | dedup)
| .ends |= map(.guard |= kept)
