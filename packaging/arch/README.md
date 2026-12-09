# Arch / Omarchy package

`signal-headless-bin/` is the recipe for [omacom/omarchy-pkgs](https://github.com/omacom/omarchy-pkgs)
(`pkgbuilds/signal-headless-bin/`) and, with the same `PKGBUILD`, the AUR. It
repackages the Linux release tarballs: the binary, the systemd user unit
(pointed at `/usr/bin`), the desktop entry and icons, LICENSE and README.

Submitting (omarchy-pkgs only takes packages it has asked for):

1. Set `pkgver` to a published release (one whose tarballs carry
   `signal-headless.desktop`), reset `pkgrel=1`, and run `updpkgsums`: the
   `SKIP` checksums are placeholders and omarchy-pkgs rejects them.
2. Check it in an Arch container: `makepkg`, `namcap PKGBUILD *.pkg.tar.zst`,
   `pacman -U`, then `signal-headless --version` and `--update` (it should
   point at pacman).
3. In a fork of omarchy-pkgs: `bin/add-package signal-headless-bin --local`,
   copy this directory over it, `bin/build --package signal-headless-bin`,
   and open a PR with only this package.

After that, `.omarchy/package.json`'s GitHub watch has their bot propose each
new release (24 hours after it's published), so there's nothing to do per
release.
