<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-claw-glass-rex-dark.png">
    <img src="assets/logo-claw-glass-rex.png" width="144" alt="rex-fingers: a dinosaur arm shaped like the letter F, with a claw on each finger, in frosted glass on a tile in Rex's colours">
  </picture>
</p>

# rex-fingers

Short arms, long reach.

Letter hints over the paths, URLs, and hashes in a
[Rex](https://www.superlogical.com/rex) pane. Type a hint and the match
goes to the clipboard. A port of
[tmux-fingers](https://github.com/Morantron/tmux-fingers).

<p align="center">
  <img src="assets/demo-window-hints.gif" width="960" alt="Alt-Shift-f in a Rex window with nvim, Claude Code, and a shell: every path, URL, and commit hash in the three panes gets a red letter hint">
</p>

## Copy to agent

The short way: paste this into your coding agent.

```text
Install rex-fingers for me in Rex.
Read the section "Install it for a user" in
https://raw.githubusercontent.com/xeind/rex-fingers/main/AGENTS.md
and follow it.
In setup, give binary as an absolute path.
Run rex config check. Then ask me before you reload my config.
Report which keys you bound: alt+f and alt+shift+f.
```

## Install by hand

On a Mac, with Rex installed. Run the commands in a Rex pane, where
`rex` is on the `PATH`.

1. Fetch the plugin and its program:

   ```sh
   sh -c 'script=$(curl -fsSL https://raw.githubusercontent.com/xeind/rex-fingers/main/scripts/install.sh) && sh -c "$script"'
   ```

   It puts both in `~/.config/rex/plugins/rex-fingers`, checks the
   download against the release's checksums, and prints step 2 with the
   folder it used. It does not touch your Rex config. If it ends with an
   error, stop there: it has changed nothing.

2. Add to your Rex config, the file `rex config check` prints after
   `path:`. That is `~/.config/rex/init.lua` unless you set
   `XDG_CONFIG_HOME` or `REX_CONFIG`.

   ```lua
   local fingers_dir = os.getenv("HOME") .. "/.config/rex/plugins/rex-fingers"
   local fingers = dofile(fingers_dir .. "/lua/rex-fingers/init.lua")
   fingers.setup{
     binary = fingers_dir .. "/bin/rex-fingers",
   }
   ```

3. Run `rex config check`, then `rex config reload`.
   `rex keymap | grep rex_fingers` should list `alt+f` and `alt+shift+f`.

To update, run the line of step 1 again, then `rex config reload`.

Coming from v0.4.2 or older? That install is a git clone, and the
script won't replace it. Move it aside, run step 1, then delete the old
folder once rex-fingers works. Your `fingers.setup` lines don't change:

```sh
mv ~/.config/rex/plugins/rex-fingers ~/.config/rex/plugins/rex-fingers.old
```

To keep the clone instead, see [Build from source](#build-from-source).

Tested with Rex for Mac 0.1.0 (2044) in nushell, bash, and zsh; panes of
a Rex host with snapshot 2107; Rex for iPhone 0.1.2 with Rex for Mac
snapshot 2254.
rex-fingers makes no network call after the install.

## Build from source

On Linux, or to build it yourself, you need Go 1.26 or newer and git.
For the clipboard, Linux needs `wl-copy`, `xclip`, or `xsel`. Only the
unit tests have run on Linux.

```sh
git clone --branch v0.8.1 --depth 1 https://github.com/xeind/rex-fingers ~/.config/rex/plugins/rex-fingers
go build -C ~/.config/rex/plugins/rex-fingers -o bin/rex-fingers .
~/.config/rex/plugins/rex-fingers/bin/rex-fingers version   # prints v0.8.1
```

Then follow steps 2 and 3 above. To update a clone, move it to the new
tag and build again:

```sh
git -C ~/.config/rex/plugins/rex-fingers fetch --depth 1 origin tag v0.8.1
git -C ~/.config/rex/plugins/rex-fingers checkout v0.8.1
go build -C ~/.config/rex/plugins/rex-fingers -o bin/rex-fingers .
```

Then run `rex config check`, and `rex config reload` when it passes:
Rex keeps the old plugin until it loads the config again.

The install script refuses a folder that is a git clone, so it never
replaces one. An install older than v0.4.2 used `go install`:
[docs/HISTORY.md](docs/HISTORY.md), "The prebuilt tarball", says how to
clean it up.

## Use

| Key | Does |
| --- | --- |
| <kbd>Alt-f</kbd> | hint the focused pane |
| <kbd>Alt-Shift-f</kbd> | hint every pane in the window |
| hint | copy the match |
| <kbd>Shift</kbd> + hint | paste it into the pane |
| <kbd>Ctrl</kbd> + hint | open it; with `ctrl_action = ":reveal:"`, show a file in Finder |
| <kbd>Esc</kbd>, <kbd>q</kbd>, <kbd>Space</kbd>, <kbd>Ctrl-c</kbd>, or the trigger again | leave |

On a Mac, <kbd>Alt</kbd> is <kbd>Option</kbd>.
`~/.config/rex/plugins/rex-fingers/bin/rex-fingers patterns`
lists what gets a hint.

### Hint kinds

Each kind of text that gets a hint has a name. Every kind is on except
`digit`.

| Name | Hints | Default |
| --- | --- | --- |
| `url` | `https://…`, `git@host:repo.git`, `ssh://…`, `file:///…`, a Rex session link `rex://session/…` | on |
| `path` | `/usr/local/bin`, `src/app.go`, `~/.config` | on |
| `file-line` | `main.go:42`, `src/app.ts:10:5` | on |
| `quoted-path` | a path with spaces in quotes, `"/My Files/a.txt"` | on |
| `markdown-url` | the link in `[text](https://…)` | on |
| `resume` | the command that reopens a coding agent's session, below | on |
| `sha` | a git hash, `3f2a9c1` | on |
| `uuid` | `1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d` | on |
| `ip` | `192.168.1.24` | on |
| `ipv6` | `fe80::1` | on |
| `email` | `you@example.com` | on |
| `semver` | `v1.2.3` | on |
| `hex` | `0x1F` | on |
| `color` | `#ff8800` | on |
| `kubernetes-pod` | `api-7d9f8b6c5-x2k4p` | on |
| `git-status` | a file named by `git status` | on |
| `git-status-branch` | the branch in "up to date with …" | on |
| `diff` | the file in `+++ b/path` | on |
| `digit` | a number of four or more digits | off |

`resume` hints the whole command, so <kbd>Shift</kbd> + hint types it
ready to run: `claude --resume ID` or `-r`, `pi --session ID` or
`--fork`, `codex resume ID`, `agy --conversation ID`, `opencode`,
`opencode-native`, or `opencode2-node` with `--session ID` or `-s`,
`gemini`, `copilot`, or `vibe` with `--resume ID`, and
`crush --session ID`.

To turn kinds off, list them in `setup`:

```lua
fingers.setup{
  binary = fingers_dir .. "/bin/rex-fingers",
  disabled_patterns = { "resume", "color" },
}
```

To hint only some kinds, list those instead, as `patterns`; `digit`
gets hints only when it is listed there. Your own patterns go in
`extra`, as Go regular expressions.

### Change it with your coding agent

Paste one of these into your agent, in a Rex pane:

```text
In my Rex config, find the fingers.setup{...} call for rex-fingers.
Add disabled_patterns = { "resume" } so agent resume commands get no hints.
The names are in the "Hint kinds" table of
https://raw.githubusercontent.com/xeind/rex-fingers/main/README.md.
Run rex config check, then ask me before rex config reload.
```

```text
In my Rex config, in the fingers.setup{...} call for rex-fingers, set
hint_style = "fg=black,bg=yellow,bold" and highlight_style = "fg=yellow".
Run rex config check, then ask me before rex config reload.
```

```text
In my Rex config, in the fingers.setup{...} call for rex-fingers, add
extra = { [[\b[A-Z][A-Z0-9]+-\d+\b]] } so ticket IDs like PROJ-1234 get hints.
Run rex config check, then ask me before rex config reload.
```

That ticket pattern also hints words such as `HTTP-2`.

### On iPhone

Install on the Mac as above; there is nothing to install on the phone.
The plugin runs in the Mac's Rex server, and the phone gets its actions
when it connects to that server. In the Rex app for iPhone the trigger
key does nothing, so start a run from the app's Command Palette:

- **Fingers: Copy by Hint** draws the hints. Type a hint letter to copy
  the match.
- **Fingers: Copy from a List** shows the pane's matches as a list. Tap
  one to copy it. **Fingers: Paste from a List** and **Fingers: Open
  from a List** do what <kbd>Shift</kbd> and <kbd>Ctrl</kbd> + hint do:
  they run `shift_action` and `ctrl_action`.
- At a shell prompt, `rex-fingers show`, with the full path of the
  program, hints the pane it runs in.

The pick goes to the clipboard of the Mac and of the phone. The phone
reads the plugin's actions when it connects: after `rex config reload`,
close the app and open it again. [Limits](#limits) says what each way
costs.

## Configuration

Every option, with its default. An unknown name fails `rex config check`.

```lua
fingers.setup{
  binary = "",                    -- absolute path of rex-fingers; set it: the in-pane runs search the Rex server's PATH
  key = "alt+f",                  -- any Rex key or sequence; false binds nothing
  window_key = "alt+shift+f",     -- a key that hints every pane of the window; false binds nothing
  overlay = "pane",               -- "pane": draw into the pane; "float": a floating pane over yours
  patterns = {},                  -- built-in names to enable; empty is all but digit
  disabled_patterns = {},         -- built-in names to leave out, such as { "resume" }
  extra = {},                     -- more patterns, Go regexps; (?<match>...) picks the copied part
  main_action = ":copy:",         -- hint
  shift_action = ":paste:",       -- Shift + hint
  ctrl_action = ":open:",         -- Ctrl + hint
  alt_action = "",                -- Alt + hint
  copy_command = "",              -- what :copy: runs; empty finds pbcopy, wl-copy, xclip, or xsel
  keyboard_layout = "qwerty",     -- which letters are hints; rex-fingers layouts lists the names
  alphabet = "",                  -- the hint letters themselves, overriding the layout
  hint_position = "left",         -- "left" or "right" end of the match, or the blank "gutter" before it, else its end
  hint_style = "",                -- the hint letters; empty means fg=black,bg=brightblue,bold
  highlight_style = "",           -- the rest of the match; empty means fg=brightblue,bold
  dim = true,                     -- dim everything that is not a match
  flash = false,                  -- show the pick in reverse video for 150 ms
  follow_scroll = false,          -- experimental: hint the rows the focused pane is scrolled to
  host_follow_scroll = false,     -- experimental: the same on a pane of a Rex host; the selection shows for a second
  host_keys = "reader",           -- on a Rex host: "reader" reads the keys in a small pane, "substitute" in a pane that takes the pane's place, "mode" in a key mode
}
```

- **Actions:** `:copy:`, `:paste:`, `:open:`, `:reveal:`, `""` for
  nothing, or a shell command that reads the match on standard input,
  with `MODIFIER`, `HINT`, `REX_SESSION`, and `REX_BLOCK` set. Every pick is copied first. `:open:`
  and `:reveal:` take a relative path, `~`, and `file.go:12`, from the
  pane's directory.
- **Styles:** written as in tmux-fingers, such as `fg=yellow,bold`, or as
  SGR numbers, such as `1;38;5;3`. See [Colors](#colors).

[docs/CONFIGURING.md](docs/CONFIGURING.md) maps each wish to its option.
[docs/TMUX-FINGERS.md](docs/TMUX-FINGERS.md) maps every tmux-fingers
option.

### Colors

The hints use your theme's colors: by default a black letter on bright
blue, and the rest of the match in bright blue. Pick other colors of the
theme with `hint_style` and `highlight_style`. For yellow hints:

```lua
fingers.setup{
  binary = fingers_dir .. "/bin/rex-fingers",
  hint_style = "fg=black,bg=yellow,bold",
  highlight_style = "fg=yellow",
}
```

Or green letters with no box, underlined matches, and the screen around
them left bright:

```lua
fingers.setup{
  binary = fingers_dir .. "/bin/rex-fingers",
  hint_style = "fg=brightgreen,bold",
  highlight_style = "fg=green,underscore",
  dim = false,
}
```

- **Colors:** `black`, `red`, `green`, `yellow`, `blue`, `magenta`,
  `cyan`, `white`, the same with `bright` in front, such as `brightred`,
  `colour0` to `colour255`, or `default`. Each is a slot of the theme's
  palette, so a new theme recolors the hints too. A hex color such as
  `#ff0000` is refused for that reason.
- **Attributes:** `bold`, `dim`, `italics`, `underscore`, `blink`, and
  `reverse`.
- `fg=` is the letter's color and `bg=` the box behind it. Separate the
  parts with commas or spaces.
- SGR numbers work too: `hint_style = "1;38;5;0;48;5;3"` is the yellow
  hint above.
- After an edit, run `rex config check`, then `rex config reload`. A
  style with a mistake is reported by the next run, in `rex server logs`.

### Coding agent sessions

The `resume` pattern hints the whole command that reopens a coding
agent's session, such as `claude --resume 1b2c…`, `pi --session 0199…`,
`codex resume 0199…`, or `opencode -s ses_…`, as the agent prints it
when it exits. It knows the agents Rex itself resumes, Claude Code, pi,
Codex, opencode, Copilot, Gemini, Crush, and Vibe, and also agy;
[Hint kinds](#hint-kinds) lists the forms. <kbd>Shift</kbd> + hint, or Paste from a List on the
phone, types the whole command at the prompt. It is on by default. To
turn it off:

```lua
fingers.setup{
  binary = fingers_dir .. "/bin/rex-fingers",
  disabled_patterns = { "resume" },
}
```

`disabled_patterns` takes any name `rex-fingers patterns` lists.

To hint only resume commands, with a key of their own, add after
`setup`:

```lua
rex.bind("alt+r", "rex_fingers", { patterns = "resume" })
```

To have that key reopen the session in a new pane beside this one, give
it an action that runs the match with `rex split`:

```lua
rex.bind("alt+r", "rex_fingers", {
  patterns = "resume",
  main_action = [[rex split -s "$REX_SESSION" -b "$REX_BLOCK" --cwd "$PWD" -- sh -c "$(cat)"]],
})
```

Keep an action that runs the match, such as this one, on a key limited
to `resume`. Do not set it as `alt_action` or `ctrl_action` in `setup`:
those act on every pattern, and a URL on screen can carry shell code,
which the action would then run. A resume match holds only letters,
digits, and `_ . - / ~ @`, so it cannot.

Check first that `rex keymap` shows nothing else on that key.

## Limits

- Hints cover the live screen. `follow_scroll = true` hints the rows a
  scrolled pane shows instead, at a cost: copy mode flashes, the hints
  come half a second later, a copied image on the clipboard is lost, and
  the Rex server must run on the app's machine.
- In a scrolled pane, a key the plugin binds does not jump back to the
  bottom. Scroll down, or type a key that is not a hint.
- Output a program prints while hints show stays on screen, and rows that
  scroll off keep their hint letters. `overlay = "float"` never writes to
  the pane, but hides its top two rows.
- No multi-select and no jump mode: Rex cannot move a pane's cursor from
  outside.
- A pane of a Rex host works with nothing installed on the host: its
  own `rex` runs a script the plugin sends with each run. What differs
  from a local pane:
  - A small box named `fingers` shows at the pane's top right corner
    during a run and for a second after the pick. It reads the keys.
  - Hints show after about 0.9 s on a host 200 ms away, and close by
    themselves after 8 s.
  - Close the hints with <kbd>Esc</kbd>; a second press of the trigger
    does nothing. Stay on the tab while they are up: the app has frozen
    when it loaded another session during a run.
  - `:open:` and `:reveal:` copy the path. The first letter of a
    two-letter hint changes nothing on screen.
  - `overlay = "float"` and `follow_scroll` do not apply.
    `host_follow_scroll = true` hints the page a pane is scrolled to; the
    selection shows for about a second.
  - `host_keys = "substitute"` and `host_keys = "mode"` are other ways to
    read the keys, each with its own cost;
    [docs/DESIGN.md](docs/DESIGN.md#a-pane-on-a-rex-host) has them.
  - The host needs `sh`, `stty`, `ps`, `sleep`, `tty`, and `hexdump`.
- On a pane running `ssh`, `mosh`, or `et`, the paths on screen are the
  other machine's: `:open:` and `:reveal:` copy a path instead. URLs
  open as usual.
- With the plugin in the config of a Rex server on another machine, set
  `copy_command` to reach your clipboard, such as `ssh laptop pbcopy`.
- In the Rex app for iPhone, hint letters go straight to the pane, past
  the plugin's key bindings. So [the phone's ways](#on-iphone) differ:
  - **Fingers: Copy by Hint** has the program read the letters from the
    pane's terminal itself. For that it pauses the programs of the pane
    while the hints are up, for 10 seconds at most, and wakes them at
    the pick. On a pane with a program it may not pause, such as `sudo`,
    it wakes the rest and draws nothing; use the list. On a pane of a Rex host it shows the list
    instead.
  - The list actions, `rex_fingers_list`, `rex_fingers_list_shift`, and
    `rex_fingers_list_ctrl`, pause nothing and work from any app.
    `rex do rex_fingers_list` starts one on every connected app. A pick
    is copied first, whatever the action, as with a hint.
  - `rex-fingers show` typed at a prompt takes the flags
    `rex-fingers show --help` lists, not the options of `setup`.

## Troubleshooting

| Symptom | Do |
| --- | --- |
| `go: command not found`, when you build from source | `brew install go`, then run the `go build` line again. |
| Nothing happens on the key. | `rex config check`, then `rex keymap \| grep rex_fingers`. |
| Every run is slow. | Set `binary`. The first run after an install is slow once while macOS checks the program. |
| An action or `copy_command` says `command not found`. | Actions get the Rex server's `PATH`, `/usr/bin:/bin:/usr/sbin:/sbin` on a Mac, plus the folder of `rex`. Name any other program by its absolute path, or start it through `rex split` or `rex run`, which use your login shell's `PATH`. |
| Hint letters stayed in the pane. | Press the key again, then <kbd>Esc</kbd>, or run `rex do rex_fingers_cancel`. A config reload while hints were up causes this. |
| `flag provided but not defined`, or `speaks protocol ... build it again` in `rex server logs` | The program is older than the plugin. Run the install again, or the `go build` line for a clone, and check that `binary` names `bin/rex-fingers` in the plugin's folder. |
| A Lua error the config check misses. | `rex server logs` shows it. |

## License

MIT. [AGENTS.md](AGENTS.md) maps the code for contributors and agents.
