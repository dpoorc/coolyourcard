# CoolYourCard

CoolYourCard is a Go daemon that controls NVIDIA GPU fan speeds. It uses a stair-step fan curve with hysteresis instead of linear interpolation. The fan holds a constant speed until the temperature crosses a threshold by a configurable margin. This keeps the fan pitch constant, and the ear filters out constant noise more easily than a continuously changing fan.

The daemon talks to the GPU through the NVIDIA Management Library (NVML) directly. It works on X11, Wayland, and headless systems. It does not need `nvidia-settings` or an X server.

## Features

- Stair-step curve with hysteresis, or a linear curve.
- Multi-GPU support.
- Per-GPU state, applied only when the speed changes.
- Live configuration reload on `SIGHUP`.
- Clean shutdown. The daemon returns fan control to the driver.
- Signal handling for `SIGTERM`, `SIGINT`, `SIGQUIT`, `SIGTSTP`, and `SIGPWR`.
- Systemd unit, Makefile, and Nix flake.

## Requirements

- Linux.
- NVIDIA GPU with the proprietary driver.
- `libnvidia-ml.so` on the library path.
- Root access. Fan control needs elevated privileges.

## Build

```bash
make build
```

Or directly:

```bash
go build -o coolyourcard src/main.go
```

## Configure

The daemon reads a TOML file. The default path is `/etc/coolyourcard.conf`. See [`coolyourcard.conf.example`](coolyourcard.conf.example) for all keys and their defaults.

An explicit `--config` path must exist. The default path is optional. The daemon uses built-in defaults when the default path is missing.

## Run

```bash
sudo ./coolyourcard --config /etc/coolyourcard.conf
```

## Install

With the Makefile:

```bash
sudo make install
sudo systemctl daemon-reload
sudo systemctl enable --now coolyourcard
```

With Nix, see [docs/architecture/nix.md](docs/architecture/nix.md).

## Documentation

| Topic | Doc |
|---|---|
| Architecture | [docs/architecture/overview.md](docs/architecture/overview.md) |
| Setup and configuration | [docs/architecture/setup.md](docs/architecture/setup.md) |
| Packaging | [docs/architecture/packaging.md](docs/architecture/packaging.md) |
| Nix | [docs/architecture/nix.md](docs/architecture/nix.md) |
| GPU fan control landscape | [docs/research/2026-08-02-gpu-fan-control-landscape.md](docs/research/2026-08-02-gpu-fan-control-landscape.md) |
| Roadmap | [roadmap.md](roadmap.md) |

## License

MIT. See [LICENSE](LICENSE).
