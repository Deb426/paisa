{
  description = "paisa";
  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachSystem [
      "x86_64-linux"
      "aarch64-linux"
    ] (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        version = "0.8.1";
        frontend = pkgs.buildNpmPackage {
          pname = "paisa-frontend";
          inherit version;
          src = ./.;

          nativeBuildInputs = [ pkgs.nodejs_24 pkgs.makeWrapper ];
          npmDepsHash = "sha256-481E+4KVeZwSTeZxCYmxaurR5ndHQzJeqxEYhjZiZLs=";
          npmBuildScript = "build";
          npmInstallFlags = [ "--ignore-scripts" ];
          npmRebuildFlags = [ "--ignore-scripts" ];

          installPhase = ''
            mkdir -p $out
            cp -r web/static $out/
          '';
        };
      in {
        packages.frontend = frontend;
        devShells.default = import ./shell.nix {
          inherit pkgs;
        };
        devShells.beancount3 = import ./shell.nix {
          inherit pkgs;
          beancount3 = true;
        };

        packages.default = pkgs.buildGoModule {
          pname = "paisa-cli";
          meta.mainProgram = "paisa";
          inherit version;

          src = ./.;

          nativeBuildInputs = [ pkgs.nodejs_24 ];

          vendorHash = "sha256-5jrxI+zSKbopGs5GmGVyqQcMHNZJbCsiFEH/LPXWxpk=";

          env = {
            CGO_ENABLED = 1;
          };

          doCheck = false;

          subPackages = [ "." ];

          postInstall = ''
            wrapProgram $out/bin/paisa \
              --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.hledger ]}
          '';

          preConfigure = ''
            cp -r ${frontend}/static web/static
          '';

        };
      });
}
