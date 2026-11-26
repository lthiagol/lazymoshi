# lazymoshi

A terminal UI for [`moshi-hook`](https://getmoshi.app): daemon, doctor, agent hooks, settings, usage and sessions in one screen.

![Host](docs/screenshots/host.png)

## Install

```bash
brew tap lthiagol/tap
brew trust lthiagol/tap   # Homebrew 7+
brew install lazymoshi
```

Or from source (Go 1.26+):

```bash
go install github.com/lthiagol/lazymoshi/cmd/lazymoshi@latest
```

Needs `moshi-hook` on `PATH` (or `--bin /path/to/moshi-hook`).

## Use

```bash
lazymoshi
```

`1`–`6` or `tab` switch panels, `←→` switch tabs, `/` filters, `?` shows every key. The mouse works too.

Every change runs through the `moshi-hook` CLI, and anything that changes the host asks first.

## Screenshots

| Doctor | Agents |
|---|---|
| ![Doctor](docs/screenshots/doctor.png) | ![Agents](docs/screenshots/agents.png) |
| **Settings** | **Usage** |
| ![Settings](docs/screenshots/settings.png) | ![Usage](docs/screenshots/usage.png) |

## License

MIT
