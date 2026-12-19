{ ... }:
let
  version = "0.1.0";
in
{
  perSystem =
    {
      pkgs,
      ...
    }:
    let
      app = pkgs.buildGoModule {
        pname = "vignette";
        inherit version;

        src = ./.;

        vendorHash = "sha256-+wlfdmpHaDW3SMiDbhDxXWQHWrbeQGACtkb5Xm8lm8Q=";

        env.CGO_ENABLED = 0;
        nativeBuildInputs = with pkgs; [
          go
          git
          gnumake
        ];

        subPackages = [ "." ];

        ldflags = [
          "-X github.com/lejeunel/vignette/globals.Version=${version}"
          "-X 'github.com/lejeunel/vignette/globals.Date=$$(date -u +%Y-%m-%dT%H:%M:%SZ)'"
        ];
      };
      
      tests = app.overrideAttrs (old: {
        pname = "${old.pname}-tests";

        # Run `go test` as the check phase instead of building the binary.
        doCheck = true;
        checkFlags = [ "-v" ];
        checkPhase = ''
              runHook preCheck
              go test -v -race ./...
              runHook postCheck
              '';

        # testing needs the -race flag
        env.CGO_ENABLED = 1;
          
        # Skip the actual binary build+install; we only want the test run.
        dontBuild = true;
        installphase = ''
          mkdir -p $out
          touch $out/tests-passed
        '';
      });
      
      format = pkgs.stdenvNoCC.mkDerivation {
        pname = "vignette-format-check";
        inherit version;

        src = ./.;

        nativeBuildInputs = with pkgs; [
          gofumpt
          golines
          gnumake
        ];

        dontBuild = true;
        doCheck = true;

        checkPhase = ''
          runHook preCheck
          make format-check
          runHook postCheck
        '';

        installPhase = ''
          mkdir -p $out
          touch $out/format-ok
        '';
      };
    in
    {
      packages.default = app;
      packages.app = app;

      checks.default = tests;
      checks.tests = tests;

      checks.format = format;
    };
}
