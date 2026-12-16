# Packaging

This doc describes how to package CoolYourCard for distribution. A Makefile with `install` and `uninstall` targets is the primary installation method. The methods below are natural next steps for wider distribution.

## Makefile (current)

```bash
sudo make install    # build and install binary + systemd service
sudo make uninstall  # remove binary and systemd service
```

Set `DESTDIR` for staged installs (used by package builders).

## Nix

The project ships a Nix flake. The flake gives a package, a NixOS module, an overlay, and a development shell. See [nix.md](nix.md).

## .deb package

### With nfpm (recommended)

[nfpm](https://nfpm.goreleaser.com/) is a Go tool that produces `.deb` and `.rpm` packages from a YAML config.

Create `nfpm.yaml`:

```yaml
name: coolyourcard
arch: amd64
platform: linux
version: "0.1.0"
section: utils
priority: extra
maintainer: Your Name <email>
description: GPU fan control daemon with stair-step hysteresis
homepage: https://github.com/dpoorc/coolyourcard
license: MIT

contents:
  - src: ./coolyourcard
    dst: /usr/local/bin/coolyourcard
  - src: ./coolyourcard.service
    dst: /etc/systemd/system/coolyourcard.service
```

Build:

```bash
nfpm package --packager deb
```

### Without nfpm

Use `dpkg-deb` with a manual directory layout:

```bash
mkdir -p pkg/DEBIAN
mkdir -p pkg/usr/local/bin
mkdir -p pkg/etc/systemd/system
install -m 755 coolyourcard pkg/usr/local/bin/
install -m 644 coolyourcard.service pkg/etc/systemd/system/

cat > pkg/DEBIAN/control <<EOF
Package: coolyourcard
Version: 0.1.0
Section: utils
Priority: optional
Architecture: amd64
Maintainer: Your Name <email>
Description: GPU fan control daemon with stair-step hysteresis
EOF

dpkg-deb --build pkg
```

## .rpm package

### With nfpm

Same `nfpm.yaml` as above, change the packager:

```bash
nfpm package --packager rpm
```

### Without nfpm

Use `rpmbuild`. Requires an `.rpmmacros` and a spec file.

## PKGBUILD (Arch Linux)

```bash
# Maintainer: Your Name <email>
pkgname=coolyourcard
pkgver=0.1.0
pkgrel=1
pkgdesc="GPU fan control daemon with stair-step hysteresis"
arch=('x86_64')
url="https://github.com/dpoorc/coolyourcard"
license=('MIT')
depends=('nvidia-utils')
makedepends=('go')
source=("$pkgname-$pkgver.tar.gz::https://github.com/dpoorc/$pkgname/archive/v$pkgver.tar.gz")
sha256sums=('SKIP')

build() {
    cd "$srcdir/$pkgname-$pkgver"
    go build -o $pkgname src/main.go
}

package() {
    cd "$srcdir/$pkgname-$pkgver"
    install -Dm755 $pkgname "$pkgdir/usr/local/bin/$pkgname"
    install -Dm644 $pkgname.service "$pkgdir/etc/systemd/system/$pkgname.service"
}
```

Install with an AUR helper:

```bash
yay -S coolyourcard
```

## Notes for all packages

- The runtime dependency is the NVIDIA proprietary driver (`nvidia-utils` on Arch, `nvidia-driver` on Debian). It provides `libnvidia-ml.so`.
- No X11 or Wayland dependency. NVML works on headless systems.
- The config file at `/etc/coolyourcard.conf` is optional on the default path. The daemon runs with defaults if the file is missing. An explicit `--config` path must exist.
