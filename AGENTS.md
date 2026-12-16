# rex-fingers

Letter hints over paths, URLs, and hashes on a Rex pane, like tmux-fingers.
Go program plus a Lua plugin for Rex, the terminal multiplexer by
Superlogical. This file is the map for a coding agent asked to install,
configure, extend, or debug it.

## Rules

Never:

- Hex colors in a style. Styles name palette slots (`38;5;N`, `48;5;N`),
  so they follow the theme.
- Shell in a Lua string. The Lua side only builds an argv.

Ask first:

- `rex config reload`, and any edit to the user's Rex config.

Always:

- Add a case to `internal/patterns/patterns_test.go` with every pattern
  change.
- Declare an option once in `defaults` in `init.lua`, and document it in
  `README.md` under Configuration with the same name and default.
  `internal/cli/docs_test.go` checks both.
- Keep tmux-fingers' names and defaults where Rex allows it.
- Recheck `docs/REX-FACTS.md` when a Rex build changes behavior.

## Install it for a user

1. On a Mac, run the install script. It fetches the newest release,
   checks it, and puts the plugin and the program in
   `~/.config/rex/plugins/rex-fingers`. It edits no config. Run it again
   to update.
   ```sh
   sh -c 'script=$(curl -fsSL https://raw.githubusercontent.com/xeind/rex-fingers/main/scripts/install.sh) && sh -c "$script"'
   ```
   Run it in a Rex pane, where `rex` is on the `PATH`. Only when it
   exits 0, run the `version` command of the folder it printed, by
   default `~/.config/rex/plugins/rex-fingers/bin/rex-fingers version`,
   and use the lines it printed in step 2. On Linux, or when
   that folder is a git clone, build from source with the steps in
   `README.md` under Build from source. That needs Go 1.26: run `go
   version`, and if Go is missing, ask the user before you install it.
   `go build -o` ignores `GOBIN` and `GOPATH`. Git ignores `bin/`. When
   the script fails for another reason, such as a checksum, show the
   user its message and stop.
   In step 2, when the user's config already calls `fingers.setup`,
   edit that call; leave one call only.
2. In the user's Rex config, add the lines below. The config is the
   file `rex config check` prints after `path:`, or a file it requires;
   `~/.config/rex/init.lua` unless `XDG_CONFIG_HOME` or `REX_CONFIG` is
   set.
   ```lua
   local fingers_dir = os.getenv("HOME") .. "/.config/rex/plugins/rex-fingers"
   local fingers = dofile(fingers_dir .. "/lua/rex-fingers/init.lua")
   fingers.setup{
     binary = fingers_dir .. "/bin/rex-fingers",
   }
   ```
   `binary` must be an absolute path. Set `window_key = false` if the
   user wants one key only.
3. `rex config check`, then `rex config reload`.
4. Confirm with `rex keymap | grep rex_fingers`: `alt+f` for the focused
   pane and `alt+shift+f` for every pane of the window.

Every option and its default is in `README.md` under Configuration.
Unknown option names make `setup` error, so read the list before adding
one. To turn a kind of hint off or on, take its name from the "Hint
kinds" table under Use and put it in `disabled_patterns` or `patterns`;
`internal/cli/docs_test.go` keeps that table equal to the code.

## Change the keys or customize it for a user

Ask what the user wants, then change only the `fingers.setup{ ... }` call
in their Rex config. The table at the top of `docs/CONFIGURING.md` maps
each wish to its option. For each change:

1. Before you pick a key, run `rex keymap` and check that nothing else
   uses it.
2. Edit the option. Show the user the diff.
3. Run `rex config check`. Fix any error before you go on.
4. Ask the user before `rex config reload`.
5. Run `rex keymap | grep rex_fingers` and tell the user which keys are
   bound.

## Layout

| Path | Holds |
| --- | --- |
| `main.go` | package `main`: one call to `cli.Main`. It stays at the root so that `go install` of the module path builds the program |
| `internal/cli/cli.go` | CLI: the subcommand switch, `patterns`, `layouts`, `version`, `protocol`, `reader`, `agent`, `view`, `mode`; the shared options |
| `internal/cli/show.go` | `show`, for the float and typed in a pane; `attachTTY` for `--pid`, which stops the pane's programs; `showDetached` for `--detach` |
| `internal/cli/action.go` | `runAction`, the action of a pick; `copyText` and the clipboard commands |
| `internal/cli/pane.go` | CLI: `draw`, `press`, `restore` for `overlay = "pane"`, one pane or several `--pane` specs; each prints one JSON object; `--remote-paths` for a pane running ssh; `--remote` for a pane on a Rex host, written to a file; `--agent-file` and `writeAgentFile` for the agent on that host |
| `internal/cli/pane_state.go` | `runState` and `recover`, for a run left without restore |
| `internal/cli/pane_diff.go` | `locate` and `findOffset`, for the page a scrolled pane shows |
| `internal/cli/list.go` | CLI: `matches`, the text of each match as JSON, and `copy`, which runs a modifier's action on the pick, for the actions `rex_fingers_list`, `rex_fingers_list_shift`, and `rex_fingers_list_ctrl` |
| `internal/cli/target.go` | `resolveTarget`: a match to a URL, a folder, a file, or the nearest folder of a missing path; `openTarget` for `:open:` and `:reveal:`; `runOpener`, which a test replaces |
| `internal/cli/mode.go` | `mode`: turns the app's key mode on and off for `host_keys = "mode"`, and leaves it at the run's limit from a background copy |
| `internal/cli/await.go` | the background wait of `draw --await-views`, for `follow_scroll`; `viewCommand`, which has the app copy the rows a host's pane shows |
| `internal/inpane` | `Begin` and `Restore` sequences, `BeginAlt` and `RestoreAlt` for a scrolled pane, `TTY(pid)` to find the pane's tty; `Stop`, which stops the pane's programs so that `show --pid` can read its keys; for a pane on a Rex host, `AgentCommand` and `agent.lua`, the script the host's own `rex` runs, and `WriterCommand`, `ReaderCommand`, and `SubstituteCommand` |
| `internal/screen` | VT dump to lines of cells; `Parse`, `Line.Column`, `Line.CellAt` |
| `internal/patterns` | `Builtin` map, `Default` (all but `digit`), `Weight` per pattern for hint order, `Compile`, `Set.Find` with leftmost-longest overlap rule |
| `internal/hints` | `Generate` prefix-free hints; `Layouts` and `Alphabet` |
| `internal/ui` | `Overlay`: raw mode and `Run` in `ui.go`, drawing in `render.go`, key handling and modifiers in `keys.go` |
| `internal/rexcli` | `Perform`, which asks the app for one of its actions; `binary`, which finds `rex` when `PATH` has none; `Pane.Size`, `Capture`, `CaptureUnwrapped`, `Write`, `Pwd`, `Focus` through the `rex` CLI |
| `lua/rex-fingers/init.lua` | `setup(opts)`, the action, rect lookup, capture; for a pane on a Rex host, `host_run`, `agent_run`, which starts the agent and talks to it, and the reader and writer for a host without one |
| `assets/` | the icon and the logos; `assets/README.md` lists them |

## Commands

```sh
go test ./...                       # unit tests: screen, patterns, hints, CLI, docs
sh scripts/smoke_test.sh            # gofmt, vet, build, -race, 10 s fuzz; no Rex needed
sh scripts/test_in_pane.sh          # live cases; opens Rex sessions, overwrites the clipboard
sh scripts/test_resources.sh        # leaks, memory, 2 to 12 panes; about 3 minutes; fails if hints are up in the app
sh scripts/test_host_pane.sh        # a pane of a Rex host, on a second server it starts and stops; about 3 minutes
sh scripts/build_release.sh vX.Y.Z   # tarballs of a tag into dist/; publishes nothing; ask first
sh scripts/install.sh               # what a user runs through curl
sh scripts/test_install.sh          # every release download and install.sh, offline; about a minute
go vet ./... && gofmt -l .
go build -o bin/rex-fingers .       # bin/ is gitignored
rex config check && rex config reload
rex do rex_fingers -b "$REX_BLOCK"  # open the overlay on this pane
rex server logs | grep -i lua       # Lua errors the check misses
```

## Docs

Read the one the task needs:

- `docs/DESIGN.md`: before you change how hints are drawn, picked, or
  restored. The float, the pane overlay and its keys, the run file, a
  pane that writes during a run, window scope, `follow_scroll`, a pane
  on a Rex host.
- `docs/REX-FACTS.md`: before you rely on a Rex behavior, and when a
  result surprises you. What Rex does and lacks, with the build and date
  of each test.
- `docs/TESTING.md`: before you run a live script or test without a
  screen. What each script needs and overwrites, and the headless loops.
- `docs/HISTORY.md`: before you bring back a key mode, a key sent into
  Lua, or an option that was cut.
- `docs/HOST-PANES-STATUS.md`: before you work on a host's panes. The
  open faults, what was measured, and the review findings not yet fixed.
  `docs/REX-REPORT-DRAFT.md` is the unsent report to the Rex developers,
  kept out of git; a clone does not have it.
- `docs/CONFIGURING.md`: the user walkthrough, one check per step.
- `docs/TMUX-FINGERS.md`: every tmux-fingers option and its match here.
