# Coming from tmux-fingers

Every tmux-fingers option has a place in rex-fingers. The defaults are the
same.

| tmux-fingers | rex-fingers | Note |
| --- | --- | --- |
| `@fingers-key` | `key` | A Rex key or sequence, such as `alt+f` or `ctrl+b>shift+f` |
| `@fingers-jump-key` | none | A pane's cursor cannot be moved from outside in Rex |
| `@fingers-pattern-N` | `extra` | A list instead of numbered options |
| `@fingers-main-action` | `main_action` | Same values: `:copy:`, `:paste:`, `:open:`, or a command. `:open:` also takes a relative path from the pane's directory. `:reveal:` is an addition: it shows a file in Finder |
| `@fingers-ctrl-action` | `ctrl_action` | |
| `@fingers-shift-action` | `shift_action` | |
| `@fingers-alt-action` | `alt_action` | |
| `@fingers-hint-style` | `hint_style` | the same style words, or SGR numbers |
| `@fingers-highlight-style` | `highlight_style` | |
| `@fingers-backdrop-style` | `dim` | On or off; the dim attribute is the backdrop |
| `@fingers-selected-*-style` | none | No multi-select mode |
| `@fingers-hint-position` | `hint_position` | `left`, `right`, or `gutter` |
| `@fingers-keyboard-layout` | `keyboard_layout` | Same twenty names |
| `@fingers-show-copied-notification` | `flash` | A reverse-video flash of the pick instead of a message |
| `@fingers-enabled-builtin-patterns` | `patterns` | A list of names; empty means all |
| `@fingers-use-system-clipboard` | `copy_command` | Always on; set the command |
| `@fingers-enable-bindings` | `key = false` | |
| `#{@fingers-cli} start ... --patterns x` | `rex.bind(key, "rex_fingers", { patterns = "x" })` | Per-key arguments |

A tmux-fingers style carries over as it is, so its own default,
`fg=green,bold` hints over `fg=yellow` text, is:

```lua
hint_style = "fg=green,bold",
highlight_style = "fg=yellow",
```

The colors are theme palette slots: a hex color, which tmux accepts, is
refused here so the theme applies.
