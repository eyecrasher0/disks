#!/bin/sh
# Installs disks on Linux, macOS, *BSD, illumos and Solaris:
#   curl -fsSL https://raw.githubusercontent.com/eyecrasher0/disks/main/install.sh | sh
# PREFIX sets the target (default /usr/local). NO_DEPS=1 skips smartmontools.
set -eu

main() {
	os=$(uname -s | tr '[:upper:]' '[:lower:]')
	arch=$(uname -m)
	case $os in
	linux | darwin | freebsd | openbsd | netbsd | dragonfly) ;;
	sunos)
		os=solaris
		arch=amd64
		case $(uname -o 2>/dev/null || true) in illumos) os=illumos ;; esac
		;;
	*) die "unsupported system: $os" ;;
	esac
	case $arch in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64 | evbarm) arch=arm64 ;;
	armv7* | armv8l) arch=armv7 ;;
	armv6*) arch=armv6 ;;
	i?86 | x86) arch=386 ;;
	ppc64le | s390x | riscv64) ;;
	loongarch64) arch=loong64 ;;
	*) die "no automatic choice for $arch, see https://github.com/eyecrasher0/disks/releases" ;;
	esac

	file=disks_${os}_$arch.tar.gz
	base=https://github.com/eyecrasher0/disks/releases/latest/download
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	echo "Downloading $file"
	fetch "$base/$file" "$tmp/$file"
	fetch "$base/checksums.txt" "$tmp/checksums.txt"
	want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")
	got=$(checksum "$tmp/$file")
	[ -n "$want" ] && [ "$want" = "$got" ] || die "checksum mismatch for $file"
	(cd "$tmp" && gzip -dc "$file" | tar xf - disks)

	bin=${PREFIX:-/usr/local}/bin
	root=
	if [ "$(id -u)" != 0 ]; then
		for c in sudo doas pfexec; do
			if has "$c"; then root=$c && break; fi
		done
	fi
	if mkdir -p "$bin" 2>/dev/null && [ -w "$bin" ]; then as=; else as=$root; fi
	$as mkdir -p "$bin"
	$as cp "$tmp/disks" "$bin/disks.new"
	$as chmod 755 "$bin/disks.new"
	$as mv -f "$bin/disks.new" "$bin/disks"
	echo "Installed $bin/disks"

	if [ -z "${NO_DEPS:-}" ] && ! PATH=$PATH:/usr/sbin:/usr/local/sbin:/usr/pkg/sbin:/opt/homebrew/sbin has smartctl; then
		echo "Installing smartmontools"
		deps || echo "Install smartmontools 7.0 or newer yourself: disks needs its smartctl." >&2
	fi
	echo "Run: disks"
}

deps() {
	if has brew && [ "$os" = darwin ]; then brew install smartmontools
	elif has apt-get; then $root apt-get install -y smartmontools
	elif has dnf; then $root dnf install -y smartmontools
	elif has yum; then $root yum install -y smartmontools
	elif has pacman; then $root pacman -S --needed --noconfirm smartmontools
	elif has zypper; then $root zypper --non-interactive install smartmontools
	elif has apk; then $root apk add smartmontools
	elif has xbps-install; then $root xbps-install -y smartmontools
	elif has pkg_add && [ "$os" = openbsd ]; then $root pkg_add smartmontools
	elif has pkgin; then $root pkgin -y install smartmontools
	elif has pkg && { [ "$os" = freebsd ] || [ "$os" = dragonfly ]; }; then $root pkg install -y smartmontools
	else return 1
	fi
}

has() { command -v "$1" >/dev/null 2>&1; }

die() {
	echo "install.sh: $*" >&2
	exit 1
}

fetch() {
	if has curl; then curl -fsSL -o "$2" "$1"
	elif has wget; then wget -qO "$2" "$1"
	elif [ "$os" = freebsd ] || [ "$os" = dragonfly ]; then fetch_bsd "$1" "$2"
	elif has ftp; then ftp -o "$2" "$1" >/dev/null
	else die "curl or wget is needed"
	fi
}

fetch_bsd() { /usr/bin/fetch -qo "$2" "$1"; }

checksum() {
	if has sha256sum; then sha256sum "$1" | awk '{ print $1 }'
	elif has shasum; then shasum -a 256 "$1" | awk '{ print $1 }'
	elif has sha256; then sha256 -q "$1"
	elif has digest; then digest -a sha256 "$1"
	elif has cksum; then cksum -a sha256 "$1" | awk '{ print $NF }'
	elif has openssl; then openssl dgst -sha256 "$1" | awk '{ print $NF }'
	else die "no tool to check sha256"
	fi
}

main "$@"
