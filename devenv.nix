{ pkgs, ... }:

{
  packages = with pkgs; [ git golangci-lint gofumpt ];
  languages.go.enable = true;
}
