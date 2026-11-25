# lazymoshi — sketches (draft)

## Decisions (2026-11-25)

- Layout A (lazybrew-style side panels + tabbed detail pane + log).
- Agents: one list panel (installed by default, `a` shows all targets); per-agent tabs in the detail pane.
- Agent config files: read-only view with moshi entries highlighted; `e` opens `$EDITOR`.
- v1 panels: Host, Doctor, Agents, Settings, Usage, Sessions (cwd-list); Host tabs include live logs tail, E2EE and SSH keys.

Data sources (all through the `moshi-hook` CLI; lazymoshi never edits moshi files directly):

| Panel    | Read                                                   | Write                                                  |
|----------|--------------------------------------------------------|--------------------------------------------------------|
| Host     | `status --json`, `probe --json`, `version`, `e2ee status`, `host list` | `update`, `service restart`, `e2ee enable/disable/rotate`, `pair`/`unpair` |
| Doctor   | `doctor --json`                                        | each fix's command, or `doctor -y`                     |
| Agents   | `status --json` → `hooks[]` (target, status, path, missing) | `install/uninstall --target X [--local]`          |
| Settings | `set` (text, parsed) + `~/.config/moshi/config.toml`   | `set <key> <value>`                                    |
| Usage    | `usage` (JSON)                                         | `usage --sync`                                         |
| Sessions | `cwd-list --json`                                      | `moshi <dir>` (open/attach tmux)                       |
| Log      | `logs -n`, `logs -f`                                   | —                                                      |

## A. lazygit/lazybrew style (recommended)

Main view: an agent is selected

```
 ◆ lazymoshi  devbox · moshi-hook 0.4.65 · paired           ⚠ daemon runs 0.4.64 · 3 agents stale
╭─ 1 Host ───────────────────────╮╭─ Agents › claude ──────────────────────────────────────────╮
│▸ daemon    ● running  0.4.64 ⚠ ││ Overview   Hooks   Config file   Sessions                  │
│  installed   0.4.65            ││ ━━━━━━━━                                                   │
│  pairing   ✓ devbox            ││ Status     ✗ stale                                         │
│  e2ee        off               ││ File       ~/.claude/settings.json                         │
│  auto-update auto              ││ Scope      global  · local install in cwd: none            │
╰────────────────────────────────╯│                                                            │
╭─ 2 Doctor ─────────── 2✗ 3⚠ ───╮│ Out of date                                                │
│▸ ✗ Agent inbox & alerts        ││   ✗ Notification         ✗ PermissionRequest               │
│  ✗ Chat View                   ││   ✗ PreToolUse           ✗ PostToolUse                     │
│  ⚠ Workspaces & Jump To        ││   ✗ SessionStart         ✗ SessionEnd                      │
│  ✓ Session picker              ││   ✗ Stop                 ✗ UserPromptSubmit                │
│  ⚠ Diff viewer                 ││   ✗ claude plugin (prompt suggestions)                     │
│  ⚠ Browser & Simulator         ││                                                            │
│  ✓ Usage                       ││ ⚠ restart running claude sessions after installing         │
╰────────────────────────────────╯╰────────────────────────────────────────────────────────────╯
╭─ 3 Agents ─────────── 3 of 20 ─╮╭─ Log ──────────────────────────────────────────────────────╮
│▸ ✗ claude            stale     ││ ✔ moshi-hook status --json                                 │
│  ✗ opencode          stale     ││ ✔ moshi-hook doctor --json                                 │
│  ✗ cursor            stale     ││ ⠋ moshi-hook install --target claude                       │
│    a: show 17 not installed    ││                                                            │
╰────────────────────────────────╯╰────────────────────────────────────────────────────────────╯
╭─ 4 Settings ─────────────── 22 ╮
│▸ auto-update          auto     │
│  mute-push            off      │
│  usage-collection     on       │
╰────────────────────────────────╯
╭─ 5 Usage ──────────────────── 1╮
│▸ claude Max   5h ░░░ 0%  7d 13%│
╰────────────────────────────────╯
 i install · u uninstall · e edit · L local │ ←↑↓→ move · tab next · 1-5 jump · / filter · R refresh · q quit · ? more
```

Agents › Config file tab (read-only view; `e` opens $EDITOR, moshi-written entries highlighted)

```
╭─ Agents › claude ──────────────────────────────────────────╮
│ Overview   Hooks   Config file   Sessions                  │
│                    ━━━━━━━━━━━                             │
│ ~/.claude/settings.json                     12 moshi lines │
│   "hooks": {                                               │
│ ▌   "PreToolUse": [{ "hooks": [{ "type": "command",        │
│ ▌       "command": "moshi-hook claude pre-tool-use" }] }], │
│     "Stop": [ ... ]                                        │
│                                                            │
│ e edit in $EDITOR · i reinstall (rewrites ▌ lines)         │
╰────────────────────────────────────────────────────────────╯
```

Doctor selected

```
╭─ Doctor › Agent inbox & alerts ────────────────────────────╮
│ Checks   Features   Manual checklist                       │
│ ━━━━━━                                                     │
│  Host          ✓ daemon     running                        │
│                ⚠ gateway    runs 0.4.64, 0.4.65 installed  │
│  Multiplexers  ✓ herdr      0.9.5                          │
│  Agents        ✗ claude     hooks out of date              │
│                ✗ opencode   hooks out of date              │
│                ✗ cursor     hooks out of date              │
│  Account       ✓ pairing    paired as devbox               │
│                                                            │
│ Fixes                                                      │
│ ▸ [1] restart the daemon                                   │
│   [2] moshi-hook install --target claude                   │
│ f run selected fix · F fix all (doctor -y)                 │
╰────────────────────────────────────────────────────────────╯
```

Settings selected (edit through `moshi-hook set`)

```
╭─ Settings › scan-ports ────────────────────────────────────╮
│ Value     all                                              │
│ Default   all                                              │
│ About     HTTP-probe only these loopback ports             │
│           (all by default; none disables)                  │
│                                                            │
│ ╭ new value ─────────────────────────────────────────────╮ │
│ │ 3000,5173,8000-8010█                                   │ │
│ ╰────────────────────────────────────────────────────────╯ │
│ enter apply · esc cancel     → moshi-hook set scan-ports … │
╰────────────────────────────────────────────────────────────╯
 on/off settings toggle with space; enum settings cycle with space
```

Host selected (tabs: Status · Update · Service · E2EE · SSH keys · Logs)

```
╭─ Host › Update ────────────────────────────────────────────╮
│ Installed   0.4.65                                         │
│ Running     0.4.64   ⚠ restart needed                      │
│ Latest      0.4.65   (auto-update: auto)                   │
│                                                            │
│ U update now · r restart daemon · v pick version           │
╰────────────────────────────────────────────────────────────╯
```

## B. Conventional tabbed TUI (alternative)

```
 lazymoshi · devbox · 0.4.65                         ● daemon   ⚠ 3 issues
 Overview │ Doctor │ Agents │ Settings │ Usage │ Logs
 ─────────────────────────────────────────────────────────────────────────
  AGENT       STATUS   SCOPE    FILE                              MISSING
▸ claude      ✗ stale  global   ~/.claude/settings.json           9
  opencode    ✗ stale  global   ~/.config/opencode/plugins/…      1
  cursor      ✗ stale  global   ~/.cursor/hooks.json              10
  codex       · none   —        —                                 —
 ─────────────────────────────────────────────────────────────────────────
 enter details · i install · u uninstall · e edit · tab next tab · q quit
```

Simpler to build and read, but you see one area at a time, so you lose the
"daemon is stale + 3 agents broken" overview that A gives at a glance.
