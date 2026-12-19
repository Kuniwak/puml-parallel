#!/bin/sh
# Writes the diagrams of the tutorial in the language given ($1) that are
# composed of others: the client and the server composed in parallel
# (chapter 7), and the compositions with the events between them hidden
# (chapter 8). Needs csdfirparallel and csdfirhide ($CSDFPARALLEL and
# $CSDFHIDE, else on the PATH). Run it again after changing a diagram the
# composed ones are made of.
set -eu

parallel="${CSDFPARALLEL:-csdfirparallel}"
hide="${CSDFHIDE:-csdfirhide}"
cd "$(dirname "$0")/${1:?usage: compose.sh LANG}/diagrams"

case "$1" in
  ja) between='要求;成功応答;失敗応答' retry='再要求' ;;
  en) between='request;successReply;failureReply' retry='retry' ;;
  *) echo "compose.sh: no language $1" >&2; exit 2 ;;
esac

"$parallel" -sync "$between" 7_client.puml 7_server.puml > 7_composed.puml
"$parallel" -sync "$between;$retry" 7_client.puml 7_server_retry.puml > 7_deadlock.puml
"$hide" -channels "$between" 7_composed.puml > 8_hidden.puml
"$hide" -channels "$between;$retry" 7_deadlock.puml > 8_deadlock_hidden.puml
"$parallel" -sync "$between" 8_client_retry.puml 7_server.puml | "$hide" -channels "$between" - > 8_livelock_hidden.puml
