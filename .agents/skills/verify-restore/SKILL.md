---
name: verify-restore
description: Check that drawing hints in a pane and putting it back leaves the pane exactly as it was, wrapped lines included. Use after a change to inpane.Restore, screen.Join, screen.Parse, or the frame a run paints.
---

# Verify the restore

**Property:** after `draw --begin` and `restore`, a pane's live screen and
the lines its terminal wrapped are byte for byte what they were before.
**Harm when broken:** a wrapped line becomes two lines for good, so the
next run hints each half on its own and a pick copies half a match.

## When to run it

A change to any of these: `Restore` in `internal/inpane/inpane.go`,
`Join` or `Parse` in `internal/screen/screen.go`, or what a run paints
(`internal/ui/render.go`). `RestoreRows`, the restore of a pane that
wrote during the run, is not covered.

## Run

```sh
go build -o bin/rex-fingers .
sh scripts/test_restore_property.sh 1 30    # seed, case count; about 1.5 s a case
```

It needs a running Rex server, `jq`, and `python3`, and opens and closes
a session named `fingers-restore-check`. `scripts/restore_cases.py` makes
the screens: lines near one to three times the pane's width, at 40, 57,
70, and 83 columns, with color across a wrap and wide characters at the
edge. Run four seeds, 1 to 4, before calling a change done.

## Read a failure

Each failure prints the case, its seed and width, and the lines that
changed. To replay one, run the script with that seed and look at case N
in its output; `restore_cases.py SEED COUNT DIR` writes the screens to
read.

- **A real bug:** the same case fails again on a rerun, and the diff
  shows a line split in two or two lines run together.
- **Not a bug:** a case that passes on a rerun. The script waits 0.6 s for
  the pane to print and 0.3 s for the restore; a busy machine can miss
  that. Rerun before you look further.

## Last confirmed

The check describes the code at commit `b6d8c6a`. On 2026-12-15: seeds 1 to 4, 30 cases each,
passed 120 of 120; v0.8.0's program failed 29 of 30 on seed 1, and so did
the current code with Restore's wrap handling removed. When the covered
files change, read them again, rerun, and move this commit forward.
