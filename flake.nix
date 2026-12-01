{
  description = "Advent of Code 2026";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      # Platforms this project promises to build on.
      #
      # x86_64-darwin is deliberately absent: nixpkgs 26.11 dropped Intel
      # macOS support and evaluating that system throws. If you need it, pin
      # nixpkgs-26.05-darwin and add it back.
      #
      # To follow whatever nixpkgs supports instead, replace the genAttrs
      # below with `builtins.mapAttrs (system: pkgs: ...)
      # nixpkgs.legacyPackages` — at the cost of advertising every platform
      # in nixpkgs, including ones you have never tested.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      # Reuse nixpkgs' own package instantiations instead of importing a
      # fresh set per system; swap in `import nixpkgs { inherit system; }`
      # if you need custom overlays or config.
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      # Development shell: Go installed, no C toolchain from stdenv.
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShellNoCC {
          packages = [ pkgs.go ];
        };
      });

      # Compile the Go sources in this directory into a package.
      packages = forAllSystems (pkgs: {
        default = pkgs.buildGoModule {
          name = "aoc-2026";
          src = ./.;
          vendorHash = null; # stdlib only; set a hash once you pull deps
        };
      });
    };
}
