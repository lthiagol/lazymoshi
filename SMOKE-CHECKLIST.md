# lazymoshi — manual smoke checklist

> **Run by a human, against a real paired host.** Agents do not run this list. Tests use the fake runner and fixtures (see `make ci`).
> **Requires:** a paired `moshi-hook` daemon you can afford to change. Items marked **(changes the host)** run a real write.
> **Order:** within each panel, read-only checks come first, then the writes. Check a write's confirm prompt with `n` before you answer `y`.

Build: `make build` → `bin/lazymoshi`.

---

## Start and quit

- [ ] `bin/lazymoshi --version` prints `lazymoshi <git describe>`
- [ ] Starts without error: header, six panel boxes, Log pane and footer fill the terminal
- [ ] Header shows host, `moshi-hook` version and pairing state
- [ ] `q` quits; the terminal is restored

## Navigation (read-only)

- [ ] `tab` / `shift+tab` cycle the panels; `1`–`6` jump to one
- [ ] `←` / `→` (also `h` / `l`, `[` / `]`) switch detail tabs and wrap at both ends
- [ ] `↑↓` and `j`/`k` move the selection; `ctrl+d/u` and `ctrl+e/y` scroll the detail pane
- [ ] `/` filters the focused list; `esc` clears the filter
- [ ] `R` refreshes every panel; the Log pane shows one `refresh · N reads` row
- [ ] `?` opens the help, which lists the focused panel's keys; `esc` closes it

## Host (read-only)

- [ ] Status: daemon, installed version, pairing, E2EE and auto-update rows match `moshi-hook probe --json`, `status --json`, `e2ee status` and `set`
- [ ] Update: installed and running versions match `moshi-hook version` (running comes from the doctor gateway check); a version drift shows `⚠`; auto-update matches `set`
- [ ] Service: manager and running state match `moshi-hook service status` (or `brew services info moshi-hook`)
- [ ] Service: the detail lines match `brew services info moshi-hook --json` (brew) or the `moshi-hook service status` text (otherwise); the hint line names only the keys that apply to the manager
- [ ] E2EE: policy matches `moshi-hook e2ee status`
- [ ] SSH keys: one line per key, matching `moshi-hook host list`
- [ ] Logs: the tail matches `moshi-hook logs -n 200`; `f` follows and new lines arrive; `f` again stops; leaving the tab stops following

## Host (changes the host)

- [ ] `U` update: the confirm asks about the latest release; `n` runs nothing; `y` runs `moshi-hook update` **(changes the host)**
- [ ] `v` update to version: asks for a version, then confirms; `n` at the confirm runs nothing **(changes the host)**
- [ ] `r` restart daemon: confirm asks first; `n` runs nothing; `y` restarts the daemon **(changes the host)**
- [ ] Service `i` install (only when the manager is none): confirm asks first; `n` runs nothing; `y` runs `moshi-hook service install` **(changes the host)**
- [ ] Service `u` uninstall (only when the manager is moshi-hook service): confirm asks first; `n` runs nothing; `y` runs `moshi-hook service uninstall` and the daemon stops **(changes the host)**
- [ ] `p` pair: asks for a token; the Log row shows `pair --token <token>` without the token **(changes the host)**
- [ ] `P` unpair: confirm asks first; `n` runs nothing; `y` unpairs **(changes the host)**
- [ ] E2EE `e` enable, `d` disable, `o` rotate: each confirm asks first; `n` runs nothing **(changes the host)** when `y`
- [ ] SSH keys `x` revoke: asks for a key id, then confirms; `n` runs nothing **(changes the host)** when `y`

## Doctor (read-only)

- [ ] Checks: grouped checks match `moshi-hook doctor --json`
- [ ] Features: one row per feature, with the status icon matching its checks
- [ ] Checklist: the static list of things to check by hand is shown

## Doctor (changes the host)

- [ ] `f` on a feature with a fix runs that fix **(changes the host)**
- [ ] `F` fix all: confirm names `doctor -y`; `n` runs nothing; `y` runs it **(changes the host)**

## Agents (read-only)

- [ ] The list shows installed targets; `a` shows all targets and `a` again hides the rest
- [ ] Overview: status, file path, scope and missing list match `moshi-hook status --json`
- [ ] Config file: lines written by moshi are highlighted; the file matches what is on disk
- [ ] Sessions: the rows are the cwd-list entries whose sources include the agent
- [ ] `e` opens the config file in `$VISUAL` / `$EDITOR`; quitting the editor returns to the TUI without a change

## Agents (changes the host)

- [ ] `i` install or repair the selected target **(changes the host)**
- [ ] `I` install into the working directory (project scope): confirm names the directory; `n` runs nothing; `y` writes into it **(changes the host)**
- [ ] `u` uninstall: confirm asks first; `n` runs nothing; `y` removes the hooks **(changes the host)**

## Settings (read-only)

- [ ] Rows match `moshi-hook set`; each row's value, kind, options (enums) and description are shown
- [ ] `enter` on a text setting opens the inline editor; `esc` cancels without a write

## Settings (changes the host)

- [ ] `space` toggles an on/off setting **(changes the host)**; toggle it back afterwards
- [ ] `enter` edits a text setting; submit a new value **(changes the host)**; restore the original value afterwards

## Usage (read-only)

- [ ] One row per account, with the agent, label and worst window; matches `moshi-hook usage`
- [ ] The detail pane shows each window with its bar and reset time

## Usage (changes the host)

- [ ] `s` sync runs `moshi-hook usage --sync` **(changes the host)**

## Sessions (read-only)

- [ ] Rows match `moshi-hook cwd-list --json --limit 20`: directory, sources and age
- [ ] The detail pane shows the selected directory, its sources and last-used time

## Sessions (changes the host)

- [ ] `enter` opens the directory in moshi: the TUI suspends, moshi runs, and the TUI resumes when moshi exits **(changes the host)**

---

## Result

| Field | Value |
|---|---|
| Date | |
| Tester | |
| lazymoshi version | (`bin/lazymoshi --version`) |
| moshi-hook version | (`moshi-hook version`) |
| Terminal / size | |
| OS | |

| | |
|---|---|
| **Pass / Fail** | |
| **Blocking issues** | |
| **Notes** | |
