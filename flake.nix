{
  description = "A 10-band PipeWire equalizer with a terminal UI";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: {
        default = pkgs.buildGoModule {
          pname = "equrv";
          version = "0.2.0";
          src = ./.;
          vendorHash = "sha256-RNbS40G+8rtwlSJgYLN1puTCytGfXdagQTEs6sIXwnM=";

          buildInputs = [ pkgs.pipewire ];
          # pipewire.go only searches /usr/include
          env.CGO_CFLAGS = "-I${pkgs.pipewire.dev}/include/pipewire-0.3 -I${pkgs.pipewire.dev}/include/spa-0.2";

          postInstall = ''
            install -Dm644 contrib/systemd/equrv.service $out/lib/systemd/user/equrv.service
            substituteInPlace $out/lib/systemd/user/equrv.service \
              --replace-fail '%h/.local/bin/equrv' "$out/bin/equrv"
          '';

          meta = {
            description = "A 10-band PipeWire equalizer with a terminal UI";
            homepage = "https://github.com/axshb/equrv";
            license = pkgs.lib.licenses.mit;
            platforms = pkgs.lib.platforms.linux;
            mainProgram = "equrv";
          };
        };
      });
    };
}
