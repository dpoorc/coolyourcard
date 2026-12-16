package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBetweenLinear(t *testing.T) {
	tests := []struct {
		name       string
		tmin, tmax int
		smin, smax int
		temp       int
		want       int
	}{
		{"lower bound", 30, 40, 30, 50, 30, 30},
		{"midpoint", 30, 40, 30, 50, 35, 40},
		{"upper bound", 30, 40, 30, 50, 40, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got int
			between_linear(tt.tmin, tt.tmax, tt.smin, tt.smax, tt.temp, &got)
			if got != tt.want {
				t.Fatalf("between_linear(%d, %d, %d, %d, %d) = %d, want %d",
					tt.tmin, tt.tmax, tt.smin, tt.smax, tt.temp, got, tt.want)
			}
		})
	}
}

func linearConf() Config {
	return Config{
		TempMin: 30, TempLow: 40, TempHigh: 50, TempMax: 60,
		SpeedMin: 20, SpeedLow: 40, SpeedHigh: 60, SpeedMax: 80,
		Threshold: 5,
		Function:  "linear",
	}
}

func TestCalcLinear(t *testing.T) {
	conf := linearConf()
	tests := []struct {
		name string
		temp int
		want int
	}{
		{"below min", 25, 20},
		{"at min", 30, 20},
		{"between min and low", 35, 30},
		{"at low", 40, 40},
		{"between low and high", 45, 50},
		{"at high", 50, 60},
		{"between high and max", 55, 70},
		{"at max", 60, 80},
		{"above max", 65, 80},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start from a deliberately different speed, so a missed
			// boundary branch cannot pass by leaving the old value.
			got := 99
			calc_linear(conf, tt.temp, &got)
			if got != tt.want {
				t.Fatalf("calc_linear(temp=%d) = %d, want %d", tt.temp, got, tt.want)
			}
		})
	}
}

func TestCalcLinearSilent(t *testing.T) {
	conf := linearConf()
	conf.Silent = true
	got := 99
	calc_linear(conf, 20, &got)
	if got != 0 {
		t.Fatalf("calc_linear silent below min = %d, want 0", got)
	}
}

func stepConf() Config {
	return Config{
		TempMin: 30, TempLow: 40, TempHigh: 50, TempMax: 60,
		SpeedMin: 20, SpeedLow: 40, SpeedHigh: 60, SpeedMax: 80,
		Threshold: 5,
		Function:  "step",
	}
}

func TestCalcStep(t *testing.T) {
	conf := stepConf()
	tests := []struct {
		name   string
		temp   int
		before int
		want   int
	}{
		{"below min raises to min", 20, 10, 20},
		{"below min holds within threshold", 28, 80, 80},
		{"below min drops past threshold", 24, 80, 20},
		{"at min raises to min", 30, 10, 20},
		{"first band raises to min", 35, 10, 20},
		{"first band holds within threshold", 36, 80, 80},
		{"first band drops past threshold", 34, 80, 20},
		{"at low raises to min", 40, 10, 20},
		{"second band raises to low", 45, 10, 40},
		{"second band holds within threshold", 46, 80, 80},
		{"second band drops past threshold", 44, 80, 40},
		{"at high raises to low", 50, 10, 40},
		{"third band raises to high", 55, 10, 60},
		{"third band holds within threshold", 56, 100, 100},
		{"third band drops past threshold", 54, 100, 60},
		{"at max raises to high", 60, 10, 60},
		{"above max forces max", 65, 10, 80},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.before
			calc_step(conf, tt.temp, &got)
			if got != tt.want {
				t.Fatalf("calc_step(temp=%d, speed=%d) = %d, want %d",
					tt.temp, tt.before, got, tt.want)
			}
		})
	}
}

func TestCalcStepSilent(t *testing.T) {
	conf := stepConf()
	conf.Silent = true
	got := 10
	calc_step(conf, 20, &got)
	if got != 0 {
		t.Fatalf("calc_step silent below min = %d, want 0", got)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{"valid step", func(c *Config) {}, false},
		{"valid linear", func(c *Config) { c.Function = "linear" }, false},
		{"equal temperature bounds", func(c *Config) { c.TempLow = c.TempMin }, true},
		{"unordered temperature bounds", func(c *Config) { c.TempHigh = c.TempLow - 1 }, true},
		{"speed below range", func(c *Config) { c.SpeedMin = -1 }, true},
		{"speed above range", func(c *Config) { c.SpeedMax = 101 }, true},
		{"zero interval", func(c *Config) { c.Interval = 0 }, true},
		{"negative threshold", func(c *Config) { c.Threshold = -1 }, true},
		{"unknown function", func(c *Config) { c.Function = "bogus" }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := Config{
				TempMin: 30, TempLow: 40, TempHigh: 50, TempMax: 60,
				SpeedMin: 20, SpeedLow: 40, SpeedHigh: 60, SpeedMax: 80,
				Interval: 1, Threshold: 5, Function: "step",
			}
			tt.mutate(&conf)
			err := validate(conf)
			if tt.wantErr && err == nil {
				t.Fatal("validate() = nil, want error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validate() = %v, want nil", err)
			}
		})
	}
}

func TestReadConfigMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.conf")

	t.Run("explicit path is fatal", func(t *testing.T) {
		if _, err := read_config(missing, true); err == nil {
			t.Fatal("read_config(explicit missing) = nil, want error")
		}
	})

	t.Run("default path uses defaults", func(t *testing.T) {
		conf, err := read_config(missing, false)
		if err != nil {
			t.Fatalf("read_config(implicit missing) = %v, want nil", err)
		}
		if conf.TempMin != 30 || conf.Function != "step" {
			t.Fatalf("read_config(implicit missing) = %+v, want built-in defaults", conf)
		}
	})
}

func TestReadConfigValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coolyourcard.conf")
	content := `
temp_min = 10
temp_low = 20
temp_high = 30
temp_max = 40
speed_min = 10
speed_low = 20
speed_high = 30
speed_max = 40
interval = 2
threshold = 3
function = "linear"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	conf, err := read_config(path, true)
	if err != nil {
		t.Fatalf("read_config() = %v, want nil", err)
	}
	if conf.Interval != 2 || conf.Function != "linear" || conf.TempMax != 40 {
		t.Fatalf("read_config() = %+v, want parsed values", conf)
	}
}

func TestReadConfigInvalidValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coolyourcard.conf")
	content := `
temp_min = 50
temp_low = 40
temp_high = 47
temp_max = 57
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := read_config(path, true); err == nil {
		t.Fatal("read_config(invalid values) = nil, want error")
	}
}

func TestReadConfigMalformed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coolyourcard.conf")
	if err := os.WriteFile(path, []byte("this is not toml = = ="), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := read_config(path, true); err == nil {
		t.Fatal("read_config(malformed) = nil, want error")
	}
}
