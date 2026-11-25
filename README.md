# lazymoshi

A terminal UI for `moshi-hook`: host and daemon state, doctor, agent hooks, settings, usage and sessions.

## Features

- **Host**: daemon and version, pairing, E2EE, SSH keys, live daemon log tail
- **Doctor**: each feature's checks, with its fixes run from the list
- **Agents**: installed agent hooks; install, repair, uninstall, edit the config file
- **Settings**: `moshi-hook` settings, toggled or edited in place
- **Usage**: per-account usage windows, with sync
- **Sessions**: recent directories; open one in moshi

## Install

**From source** (Go 1.26+)

```bash
go install github.com/lthiagol/lazymoshi/cmd/lazymoshi@latest
```

or

```bash
git clone https://github.com/lthiagol/lazymoshi
cd lazymoshi
make build   # bin/lazymoshi, stamped with the git version
```

`go install` does not stamp the version, so `lazymoshi --version` prints `dev` there.

## Usage

```bash
lazymoshi
lazymoshi --bin /path/to/moshi-hook
lazymoshi --version
```

Press `?` for every key.

## Keys

Global:

| Key | Action |
|---|---|
| `↑↓` / `jk` | move the selection |
| `tab` / `shift+tab` | next / previous panel |
| `1`–`6` | jump to a panel |
| `[` `]` | previous / next detail tab |
| `ctrl+d/u` · `ctrl+e/y` | scroll the detail pane by half a page · by a line |
| `/` | filter the focused list |
| `R` | refresh |
| `?` | help |
| `esc` | close a dialog, the help or the filter |
| `q` / `ctrl+c` | quit |

Panels:

| Panel | Keys |
|---|---|
| Host (every tab) | `r` restart daemon · `p` pair · `P` unpair |
| Host › Update | `U` update · `v` update to a version |
| Host › E2EE | `e` enable · `d` disable · `o` rotate keys |
| Host › SSH keys | `x` revoke |
| Host › Logs | `f` follow on/off |
| Doctor | `f` run the selected feature's fixes · `F` run `doctor -y` |
| Agents | `i` install or repair · `I` install into the working directory · `u` uninstall · `e` edit config file · `a` show all targets |
| Settings | `space` toggle or cycle · `enter` edit |
| Usage | `s` sync |
| Sessions | `enter` open in moshi |

## Requirements

- `moshi-hook` installed and on `PATH`, or pass its path with `--bin`
- Homebrew only if the daemon runs under `brew services`: restart then runs `brew services restart moshi-hook`

## Safety

Every change goes through the `moshi-hook` CLI; lazymoshi does not edit moshi's own files. Destructive actions ask first: update, daemon restart, `doctor -y`, uninstall, local install, unpair, E2EE enable/disable/rotate, and host revoke.
