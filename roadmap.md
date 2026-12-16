# Roadmap

## Todo

### Medium priority

- Handle GPU hotplug or failure at the architecture level. The device list can change while the daemon runs.

### Low priority

- AMD support through a sysfs hwmon backend.
- Integration test script.

## Completed

- NVML integration. The daemon reads temperatures and sets fan speeds directly.
- Multi-GPU support with independent per-GPU state.
- Graceful shutdown. The daemon returns fan control to the driver on exit.
- Configuration reload on `SIGHUP` and the `--config` flag.
- Config validation before any NVML call. A config error exits with code 78.
- Unit tests for the fan curves and config loading.
- Makefile, systemd unit, example config, and packaging docs.
- Nix flake with a package, overlay, NixOS module, and development shell.
- GitHub Actions CI.
- Add the LICENSE file (MIT).
- Write the README.
- Clean up the documentation.

## Deferred

- TUI dashboard. nvfd has one, and it is not needed for a headless daemon.
- Windows support. The NVML bindings exist, but the project is Linux-first.
