# Configuring rex-fingers

A walkthrough from a fresh Rex config to a tuned setup. Each step ends with
a check, so you know it worked before moving on. The whole thing takes
about ten minutes.

## Quick reference

| You want | Set in `setup` |
| --- | --- |
| A different key | `key = "alt+g"`. Any Rex key or sequence works, such as tmux-fingers' `"ctrl+b>shift+f"`. |
| Another key for every pane, or none | `window_key = "alt+g"`, or `false` |
| No key from the plugin | `key = false`, then `rex.bind("alt+f", "rex_fingers")` in your own bindings |
| Hints in a floating pane that never writes to your pane | `overlay = "float"`. It hides two rows. |
| Hints on the rows the focused pane is scrolled to | `follow_scroll = true`, with `overlay = "pane"`. The cost: copy mode flashes, the clipboard is saved and restored as text, and the server must run on the app's machine. |
| The same on a pane of a Rex host | `host_follow_scroll = true`. The cost: the selection shows over the page for about a second, the hints come about 1.4 s later, and the app must allow remote control. |
| The small pane only for a second at each end of a run on a Rex host | `host_keys = "substitute"`. A trial: Rex for Mac snapshot 2107 ended itself on a key press with it. |
| No small pane at all during a run on a Rex host | `host_keys = "mode"`. The cost: the app shows a panel that lists every key of the mode. Reload from the app after you set it, with `client.config.reload`; the app must allow remote control. |
| Other hint letters | `keyboard_layout = "colemak-homerow"`, from `rex-fingers layouts`; or `alphabet = "asdfghjkl"`, which wins over the layout |
| Hint on the other end of a match | `hint_position = "right"` or `"gutter"` |
| Other colors | `hint_style` and `highlight_style`, such as `"fg=black,bg=brightmagenta,bold"`. Colors are theme palette slots; hex is refused, so the theme applies. |
| No dimming, or a flash on a pick | `dim = false`; `flash = true` |
| Other actions per modifier | `main_action`, `shift_action`, `ctrl_action`, `alt_action`: `:copy:`, `:paste:`, `:open:`, `:reveal:`, `""`, or a shell command that reads the match on stdin |
| A path shown in Finder, not opened | `ctrl_action = ":reveal:"` |
| Fewer or more patterns | `patterns = { "path", "url" }`; `disabled_patterns = { "resume" }`; `extra = { [[\bISSUE-\d+\b]] }`; names from `rex-fingers patterns` |
| One key for one job | `rex.bind("alt+u", "rex_fingers", { patterns = "url,markdown-url" })`, with `key = false` for the plain one if wanted |
| A remote Rex server | `copy_command = "ssh my-laptop pbcopy"` |

Layouts leave out `c`, `i`, `m`, `q`, and `n`, as tmux-fingers does. A
tmux-fingers user finds every option mapped in
[TMUX-FINGERS.md](TMUX-FINGERS.md).

## 1. Get the program and the plugin

On a Mac, the install script fetches both next to your config, from one
release, so they always match. Run it in a Rex pane, where `rex` is on
the `PATH`:

```sh
sh -c 'script=$(curl -fsSL https://raw.githubusercontent.com/xeind/rex-fingers/main/scripts/install.sh) && sh -c "$script"'
```

If it ends with an error, stop there: it has changed nothing. Otherwise
run:

```sh
~/.config/rex/plugins/rex-fingers/bin/rex-fingers version
```

Check: it prints the release's tag, such as `v0.5.0`. To
update, run the script again. On Linux, or to build the program
yourself, see [Build from source](../README.md#build-from-source).

## 2. Load the plugin

Add to your Rex config, the file `rex config check` prints after
`path:`. That is `~/.config/rex/init.lua` unless you set
`XDG_CONFIG_HOME` or `REX_CONFIG`:

```lua
local fingers_dir = os.getenv("HOME") .. "/.config/rex/plugins/rex-fingers"
local fingers = dofile(fingers_dir .. "/lua/rex-fingers/init.lua")
fingers.setup{
  binary = fingers_dir .. "/bin/rex-fingers",
}
```

```sh
rex config check
rex config reload
rex keymap | grep rex_fingers
```

Check: the last command prints two lines: `alt+f` and `alt+shift+f`, each
with the file and line the binding came from.

## 3. Try it

Print something with a path and a URL, then press <kbd>Alt-f</kbd>:

```sh
echo "/usr/local/bin/rex https://example.com"
```

Check: the pane dims, `a` appears over the path and `s` over the URL. Press
`a`, then paste somewhere. You get the path.

If nothing appears, see [Troubleshooting](../README.md#troubleshooting).

## 4. Pick your key

The default is <kbd>Alt-f</kbd>. Any Rex key or sequence works, including
tmux-fingers' key on a Ctrl-b prefix:

```lua
fingers.setup{ binary = "...", key = "ctrl+b>shift+f" }
```

Or keep your bindings in one place: set `key = false` and bind it yourself.

```lua
fingers.setup{ binary = "...", key = false }
rex.bind("alt+f", "rex_fingers")
```

Check: `rex config reload`, then `rex keymap | grep rex_fingers` shows the
new key.

## 5. Pick your letters

Hints come from the keyboard layout, `qwerty` by default. If you type
Colemak or Dvorak, or want only the home row:

```lua
keyboard_layout = "colemak-homerow",
```

`~/.config/rex/plugins/rex-fingers/bin/rex-fingers layouts` prints every
layout with its letters. For a custom
set, `alphabet = "..."` wins over the layout.

Check: after reload, the hints use the new letters.

## 6. Pick your colors

The defaults are dark text on the theme's bright blue, with everything else
dimmed. Every color names a slot of the theme's palette, so the hints
follow whatever theme Rex is using.

| Want | `hint_style` | `highlight_style` |
| --- | --- | --- |
| bright blue, the default | `"fg=black,bg=brightblue,bold"` | `"fg=brightblue,bold"` |
| bright magenta | `"fg=black,bg=brightmagenta,bold"` | `"fg=brightmagenta,bold"` |
| yellow | `"fg=black,bg=yellow,bold"` | `"fg=yellow"` |
| tmux-fingers' green on yellow | `"fg=green,bold"` | `"fg=yellow"` |
| no color, reverse video | `"bold,reverse"` | `"bold,underscore"` |

The colors are `black`, `red`, `green`, `yellow`, `blue`, `magenta`,
`cyan`, `white`, each with `bright` in front too, `colour0` to
`colour255`, and `default`. The attributes are `bold`, `dim`, `italics`,
`underscore`, `blink`, and `reverse`. SGR numbers, such as
`"1;38;5;0;48;5;12"`, work too. Set `dim = false` to keep the pane at
full brightness.

Check: after reload, press the key and look.

## 7. Decide what the keys do

Four actions, one per modifier. The defaults are tmux-fingers':

```lua
main_action = ":copy:",    -- hint
shift_action = ":paste:",  -- Shift+hint
ctrl_action = ":open:",    -- Ctrl+hint
alt_action = "",           -- Alt+hint
```

Any of them can be a shell command instead. It gets the match on standard
input and runs in the pane's directory. `MODIFIER`, `HINT`, `REX_SESSION`,
and `REX_BLOCK` are in its environment, so `rex` in it acts on the pane's
session. Every pick is copied to the clipboard before the action runs.
The command gets the Rex server's `PATH`, which is
`/usr/bin:/bin:/usr/sbin:/sbin` on a Mac, not your shell's. Name any other
program, `copy_command` included, by its absolute path. `rex run` starts
its command with your login shell's `PATH`, so `nvim` needs no path there.

```lua
alt_action = "xargs -I{} '/path/to/rex' run -- nvim {}",
```

Put the path that `command -v rex` prints in place of `/path/to/rex`.

Check: Alt+hint on a path opens it in a new tab.

### Show a path in Finder

`:open:` opens a file with its default app. To see the file in its
folder instead:

```lua
ctrl_action = ":reveal:",
```

A URL still goes to the browser and a folder still opens. A file is
selected in Finder; on Linux its folder opens. A path that is gone opens
the nearest folder that exists. Both actions take a relative path from the
pane's directory, `~`, and a location such as `cli.go:12:3`. A pick that
opens nothing, such as a sha, says why in `rex server logs`.

Check: Ctrl+hint on a file in the pane's directory opens Finder with the
file selected.

## 8. Limit or extend the patterns

Every built-in pattern except `digit` is on by default. To keep only some:

```lua
patterns = { "path", "file-line", "url" },
```

To keep all but some:

```lua
disabled_patterns = { "resume", "color" },
```

To add your own, in Go regular expression syntax, with `(?<match>...)`
around the part to copy:

```lua
extra = { [[\bISSUE-\d+\b]], [[Error: (?<match>.+)]] },
```

Check: `rex config check` fails with the pattern's position if an
expression is invalid. Otherwise print a matching line and press the key.

## 9. One key per job

Bindings can pass arguments that override the setup for one run:

```lua
rex.bind("alt+u", "rex_fingers", { patterns = "url,markdown-url" })
rex.bind("alt+g", "rex_fingers", { patterns = "git-status,diff,sha" })
rex.bind("alt+o", "rex_fingers", { patterns = "file-line,path", main_action = "xargs -I{} '/path/to/rex' run -- nvim {}" })
rex.bind("alt+r", "rex_fingers", { patterns = "resume" })
```

The arguments are `patterns`, `main_action`, `shift_action`, `ctrl_action`,
`alt_action`, `copy_command`, `follow_scroll = "false"` to hint the live
screen on that key when the option is on, and `scope = "window"`. Window scope hints
every pane of the window. It draws in the panes and reads the hint keys
through key functions, with no Rex key mode.

Check: `rex actions | grep rex_fingers` lists them, and each key shows only
its own matches.

## 10. On a remote server

The clipboard command runs on the machine that runs the Rex server. When
that is not the machine you sit at, point `copy_command` back home:

```lua
copy_command = "ssh my-laptop pbcopy",
```

Check: a pick lands on your local clipboard.

## A complete example

```lua
local fingers_dir = os.getenv("HOME") .. "/.config/rex/plugins/rex-fingers"
local fingers = dofile(fingers_dir .. "/lua/rex-fingers/init.lua")
fingers.setup{
  binary = fingers_dir .. "/bin/rex-fingers",
  key = false,
  keyboard_layout = "qwerty-homerow",
  hint_style = "1;38;5;0;48;5;13",
  highlight_style = "1;38;5;13",
  alt_action = "xargs -I{} '/path/to/rex' run -- nvim {}",
  extra = { [[\bISSUE-\d+\b]] },
}
rex.bind("alt+f", "rex_fingers")
rex.bind("alt+u", "rex_fingers", { patterns = "url,markdown-url" })
```
