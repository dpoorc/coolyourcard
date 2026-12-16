# Nix

CoolYourCard ships a Nix flake. The flake gives a package, a NixOS module, an overlay, and a development shell.

## Flake outputs

| Output | Description |
|---|---|
| `packages.<system>.default` | The CoolYourCard package. |
| `packages.<system>.coolyourcard` | Alias of `default`. |
| `overlays.default` | Adds `pkgs.coolyourcard`. |
| `nixosModules.default` | NixOS module. |
| `devShells.<system>.default` | Shell with the Go toolchain. |
| `formatter.<system>` | `nixpkgs-fmt`. |

The supported systems are `x86_64-linux` and `aarch64-linux`.

## Build and run

Build the package:

```bash
nix build github:dpoorc/coolyourcard
```

Run the binary from the result:

```bash
./result/bin/coolyourcard --help
```

Run the binary without a separate build:

```bash
nix run github:dpoorc/coolyourcard -- --config /etc/coolyourcard.conf
```

## NixOS module

### Add the flake input

In `flake.nix`:

```nix
{
  inputs.coolyourcard.url = "github:dpoorc/coolyourcard";
}
```

### Import and enable the module

In `configuration.nix`:

```nix
{ inputs, ... }:

{
  imports = [ inputs.coolyourcard.nixosModules.default ];

  services.coolyourcard = {
    enable = true;
    settings = {
      temp_min = 30;
      temp_low = 40;
      temp_high = 47;
      temp_max = 57;
      speed_min = 30;
      speed_low = 45;
      speed_high = 65;
      speed_max = 80;
      interval = 1;
      threshold = 5;
      silent = false;
    };
  };
}
```

The module writes the settings to a TOML file and starts the service.

### Options

| Option | Type | Default | Description |
|---|---|---|---|
| `enable` | bool | `false` | Start the service. |
| `package` | package | the flake package | Package to run. |
| `settings` | attrs | `{ }` | Configuration written to the TOML file. |
| `configFile` | path or null | `null` | Use an existing config file. Overrides `settings`. |
| `extraPackages` | list of packages | `[ ]` | Packages added to `LD_LIBRARY_PATH`. |

### NVIDIA driver

The daemon loads `libnvidia-ml.so` at runtime. Add the driver to `extraPackages`. The driver is unfree, so allow unfree packages.

```nix
{
  nixpkgs.config.allowUnfree = true;

  services.coolyourcard.extraPackages = [ config.hardware.nvidia.package ];
}
```

## Overlay

```nix
{
  nixpkgs.overlays = [ inputs.coolyourcard.overlays.default ];

  environment.systemPackages = [ pkgs.coolyourcard ];
}
```

## Development shell

```bash
nix develop
```

## Notes

- Enable the `flakes` and `nix-command` experimental features.
- Nix does not run the Go tests during the build. The tests load the NVML package and need the NVIDIA driver. CI runs the tests.
- The package disables the `bindnow` hardening. The go-nvml library loads `libnvidia-ml.so` with `dlopen` at runtime. Immediate symbol binding fails before the library loads.
