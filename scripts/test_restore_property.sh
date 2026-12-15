#!/bin/sh
# Property: drawing hints in a pane and putting it back leaves the pane
# exactly as it was, its screen and the lines the terminal wrapped. If it
# breaks, a later run splits a wrapped match and the pane's lines stay
# broken.
#
# It prints seeded random screens (scripts/restore_cases.py) into one Rex
# pane at the case's width, runs the real draw --begin and restore on the
# pane's tty, and compares the live screen's VT and unwrapped text before
# and after. Needs rex, jq, python3, and bin/rex-fingers; opens a session
# named fingers-restore-check and closes it. About 1.5 s a case.
#
#   sh scripts/test_restore_property.sh [SEED] [COUNT]
cd "$(dirname "$0")/.." || exit 1
SEED=${1:-1} COUNT=${2:-30}
BIN=./bin/rex-fingers
W=$(mktemp -d "${TMPDIR:-/tmp}/rex-fingers-restore.XXXXXX") || exit 1
trap 'rex kill "$S" >/dev/null 2>&1; rm -rf "$W"' EXIT
python3 -I scripts/restore_cases.py "$SEED" "$COUNT" "$W/cases" || exit 1
S=$(rex new fingers-restore-check --json -- sh | jq -r .session_id)
sleep 1.5
B=$(rex api call -s "$S" session.view '{}' | jq -r '.windows[0].layers[0].blocks[0].block_id')
T=/dev/$(ps -o tty= -p "$(rex block call -s "$S" -b "$B" process | jq -r .child.pid)" | tr -d ' ')
area='"area":{"from":{"tag":"active","x":0,"y":0}}'
snap() {
  rex block call -s "$S" -b "$B" format "{\"format\":\"vt\",$area}" | jq -j .content > "$1.vt"
  rex block call -s "$S" -b "$B" format "{\"format\":\"text\",\"unwrap\":true,\"trim\":true,$area}" | jq -j .content > "$1.txt"
}
passed=0 failed=0 n=0
while [ "$n" -lt "$COUNT" ]; do
  cols=$(cat "$W/cases/$n.cols")
  rex block call -s "$S" -b "$B" resize "{\"columns\":$cols,\"rows\":20}" >/dev/null 2>&1
  rex send -s "$S" -b "$B" "clear; cat $W/cases/$n.txt" && rex send-key -s "$S" -b "$B" enter
  sleep 0.6
  snap "$W/before"
  cp "$W/before.vt" "$W/run.vt"; cp "$W/before.txt" "$W/run.txt"
  set -- --tty "$T" --vt-file "$W/run.vt" --text-file "$W/run.txt" --rows 20 --cols "$cols"
  $BIN draw --begin "$@" > /dev/null
  $BIN restore "$@" > /dev/null
  sleep 0.3
  snap "$W/after"
  if cmp -s "$W/before.vt" "$W/after.vt" && cmp -s "$W/before.txt" "$W/after.txt"; then
    passed=$((passed + 1))
  else
    failed=$((failed + 1))
    echo "FAIL case $n (seed $SEED, $cols columns): the lines changed"
    diff "$W/before.txt" "$W/after.txt" | grep '^[<>]' | head -4 | cut -c1-100 | sed 's/^/    /'
  fi
  n=$((n + 1))
done
echo "passed $passed, failed $failed"
[ "$failed" = 0 ]
