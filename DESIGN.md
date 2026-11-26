# lazymoshi design

A keyboard-driven TUI for `moshi-hook`: host/daemon state, doctor, agent hooks, settings, usage and sessions. Every read and write goes through the `moshi-hook` CLI (or `brew services` for the daemon restart); lazymoshi never edits moshi's own files. Look and feel: lazybrew (`~/coding/lazybrew`), layout A in [docs/sketches.md](docs/sketches.md).

**Stack:** Go 1.26+, `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/bubbles/v2` (same versions as lazybrew's go.mod). Module: `github.com/lthiagol/lazymoshi`.

## Packages

```
cmd/lazymoshi/main.go        flags: --bin (default "moshi-hook"), --version
internal/moshi/              domain: no imports of internal/gui
  runner.go                  Runner interface + exec implementation
  client.go                  Client: typed reads and writes over a Runner
  types.go                   Status, Hook, Doctor, Probe, Setting, UsageSnapshot, CwdEntry, E2EE, HostKey
  parse_*.go                 one parser per command, tested against testdata/fixtures
  moshitest/                 FakeRunner: canned outputs keyed by args, records calls
internal/gui/                Bubble Tea model, layout, panels, detail tabs, keys, help
  style/                     palette (Catppuccin Mocha, as lazybrew), borders, icons
  task/                      write-task queue (one write at a time, max 10 queued)
```

## Runner

```go
type Runner interface {
    Run(ctx context.Context, args ...string) (Result, error)          // Result{Stdout, Stderr []byte; ExitCode int}
    Stream(ctx context.Context, args ...string) (io.ReadCloser, error) // stdout lines until ctx cancel (logs -f, long writes)
}
```

`ExecRunner{Bin string}` runs `Bin args...`; a separate `ExecRunner{Bin: "brew"}` is used for `brew services`. A non-zero exit is not a Go error: callers inspect `ExitCode`. Every call takes a timeout (reads 15s; writes 5m).

## Reads (client)

| Method | Command | Notes |
|---|---|---|
| `Status()` | `status --json` | includes `hooks[]` (target, status, path, missing[], command) |
| `Doctor()` | `doctor --json` | features[], checks[] (group, subject, status, detail, fix id), fixes[] (id, text) |
| `Probe()` | `probe --json` | installed, running, gateway, version |
| `Settings()` | `set` | text table: `key  value  description`, last line `config: <path>`; parse by the two-or-more-space column gaps |
| `Usage()` | `usage` | JSON array of snapshots (agent, accountLabel, windows[label, usedPercentage, resetsAt]) |
| `CwdList(n)` | `cwd-list --json --limit n` | cwd, sources[], lastUsed (unix seconds) |
| `E2EE()` | `e2ee status` | `e2ee: off` / `e2ee: on` + key lines |
| `HostKeys()` | `host list` | `No host pairings.` = empty |
| `Version()` | `version` | `moshi-hook X.Y.Z` |
| `Logs(n)` | `logs -n n` | first stdout/stderr line `# <path>` is a header, not a log line |
| `DaemonManager()` | `brew services info moshi-hook --json`, then `moshi-hook service status` | → `brew` when brew reports it registered, `moshi` when `service status` exits 0, else `none` |
| `ServiceInfo()` | `brew services info moshi-hook --json`, then `moshi-hook service status` | brew registered and loaded → `label: value` lines (status, pid, unit, file, log, command; empty fields skipped); else the trimmed output of `service status`, whatever its exit code |

Hook status values seen: `stale`, `not_found`; anything else that is not those is treated as installed/ok (expect `ok`/`installed`). Doctor statuses: `ok`, `warn`, `fail`.

## Writes (all through the task queue, all followed by a refresh of Status + Doctor + Probe)

| Action | Command | Confirm? |
|---|---|---|
| install hook | `install --target X` (`--local` for project scope, run in the TUI's cwd) | global: no · local: yes |
| uninstall hook | `uninstall --target X [--local]` | yes |
| change setting | `set <key> <value>` | no |
| update | `update` / `update --version vX` | yes |
| restart daemon | brew: `brew services restart moshi-hook`; moshi: `service restart`; none: show hint | yes |
| install service | `service install` (Service tab, only when manager is none) | yes |
| uninstall service | `service uninstall` (Service tab, only when manager is moshi) | yes |
| doctor fix N | fix text starting `moshi-hook ` → run those args; fix text mentioning "restart" + "daemon" → restart daemon; otherwise not runnable (shown as a hint) | no |
| doctor fix all | `doctor -y` | yes |
| e2ee | `e2ee enable` / `disable` / `rotate` | yes |
| ssh key revoke | `host revoke <id>` | yes |
| pair / unpair | `pair --token <t>` / `unpair` | unpair: yes |
| usage sync | `usage --sync` | no |
| open session | `moshi <dir>` via `tea.ExecProcess` (suspends the TUI) | no |
| edit agent file | `$VISUAL` / `$EDITOR` / `vi` on the hook's path via `tea.ExecProcess` | no |

## Layout

```
header: ◆ lazymoshi  <host> · moshi-hook <ver> · paired|unpaired          <alerts: version drift, N agents stale>
left column (≈38% width, min 34 cols)    right column
  1 Host                                   detail pane: "<Panel> › <item>" title, tabs row, body
  2 Doctor                                 Log pane (≈7 rows): commands run, ✔/✗/spinner
  3 Agents
  4 Settings
  5 Usage
  6 Sessions
footer: panel keys │ global keys
```

- Panels are bordered boxes; the title sits in the top border (`─ 3 Agents ── 3 of 20 ─`), count right-aligned. The focused panel's border uses the accent (Mauve); the others Surface2. The focused panel gets the spare height; the others keep a minimum (title + 1–3 rows).
- The detail pane follows the selected row of the focused panel. Tabs are switched with `←` / `→` (also `h` / `l`, `[` / `]`).
- Doctor's count (its border) shows only non-zero counts, `2✗ 3⚠`, `2✗`, or `3⚠`; a clean doctor (no feature fails or warns) shows one green `✓`.
- Status icons: `✓` ok (Green), `⚠` warn (Yellow), `✗` fail/stale (Red), `·` not installed (Overlay0), `●` running.

## Panels

| # | Panel | Rows | Detail tabs |
|---|---|---|---|
| 1 | Host | daemon (running + running version), installed version, pairing, e2ee, auto-update | Status · Update · Service · E2EE · SSH keys · Logs |
| 2 | Doctor | one row per feature (status icon + name) | Checks (grouped) · Features · Checklist (static "check these yourself" list) |
| 3 | Agents | installed agents (status ≠ `not_found`), newest used first by cwd-list, each with the age of its last session (`—` for none; agents with no session sort last and are dimmed; before cwd-list lands, status order and no ages); `a` toggles all targets | Overview (status, path, scope, missing list) · Config file (read-only, lines containing `moshi` highlighted, secret-looking values and bearer tokens masked as `••••••`; a file with `Auto-generated by moshi-hook` in its first 5 lines gets a dim "generated by moshi-hook · edits are lost on reinstall" note on the line under the header, and `e` on any Agents tab asks before opening it) · Sessions (cwd-list rows whose sources include the agent) · Settings (read-only: the host-wide settings that affect the agent, under a dim "host-wide · applies to all agents" line; `inline-visuals` only for claude and codex) |
| 4 | Settings | key + value | description, default/current value, inline editor |
| 5 | Usage | one row per account: agent, label, worst window % | windows with bars and reset times |
| 6 | Sessions | cwd-list rows (dir, sources, age) | dir, sources, last used; enter opens `moshi <dir>` |

Version drift: `probe.version` / doctor gateway check vs `version` — shown in the header and on the Host daemon row.

## Keys

Global: `↑↓`/`jk` move · `ctrl+d`/`ctrl+u` (half page), `ctrl+e`/`ctrl+y` (line) scroll the detail pane · `tab`/`shift+tab` next/prev panel · `1`–`6` jump · `←`/`→`, `h`/`l`, `[` `]` detail tabs · `/` filter the focused list · `R` refresh (also re-reads the Host Logs tail when that tab is shown and not following) · `?` help · `q`/`ctrl+c` quit · `esc` close modal/filter.

| Panel | Keys |
|---|---|
| Host | `U` update · `v` update to version · `r` restart daemon · on Service tab `i` install `u` uninstall · on E2EE tab `e` enable `d` disable `o` rotate · `p` pair · `P` unpair · on SSH keys tab `x` revoke · on Logs tab `f` follow on/off |
| Doctor | `f` run the selected feature's fixes · `F` `doctor -y` |
| Agents | `i` install/repair · `I` install `--local` · `u` uninstall · `e` edit config file (confirms first for a moshi-generated file) · `a` show all targets |
| Settings | `space` toggle on/off or cycle enum · `enter` edit value |
| Usage | `s` sync |
| Sessions | `enter` open in moshi |

The footer shows the focused panel's keys, then the global keys.

## Mouse

Cell-motion mouse (`View().MouseMode = tea.MouseModeCellMotion`), handled in `internal/gui/mouse.go`; hit-testing reuses the renderer's geometry (`panelHeights`, `panelStart`, `tabLayout`, `overlayOrigin`, `modalKeyLine`). Each action runs the same code path as its key.

- Left click on a panel focuses it; on a list row also selects that row. Left click on a detail tab name switches to it.
- Wheel over the focused panel moves its selection one row; over an unfocused panel or the Log pane it does nothing. Wheel over the detail pane scrolls it 3 lines.
- Confirm modals show `[ yes ]  [ no ]` (= `y` / `n`), input modals `[ ok ]  [ cancel ]` (= `enter` / `esc`). While a modal, the help overlay or a filter being typed is open, every other click and the wheel do nothing.
- A modal's buttons ignore clicks for 400 ms after it opens (stamped by `openDialog` with the model clock), so a double-click that opens a confirm cannot answer it unseen; keys are not delayed.
- The too-small screen ignores the mouse.

## Settings kinds

`on`/`off` values → bool (space toggles). `auto-update` → enum `auto|ask|off`. `proxy` → enum `env|system|off` plus free text. Everything else → text, edited in a one-line input; an empty submit cancels.

## Concurrency

- Reads are plain `tea.Cmd`s, fired in parallel on start and on `R`.
- Writes are `task.Task`s in a FIFO queue; one runs at a time; each logs a line in the Log pane (spinner → ✔/✗) and its last 3 output lines on failure.
- A batch of reads (start, `R`, the refresh after a write) logs one collapsed row `refresh · N reads`; a lone read logs its own row.
- `logs -f` uses `Runner.Stream`, read line by line through a `tea.Cmd` that re-arms itself; cancelled when leaving the tab.
