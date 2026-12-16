{ lib, buildGoModule }:

buildGoModule {
  pname = "coolyourcard";
  version = "0.1.0";

  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod
      ../go.sum
      ../src
    ];
  };

  # The package lives in src/, so the produced binary is named src.
  subPackages = [ "src" ];

  vendorHash = "sha256-Y+skOiLAN9M0NiJhddniPEKPFda4ETqAMO+dzxHaGnc=";

  # The tests import the NVML package, which needs the NVIDIA driver at
  # runtime. Run them in CI, not in the Nix build sandbox.
  doCheck = false;

  # go-nvml leaves the NVML symbols undefined and loads libnvidia-ml.so with
  # dlopen(RTLD_LAZY | RTLD_GLOBAL) at runtime. BIND_NOW resolves every symbol
  # before dlopen runs, so the binary fails to start.
  hardeningDisable = [ "bindnow" ];

  postInstall = ''
    mv $out/bin/src $out/bin/coolyourcard
  '';

  ldflags = [ "-s" "-w" ];

  meta = {
    description = "GPU fan control daemon with stair-step hysteresis";
    homepage = "https://github.com/dpoorc/coolyourcard";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
    mainProgram = "coolyourcard";
  };
}
