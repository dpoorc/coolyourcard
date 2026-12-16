{
  description = "CoolYourCard - GPU fan control daemon with stair-step hysteresis";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      pkgsFor = system: nixpkgs.legacyPackages.${system};
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          default = pkgs.callPackage ./nix/package.nix { };
          coolyourcard = self.packages.${system}.default;
        });

      overlays.default = final: prev: {
        coolyourcard = final.callPackage ./nix/package.nix { };
      };

      nixosModules.default = import ./nix/module.nix { inherit self; };
      nixosModules.coolyourcard = self.nixosModules.default;

      devShells = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          default = pkgs.mkShell {
            packages = [ pkgs.go ];
          };
        });

      formatter = forAllSystems (system:
        (pkgsFor system).nixpkgs-fmt);
    };
}
