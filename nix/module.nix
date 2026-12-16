{ self }:
{ config, lib, pkgs, ... }:

let
  cfg = config.services.coolyourcard;
  toml = pkgs.formats.toml { };
  generatedConfig = toml.generate "coolyourcard.conf" cfg.settings;
  configPath = if cfg.configFile != null then cfg.configFile else generatedConfig;
in
{
  options.services.coolyourcard = {
    enable = lib.mkEnableOption "the CoolYourCard GPU fan control daemon";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = lib.literalExpression
        "inputs.coolyourcard.packages.\${pkgs.stdenv.hostPlatform.system}.default";
      description = "The CoolYourCard package to use.";
    };

    settings = lib.mkOption {
      type = lib.types.attrsOf (lib.types.oneOf [ lib.types.bool lib.types.int lib.types.str ]);
      default = { };
      description = ''
        Configuration rendered to the TOML config file. When empty, the
        daemon uses its built-in defaults.
      '';
    };

    configFile = lib.mkOption {
      type = lib.types.nullOr lib.types.path;
      default = null;
      description = "Path to an existing config file. Takes precedence over settings.";
    };

    extraPackages = lib.mkOption {
      type = lib.types.listOf lib.types.package;
      default = [ ];
      example = lib.literalExpression "[ config.hardware.nvidia.package ]";
      description = ''
        Packages added to LD_LIBRARY_PATH. The NVIDIA driver provides
        libnvidia-ml.so, which the daemon loads at runtime.
      '';
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.coolyourcard = {
      description = "CoolYourCard GPU fan control daemon";
      wantedBy = [ "multi-user.target" ];
      after = [ "multi-user.target" ];

      serviceConfig = {
        Type = "simple";
        ExecStart = "${lib.getExe cfg.package} --config ${configPath}";
        Restart = "on-failure";
        RestartSec = 2;
        RestartPreventExitStatus = 78;
      } // lib.optionalAttrs (cfg.extraPackages != [ ]) {
        Environment = "LD_LIBRARY_PATH=${lib.makeLibraryPath cfg.extraPackages}";
      };
    };
  };
}
