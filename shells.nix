# The Go shell, a function of the caller's own nixpkgs (`pkgs`), so nothing here pins a version. It
# also takes what the caller adds: `packages` (found before the shell's own on PATH), `env` and
# `shellHook`. A caller whose package names a Go of its own passes the same one as `go`.
{
  go = { pkgs, go ? pkgs.go, packages ? [ ], env ? { }, shellHook ? "" }:
    pkgs.mkShell {
      packages = packages ++ [ go pkgs.golangci-lint pkgs.git ];
      inherit env shellHook;
    };
}
