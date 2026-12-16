# Architecture overview

## Purpose

Control GPU fan speeds using a stair-step fan curve with hysteresis. Replace the default GPU fan behavior that uses linear interpolation or a fixed BIOS curve.

The stair-step approach holds the fan at a constant speed until the temperature crosses the next threshold by a configurable margin (the hysteresis threshold). This gives a constant fan pitch that changes infrequently. The linear approach changes fan speed continuously with temperature.

## How it works

1. The daemon initializes NVML and enumerates all GPUs.
2. On each cycle, it reads the current temperature from each GPU.
3. It calculates the target fan speed using the selected function (step or linear).
4. It applies the fan speed to each fan of each GPU.
5. It waits for the configured interval before the next cycle.

The daemon handles termination signals (SIGTERM, SIGINT, SIGQUIT, SIGTSTP, SIGPWR) and SIGHUP. On shutdown, it returns fan control to the GPU driver. On SIGHUP, it reloads the configuration.

## File inventory

| File | Purpose |
|---|---|
| `src/main.go` | Single source file. Contains config, fan curve functions, NVML integration, signal handling, and the main loop. |
| `src/main_test.go` | Unit tests for the fan curves and config loading. |
| `go.mod`, `go.sum` | Go module definition and checksums. |
| `Makefile` | Build, vet, clean, install, and uninstall targets. |
| `coolyourcard.service` | Systemd unit. |
| `coolyourcard.conf.example` | Example TOML configuration. |
| `flake.nix`, `flake.lock` | Nix flake and lock file. |
| `nix/package.nix` | Nix package. |
| `nix/module.nix` | NixOS module. |
| `.github/workflows/ci.yml` | CI workflow. |

## Dependencies

- `github.com/pelletier/go-toml` - TOML config file parsing
- `github.com/NVIDIA/go-nvml` - Official NVIDIA Go bindings for NVML

Runtime requirements:

- NVIDIA GPU with the proprietary NVIDIA driver installed
- `libnvidia-ml.so` available on the library path (part of the standard NVIDIA driver package)
- Root access (fan control requires elevated privileges)

## Architecture decisions

**NVML over nvidia-smi/nvidia-settings.** The daemon uses the NVIDIA Management Library (NVML) directly through the official Go bindings (`github.com/NVIDIA/go-nvml`). This removes the dependency on `nvidia-settings`, an X server, and the stdin pipe from `nvidia-smi`.

**Multi-GPU by default.** The daemon enumerates all devices at startup via `nvml.DeviceGetCount()` and stores handles in a slice. Each GPU has independent state (current speed, last applied speed) indexed by the same position in parallel slices.

**Graceful shutdown.** A deferred function restores all fans to driver-controlled auto mode via `nvml.DeviceSetDefaultFanSpeed_v2()` before the process exits. Go runs deferred functions before unwinding on panic, so fan control is restored regardless of how the program exits.

**GPU failure tolerance.** If a temperature query or fan control call fails for one GPU, the daemon logs a warning and continues with the remaining GPUs. The device list is built at startup; hotplug support would require a reload mechanism.

**Live config reload.** On SIGHUP, the daemon re-reads the configuration file without restarting. This updates curve parameters and the active function (step/linear). The fan state arrays (current speed per GPU) are preserved, so the transition is smooth with no abrupt speed changes.

**Fail-closed configuration.** The daemon reads and validates the configuration before it initializes NVML. Invalid values stop the daemon with exit code 78 before it takes fan control. An invalid value is an unordered temperature bound, an out-of-range speed, an interval below 1 second, a negative threshold, or an unknown function.
