#!/bin/sh
# Writes the Homebrew, Scoop and Arch files for a release.
# Usage: packaging/update.sh VERSION CHECKSUMS_FILE
set -eu
version=$1
sums=$2
cd "$(dirname "$0")/.."
base=https://github.com/eyecrasher0/disks/releases/download/v$version

sum() {
	s=$(awk -v f="$1" '$2 == f { print $1 }' "$sums")
	[ -n "$s" ] || { echo "no checksum for $1" >&2; exit 1; }
	echo "$s"
}
source_sum=$(sum "disks-$version.tar.gz")
win64=$(sum disks_windows_amd64.zip)
win32=$(sum disks_windows_386.zip)
winarm=$(sum disks_windows_arm64.zip)

mkdir -p Formula bucket packaging/aur
cat > Formula/disks.rb <<EOF
class Disks < Formula
  desc "Drive health from SMART on one screen"
  homepage "https://github.com/eyecrasher0/disks"
  url "$base/disks-$version.tar.gz"
  sha256 "$source_sum"
  license "GPL-3.0-only"

  depends_on "go" => :build
  depends_on "smartmontools"

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version}")
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/disks --version")
  end
end
EOF

cat > bucket/disks.json <<EOF
{
    "version": "$version",
    "description": "Drive health from SMART on one screen",
    "homepage": "https://github.com/eyecrasher0/disks",
    "license": "GPL-3.0-only",
    "depends": "main/smartmontools",
    "architecture": {
        "64bit": {
            "url": "$base/disks_windows_amd64.zip",
            "hash": "$win64"
        },
        "32bit": {
            "url": "$base/disks_windows_386.zip",
            "hash": "$win32"
        },
        "arm64": {
            "url": "$base/disks_windows_arm64.zip",
            "hash": "$winarm"
        }
    },
    "bin": "disks.exe"
}
EOF

cat > packaging/aur/PKGBUILD <<EOF
# Maintainer: EyeCrasher <eyecrasher0@users.noreply.github.com>
pkgname=disks
pkgver=$version
pkgrel=1
pkgdesc='Drive health from SMART on one screen'
arch=(x86_64 aarch64 armv7h i686 riscv64 loong64)
url=https://github.com/eyecrasher0/disks
license=(GPL-3.0-only)
depends=(smartmontools)
makedepends=(go)
options=(!debug)
source=("\$url/releases/download/v\$pkgver/disks-\$pkgver.tar.gz")
sha256sums=('$source_sum')

build() {
  cd "disks-\$pkgver"
  CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=\$pkgver" -o disks .
}

check() {
  cd "disks-\$pkgver"
  go test ./...
}

package() {
  cd "disks-\$pkgver"
  install -Dm755 disks -t "\$pkgdir/usr/bin"
}
EOF
