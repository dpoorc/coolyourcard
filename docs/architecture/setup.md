# Setup and configuration

## Building

```bash
go build -o coolyourcard src/main.go
```

The project requires Go 1.23 or later. It uses Go modules.

## Configuration

CoolYourCard reads a TOML configuration file. The default path is `/etc/coolyourcard.conf`.

An explicit `--config` path must exist. A missing, malformed, or invalid explicit config stops the daemon with exit code 78 before it takes fan control. The default path is optional. When the default path is missing, the daemon uses the defaults in the table below.

### Default values

| Parameter | Default | Description |
|---|---|---|
| `temp_min` | 30 | Below this temperature, use `speed_min` (°C) |
| `temp_low` | 40 | Between `temp_min` and `temp_low`, use `speed_low` (°C) |
| `temp_high` | 47 | Between `temp_low` and `temp_high`, use `speed_high` (°C) |
| `temp_max` | 57 | Above this temperature, use `speed_max` (°C) |
| `speed_min` | 30 | Target fan speed at `temp_min` (%) |
| `speed_low` | 45 | Target fan speed at `temp_low` (%) |
| `speed_high` | 65 | Target fan speed at `temp_high` (%) |
| `speed_max` | 80 | Target fan speed at `temp_max` (%) |
| `interval` | 1 | Time between adjustment cycles (seconds) |
| `threshold` | 5 | Hysteresis margin for the step function (°C) |
| `silent` | false | Below `temp_min`, return fan control to the driver |
| `verbose` | false | Enable verbose logging |
| `function` | "step" | Fan curve function: `"step"` or `"linear"` |

### Example config

```toml
temp_min = 30
temp_low = 45
temp_high = 60
temp_max = 75
speed_min = 25
speed_low = 40
speed_high = 60
speed_max = 85
interval = 2
threshold = 4
silent = true
verbose = false
function = "step"
```

## Usage

```
coolyourcard --config /path/to/config
```

The `--config` flag sets the path to the configuration file. Default: `/etc/coolyourcard.conf`.

## Signals

| Signal | Response |
|---|---|
| SIGTERM, SIGINT, SIGQUIT, SIGTSTP, SIGPWR | Restore fan control to driver, exit |
| SIGHUP | Re-read the configuration file without restarting |
| SIGKILL, SIGSTOP | Cannot be caught. Fans stay at their last set speed. Systemd restarts the service within 2 seconds. |

## Systemd service

The project includes `coolyourcard.service`. Install it with:

```bash
sudo make install
```

This installs the binary, the systemd service, and an example config file. The config file is only created if one does not already exist.

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now coolyourcard
```

Reload configuration after editing the config file:

```bash
sudo systemctl reload coolyourcard
```

Or send SIGHUP directly:

```bash
sudo kill -HUP $(pidof coolyourcard)
```
