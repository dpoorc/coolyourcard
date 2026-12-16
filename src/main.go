package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/NVIDIA/go-nvml/pkg/nvml"
	"github.com/pelletier/go-toml"
)

type Config struct {
	TempMin  int `toml:"temp_min"`
	TempLow  int `toml:"temp_low"`
	TempHigh int `toml:"temp_high"`
	TempMax  int `toml:"temp_max"`

	SpeedMin  int `toml:"speed_min"`
	SpeedLow  int `toml:"speed_low"`
	SpeedHigh int `toml:"speed_high"`
	SpeedMax  int `toml:"speed_max"`

	Interval  int    `toml:"interval"`
	Threshold int    `toml:"threshold"`
	Silent    bool   `toml:"silent"`
	Verbose   bool   `toml:"verbose"`
	Function  string `toml:"function"`
}

func clog(typ string, msg string) {
	switch typ {
	case "done":
		fmt.Print("[DONE] ", msg, "\n")
	case "info":
		fmt.Print("[INFO] ", msg, "\n")
	case "warn":
		fmt.Print("[WARNING] ", msg, "\n")
	case "err":
		fmt.Print("[ERROR] ", msg, "\n")
	default:
		fmt.Print(msg, "\n")
	}
}

// exitConfig is the process exit status for a configuration error.
// It matches EX_CONFIG from sysexits.h, and lets the systemd unit
// refuse to restart when the configuration is at fault.
const exitConfig = 78

func read_config(path string, explicit bool) (Config, error) {
	rtval := Config{
		TempMin: 30, TempLow: 40, TempHigh: 47, TempMax: 57,
		SpeedMin: 30, SpeedLow: 45, SpeedHigh: 65, SpeedMax: 80,
		Interval:  1,
		Threshold: 5,
		Silent:    false,
		Verbose:   false,
		Function:  "step",
	}
	configFile, err := os.ReadFile(path)
	if err != nil {
		if explicit {
			return rtval, fmt.Errorf("cannot read config file %s: %w", path, err)
		}
		clog("warn", fmt.Sprintf("Config file %s not found. Using default settings.", path))
	} else if err := toml.Unmarshal(configFile, &rtval); err != nil {
		return rtval, fmt.Errorf("cannot parse config file %s: %w", path, err)
	}
	if err := validate(rtval); err != nil {
		return rtval, err
	}
	return rtval, nil
}

// validate rejects configuration values that would make the fan curve
// undefined or the control loop unsafe. It runs before any NVML call.
func validate(conf Config) error {
	if conf.TempMin >= conf.TempLow ||
		conf.TempLow >= conf.TempHigh ||
		conf.TempHigh >= conf.TempMax {
		return fmt.Errorf(
			"temperature bounds must strictly increase: temp_min=%d temp_low=%d temp_high=%d temp_max=%d",
			conf.TempMin, conf.TempLow, conf.TempHigh, conf.TempMax)
	}
	bounds := []struct {
		name  string
		value int
	}{
		{"speed_min", conf.SpeedMin},
		{"speed_low", conf.SpeedLow},
		{"speed_high", conf.SpeedHigh},
		{"speed_max", conf.SpeedMax},
	}
	for _, b := range bounds {
		if b.value < 0 || b.value > 100 {
			return fmt.Errorf("%s must be between 0 and 100, got %d", b.name, b.value)
		}
	}
	if conf.Interval < 1 {
		return fmt.Errorf("interval must be at least 1 second, got %d", conf.Interval)
	}
	if conf.Threshold < 0 {
		return fmt.Errorf("threshold must not be negative, got %d", conf.Threshold)
	}
	if conf.Function != "step" && conf.Function != "linear" {
		return fmt.Errorf("function must be \"step\" or \"linear\", got %q", conf.Function)
	}
	return nil
}

// calc_linear
// If you want your fans to continually adjust to the current temperature of your GPU.
// May be slightly annoying if temperatures fluctuate, but ramps down as soon as the card cools down.
//
// ._ _________ _.
// |             |
// |         ____|
// |      ,+`    |
// |     /       |
// |__.-`        |
// |_____________|
func calc_linear(conf Config, temp int, speed *int) {
	switch {
	case temp <= conf.TempMin:
		*speed = conf.SpeedMin
		if conf.Silent {
			*speed = 0
		}
	case temp <= conf.TempLow:
		between_linear(conf.TempMin, conf.TempLow, conf.SpeedMin, conf.SpeedLow, temp, speed)
	case temp <= conf.TempHigh:
		between_linear(conf.TempLow, conf.TempHigh, conf.SpeedLow, conf.SpeedHigh, temp, speed)
	case temp <= conf.TempMax:
		between_linear(conf.TempHigh, conf.TempMax, conf.SpeedHigh, conf.SpeedMax, temp, speed)
	default:
		*speed = conf.SpeedMax
	}
}

func between_linear(tmin int, tmax int, smin int, smax int, temp int, speed *int) {
	*speed = ((temp - tmin) * (smax - smin) / (tmax - tmin)) + smin
}

// calc_step
// If you would rather have your fans stay at a constant speed for longer, adjusting in steps according to your GPU's thermals.
// Possibly allows your brain to more easily filter out the noise,
// but stays at a higher-than-necessary speed until a significant temperature difference is reached.
//
// ._ _________ _.
// |             |
// |         ____|
// |      __|    |
// |   __|       |
// |__|          |
// |_____________|
func calc_step(conf Config, temp int, speed *int) {
	if temp <= conf.TempMin {
		if *speed < conf.SpeedMin {
			*speed = conf.SpeedMin
			if conf.Silent {
				*speed = 0
			}
		} else if *speed > conf.SpeedMin && temp < conf.TempMin-conf.Threshold {
			*speed = conf.SpeedMin
			if conf.Silent {
				*speed = 0
			}
		}
	} else if temp > conf.TempMin && temp <= conf.TempLow {
		if *speed < conf.SpeedMin {
			*speed = conf.SpeedMin
		} else if *speed > conf.SpeedMin && temp < conf.TempLow-conf.Threshold {
			*speed = conf.SpeedMin
		}
	} else if temp > conf.TempLow && temp <= conf.TempHigh {
		if *speed < conf.SpeedLow {
			*speed = conf.SpeedLow
		} else if *speed > conf.SpeedLow && temp < conf.TempHigh-conf.Threshold {
			*speed = conf.SpeedLow
		}
	} else if temp > conf.TempHigh && temp <= conf.TempMax {
		if *speed < conf.SpeedHigh {
			*speed = conf.SpeedHigh
		} else if *speed > conf.SpeedHigh && temp < conf.TempMax-conf.Threshold {
			*speed = conf.SpeedHigh
		}
	} else if temp > conf.TempMax {
		*speed = conf.SpeedMax
	}
}

// restore_auto returns all fans on the given device to driver-controlled auto mode.
func restore_auto(index int, device nvml.Device) {
	numFans, ret := device.GetNumFans()
	if ret != nvml.SUCCESS {
		clog("warn", fmt.Sprintf("GPU %d: failed to get fan count: %v", index, nvml.ErrorString(ret)))
		return
	}
	for f := 0; f < numFans; f++ {
		ret := device.SetDefaultFanSpeed_v2(f)
		if ret != nvml.SUCCESS {
			clog("warn", fmt.Sprintf("GPU %d fan %d: failed to restore auto: %v", index, f, nvml.ErrorString(ret)))
		}
	}
}

func main() {
	configPath := flag.String("config", "/etc/coolyourcard.conf", "path to coolyourcard configuration file")
	flag.Parse()

	// An explicit --config path must exist. The default path is optional.
	configExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "config" {
			configExplicit = true
		}
	})

	// Read and validate the config before any NVML call, so a bad
	// config never takes fan control.
	conf, err := read_config(*configPath, configExplicit)
	if err != nil {
		clog("err", err.Error())
		os.Exit(exitConfig)
	}

	var killsignal atomic.Bool

	// Termination signals: exit cleanly with fan control restored.
	termCh := make(chan os.Signal, 1)
	signal.Notify(termCh,
		syscall.SIGTERM,
		syscall.SIGINT,
		syscall.SIGQUIT,
		syscall.SIGTSTP,
		syscall.SIGPWR)

	// Reload signal: re-read configuration without restarting.
	reloadCh := make(chan struct{}, 1)
	hupCh := make(chan os.Signal, 1)
	signal.Notify(hupCh, syscall.SIGHUP)

	go func() {
		sig := <-termCh
		clog("warn", fmt.Sprintf("Got signal %v, shutting down", sig))
		killsignal.Store(true)
	}()

	go func() {
		for range hupCh {
			clog("info", "Got SIGHUP, reloading configuration...")
			select {
			case reloadCh <- struct{}{}:
			default:
			}
		}
	}()

	// Initialize NVML
	ret := nvml.Init()
	if ret != nvml.SUCCESS {
		clog("err", fmt.Sprintf("Failed to initialize NVML: %v", nvml.ErrorString(ret)))
		os.Exit(1)
	}
	defer func() {
		ret := nvml.Shutdown()
		if ret != nvml.SUCCESS {
			clog("warn", fmt.Sprintf("NVML shutdown failed: %v", nvml.ErrorString(ret)))
		}
	}()

	// Enumerate GPUs
	count, ret := nvml.DeviceGetCount()
	if ret != nvml.SUCCESS {
		clog("err", fmt.Sprintf("Failed to get device count: %v", nvml.ErrorString(ret)))
		os.Exit(1)
	}

	devices := make([]nvml.Device, 0, count)
	for i := 0; i < count; i++ {
		device, ret := nvml.DeviceGetHandleByIndex(i)
		if ret != nvml.SUCCESS {
			clog("warn", fmt.Sprintf("GPU %d unavailable, skipping: %v", i, nvml.ErrorString(ret)))
			continue
		}
		devices = append(devices, device)
	}

	if len(devices) == 0 {
		clog("err", "No usable GPUs found")
		os.Exit(1)
	}

	clog("info", fmt.Sprintf("Found %d GPU(s)", len(devices)))

	// Deferred: restore all GPUs to auto fan control on exit.
	defer func() {
		clog("info", "Restoring fan control to driver...")
		for i, device := range devices {
			restore_auto(i, device)
		}
	}()

	// Select fan curve function
	fn := calc_step
	switch conf.Function {
	case "linear":
		fn = calc_linear
	case "step":
		fn = calc_step
	}

	// Per-GPU state: current speed and last-applied speed.
	speeds := make([]int, len(devices))
	lastspeeds := make([]int, len(devices))
	for i := range devices {
		speeds[i] = conf.SpeedMax
		lastspeeds[i] = conf.SpeedMax
	}

	// Set all GPUs to initial speed before starting the loop.
	for i, device := range devices {
		numFans, ret := device.GetNumFans()
		if ret != nvml.SUCCESS {
			clog("warn", fmt.Sprintf("GPU %d: failed to get fan count: %v", i, nvml.ErrorString(ret)))
			continue
		}
		for f := 0; f < numFans; f++ {
			ret := device.SetFanSpeed_v2(f, conf.SpeedMax)
			if ret != nvml.SUCCESS {
				clog("warn", fmt.Sprintf("GPU %d fan %d: failed to set initial speed: %v", i, f, nvml.ErrorString(ret)))
			}
		}
	}

	clog("info", "Starting fan control loop...")

	// Main loop
	for !killsignal.Load() {
		select {
		case <-reloadCh:
			newConf, err := read_config(*configPath, configExplicit)
			if err != nil {
				clog("err", fmt.Sprintf("Config reload failed, keeping previous configuration: %v", err))
				break
			}
			conf = newConf
			switch conf.Function {
			case "linear":
				fn = calc_linear
			case "step":
				fn = calc_step
			}
			clog("info", "Configuration reloaded")
		default:
		}

		for i, device := range devices {
			// Get GPU temperature directly via NVML.
			temp, ret := device.GetTemperature(nvml.TEMPERATURE_GPU)
			if ret != nvml.SUCCESS {
				clog("warn", fmt.Sprintf("GPU %d: failed to get temperature: %v", i, nvml.ErrorString(ret)))
				continue
			}

			// Calculate target fan speed.
			fn(conf, int(temp), &speeds[i])

			// Apply speed only when it changes.
			if speeds[i] != lastspeeds[i] {
				if int(temp) < conf.TempMin && conf.Silent {
					restore_auto(i, device)
				} else {
					numFans, ret := device.GetNumFans()
					if ret != nvml.SUCCESS {
						clog("warn", fmt.Sprintf("GPU %d: failed to get fan count: %v", i, nvml.ErrorString(ret)))
						continue
					}
					for f := 0; f < numFans; f++ {
						ret := device.SetFanSpeed_v2(f, speeds[i])
						if ret != nvml.SUCCESS {
							clog("warn", fmt.Sprintf("GPU %d fan %d: failed to set speed %d: %v", i, f, speeds[i], nvml.ErrorString(ret)))
						}
					}
				}
				lastspeeds[i] = speeds[i]
			}

			if conf.Verbose {
				clog("info", fmt.Sprintf("GPU %d: %d °C -> %d %%", i, int(temp), speeds[i]))
			}
		}

		time.Sleep(time.Duration(conf.Interval) * time.Second)
	}

	clog("info", "Exiting.")
}
