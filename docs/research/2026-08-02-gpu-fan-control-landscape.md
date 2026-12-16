# GPU fan control landscape

Date: 2026-08-02

## Problem

Control NVIDIA GPU fan speeds on Linux using a stair-step fan curve with hysteresis. No existing tool offered this behavior.

## Existing solutions

### nvfd

- **Language:** C
- **GPU API:** NVML (direct, no X11 dependency)
- **Curve type:** Linear interpolation between configurable temperature/speed points
- **Features:** TUI dashboard, interactive curve editor, multi-GPU support, systemd service, auto fan reset on shutdown, config hot-reload via SIGHUP, auto-elevates to root
- **Repository:** https://github.com/Infinirc/nvfd
- **Status:** Active, mature

No stair-step or hysteresis support. The curve interpolates continuously between points.

### nvfancontrol

- **Language:** Rust
- **GPU API:** XNVCtrl (Linux) or NVAPI (Windows)
- **Curve type:** Linear interpolation
- **Features:** Fan flicker prevention, JSON output, TCP server for integration
- **Repository:** https://github.com/foucault/nvfancontrol
- **Status:** Maintained

Requires X11 and Coolbits setup. Complex configuration. Linear interpolation only.

### GreenWithEnvy (GWE)

- **Language:** Python, GTK
- **GPU API:** XNVCtrl
- **Curve type:** Linear interpolation via GUI profile editor
- **Features:** Overclocking profiles, historical data graphs
- **Repository:** https://github.com/leinardi/gwe
- **Status:** Archived (unmaintained)

Stair-step support never existed.

### amdgpu-fancontrol

- **Language:** Bash
- **GPU API:** sysfs hwmon
- **Curve type:** Step function with hysteresis
- **Features:** Systemd service, configurable curve points
- **Repository:** https://github.com/mserajnik/amdgpu-fancontrol
- **Status:** Active

AMD only (hwmon sysfs). Uses hysteresis, the closest match to the stair-step approach. Not applicable to NVIDIA.

### Summary

| Tool | Curve type | Hysteresis | GPU vendor | Language |
|---|---|---|---|---|
| CoolYourCard | Stair-step | Yes | NVIDIA (NVML target) | Go |
| nvfd | Linear | No | NVIDIA | C |
| nvfancontrol | Linear | No | NVIDIA | Rust |
| GWE | Linear | No | NVIDIA | Python |
| amdgpu-fancontrol | Step | Yes | AMD | Bash |

No existing NVIDIA tool implements stair-step with hysteresis. This is the unique value of CoolYourCard.

## Why not contribute to nvfd?

nvfd is well-engineered and has many features we would like (TUI, multi-GPU, NVML). Adding stair-step mode to nvfd was considered as a possible direction.

Reasons for building CoolYourCard independently:

- **Codebase size.** nvfd is ~3,000 lines of C across 15+ files. Auditing for bugs and memory safety is significant work.
- **C memory management.** CoolYourCard is Go, which removes an entire class of bugs (use-after-free, double-free, buffer overflows).
- **Ownership.** The project controls its own release cycle, feature scope, and configuration format.
- **Stateful design.** Stair-step is inherently stateful (remembers current speed level per GPU). nvfd's architecture is built around a stateless linear model. Adding hysteresis there is a more invasive change than it appears.
- **Proven reference.** Once CoolYourCard is stable, the stair-step logic can be ported to nvfd as a contribution with less risk.

Both approaches were considered valid. The decision was to fix CoolYourCard first and use it as a reference for a future nvfd contribution.
