# lazymoshi — agent guide

Bubble Tea v2 TUI for `moshi-hook`. Intent and invariants: [DESIGN.md](DESIGN.md). Units: [work/STATE.md](work/STATE.md).

`make help` lists targets; `make ci` passing is "done". Tests in `make ci` enforce the Bubble Tea, write-queue, fake-runner and doc-reference rules.

## Rules

1. This machine runs a real, paired `moshi-hook` daemon: run only read-only moshi commands. `scripts/guard-bash.sh` blocks the writes it knows; that list is not exhaustive.
2. Builders and reviewers never commit or stage. Commit subjects: conventional, imperative.
3. Tests ship with the change; assert GUI behaviour on `View()` output. `testdata/fixtures/` are captured real outputs: add, don't edit.
4. One unit per change set; no drive-by refactors.
5. Same-stack reference: `~/coding/lazybrew` (read freely, never edit).
