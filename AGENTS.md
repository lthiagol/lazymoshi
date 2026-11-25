# lazymoshi — agent guide

A Bubble Tea v2 TUI (`charm.land/bubbletea/v2`) for `moshi-hook` (Go). Architecture: [DESIGN.md](DESIGN.md). Sketches: [docs/sketches.md](docs/sketches.md).

## Commands

```bash
make build      # bin/lazymoshi
make test-fast  # unit tests, no -race; PKG=./internal/gui/... narrows it
make fmt        # gofmt
make ci         # the gate: gofmt check, go vet, go test -race, build
```

`make ci` passing is "done".

## Map

| Path | What |
|---|---|
| `cmd/lazymoshi/` | `main.go`, flags |
| `internal/moshi/` | runner, CLI client, parsers; `moshitest/` = fake runner for tests |
| `internal/gui/` | Bubble Tea model, panels, keys, render; `task/` = write-task queue; `style/` = theme |
| `testdata/fixtures/` | real `moshi-hook` outputs captured on this host (read-only inputs for parser tests) |
| `work/STATE.md` | unit plan and status |

## Hard rules

1. **This machine runs a real, paired `moshi-hook` daemon.** Never run a moshi write: `install`, `uninstall`, `set <key> <value>`, `update`, `service install|restart|uninstall`, `e2ee enable|disable|rotate`, `host *` except `host list`, `pair`, `unpair`, `doctor -y`, `notify`, `ask`, `job`, `usage --sync`, `servers kill`, and never `brew services` writes or `systemctl` writes. Read-only commands (`status --json`, `doctor --json`, `probe --json`, `set` with no args, `usage`, `cwd-list`, `logs -n N`, `e2ee status`, `host list`, `version`) are fine.
2. **Never run the TUI against the real runner** in tests or harnesses. Tests use `moshitest` fake runner + fixtures.
3. **Git.** Builders and reviewers never commit or stage. Conventional, imperative commit subjects.
4. **Bubble Tea.** State changes only in `Update`; no `program.Send`; no raw goroutines in handlers; every moshi write is a task through the task queue. Call a mutating method before the return (`cmd := m.f(); return m, cmd`), never `return m, m.f()`.
5. **Tests ship with the change.** GUI behaviour is asserted on `View()` output (teatest or direct `Update`/`View` calls).
6. **Scope.** One unit per change set; no drive-by refactors.
7. **Reference project.** `~/coding/lazybrew` is the same author's TUI on the same stack; read it freely for patterns (layout, panels, task manager, teatest flows). Never edit it.
