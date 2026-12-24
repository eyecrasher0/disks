# disks

**English** · [Русский](README.ru.md)

The health of all your drives on one screen: age, temperature, data written, wear, bad sectors and a clear verdict. It reads SMART through `smartctl` and runs on Linux, Windows, macOS, the BSDs, illumos and Solaris.

```text
 ● /dev/nvme0 [NVMe] — Samsung SSD 970 EVO Plus 250GB · 250 GB
   Usage:       3149 h (~0.4 y) | Power-ons: 16 | Temp.: 35°C
   Data W/R:    1.01 TB / 1.04 TB | Wear: 0% (left 100%)
   Health:      OK | Spare: 100% | Errors: 0
────────────────────────────────────────────────────────────────────────
 ● /dev/sdc [HDD 7200 rpm] — Hitachi HDS721050DLE630 · 500 GB
   Usage:       65592 h (~7.5 y) | Power-ons: 86 | Temp.: 25°C
   Data W/R:    n/a / n/a | Head parks: 6244
   Health:      CRITICAL | Bad sectors: 1983 | To 75k h: ~1.1 y
   ! the drive's own SMART check failed
   ! Reallocated_Sector_Ct is below its threshold
   ! reallocated sectors: 1975
   ! unreadable sectors: 8
```

## Install

| System | Command |
| --- | --- |
| Linux, macOS, BSD | `curl -fsSL https://raw.githubusercontent.com/eyecrasher0/disks/main/install.sh \| sh` |
| Windows (PowerShell) | `irm https://raw.githubusercontent.com/eyecrasher0/disks/main/install.ps1 \| iex` |
| Homebrew | `brew tap eyecrasher0/disks https://github.com/eyecrasher0/disks`<br>`brew install eyecrasher0/disks/disks` |
| Scoop | `scoop bucket add disks https://github.com/eyecrasher0/disks`<br>`scoop install disks/disks` |
| Go | `go install github.com/eyecrasher0/disks@latest` |

The [latest release](https://github.com/eyecrasher0/disks/releases/latest) also has `.deb`, `.rpm`, `.apk` (Alpine) and Arch Linux packages, and plain archives for every platform. A `PKGBUILD` is in [`packaging/aur`](packaging/aur).

The program needs [smartmontools](https://www.smartmontools.org/) 7.0 or newer. The install scripts and packages add it for you; with `go install` or a plain archive, install it yourself.

## Use

```sh
disks                  # all drives
disks /dev/sda         # only this one
disks --json           # for scripts
disks --lang ru        # Russian; the system language is the default
disks --help
```

SMART needs administrator rights. On Linux, macOS and BSD the program runs `smartctl` through `sudo` or `doas` and may ask for your password. On Windows, open the terminal as administrator.

The exit code is 0 when all is fine, 1 on an error and 2 when a drive needs attention, so it can be used in cron or monitoring.

## What the verdict means

- **CRITICAL**: the drive fails its own check, has unreadable sectors, runs out of spare blocks or has used up its rated endurance. Back up the data.
- **Warning**: reallocated sectors, uncorrected errors, wear of 90% or more, or a high temperature.
- **OK**: none of these. Cable (CRC) errors are only mentioned, because the counter never resets.

The time left by wear assumes you keep writing at the same rate. For hard disks, the program only compares the age with 75,000 hours. Neither predicts a failure, so keep backups.

Some USB adapters, RAID controllers and virtual machines do not pass SMART through; such drives are listed without data.

## Build

```sh
go build .
go test .
```

License: [GPL-3.0](LICENSE).
