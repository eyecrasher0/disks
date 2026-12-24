# disks

[English](README.md) · **Русский**

Здоровье всех дисков на одном экране: наработка, температура, объём записи, износ, битые сектора и понятный вывод. Данные SMART читаются через `smartctl`. Работает в Linux, Windows, macOS, BSD, illumos и Solaris.

```text
 ● /dev/nvme0 [NVMe] — Samsung SSD 970 EVO Plus 250GB · 250 ГБ
   Наработка:   3149 ч (~0.4 г.) | Включений: 16 | Темп.: 35°C
   Запись/Чт.:  1.01 ТБ / 1.04 ТБ | Износ: 0% (ост. 100%)
   Здоровье:    Ок | Резерв: 100% | Ошибки: 0
────────────────────────────────────────────────────────────────────────
 ● /dev/sdc [HDD 7200 rpm] — Hitachi HDS721050DLE630 · 500 ГБ
   Наработка:   65592 ч (~7.5 г.) | Включений: 86 | Темп.: 25°C
   Запись/Чт.:  н/д / н/д | Парковок: 6244
   Здоровье:    КРИТИЧНО | Битых: 1983 | До 75k ч: ~1.1 г.
   ! диск не прошёл собственную проверку SMART
   ! Reallocated_Sector_Ct ниже допустимого порога
   ! переназначенные сектора: 1975
   ! нечитаемые сектора: 8
```

## Установка

| Система | Команда |
| --- | --- |
| Linux, macOS, BSD | `curl -fsSL https://raw.githubusercontent.com/eyecrasher0/disks/main/install.sh \| sh` |
| Windows (PowerShell) | `irm https://raw.githubusercontent.com/eyecrasher0/disks/main/install.ps1 \| iex` |
| Homebrew | `brew tap eyecrasher0/disks https://github.com/eyecrasher0/disks`<br>`brew install eyecrasher0/disks/disks` |
| Scoop | `scoop bucket add disks https://github.com/eyecrasher0/disks`<br>`scoop install disks/disks` |
| Go | `go install github.com/eyecrasher0/disks@latest` |

В [последнем релизе](https://github.com/eyecrasher0/disks/releases/latest) есть пакеты `.deb`, `.rpm`, `.apk` (Alpine) и для Arch Linux, а также архивы для всех платформ. `PKGBUILD` лежит в [`packaging/aur`](packaging/aur).

Нужен [smartmontools](https://www.smartmontools.org/) 7.0 или новее. Скрипты установки и пакеты ставят его сами; при `go install` или установке из архива поставьте его отдельно.

## Запуск

```sh
disks                  # все диски
disks /dev/sda         # только этот
disks --json           # для скриптов
disks --lang ru        # язык; по умолчанию берётся из системы
disks --help
```

Для SMART нужны права администратора. В Linux, macOS и BSD программа запускает `smartctl` через `sudo` или `doas` и может спросить пароль. В Windows откройте терминал от имени администратора.

Код выхода: 0 — всё хорошо, 1 — ошибка, 2 — диск требует внимания. Удобно для cron и мониторинга.

## Что значит вывод

- **КРИТИЧНО**: диск не прошёл собственную проверку, есть нечитаемые сектора, кончаются резервные блоки или исчерпан ресурс записи. Сделайте копию данных.
- **Внимание**: есть переназначенные сектора, неисправленные ошибки, износ от 90% или перегрев.
- **Ок**: ничего из этого нет. Ошибки кабеля (CRC) только упоминаются: этот счётчик никогда не сбрасывается.

Остаток по износу рассчитан на прежний темп записи. Возраст жёстких дисков просто сравнивается с 75 000 часов. Поломку это не предсказывает, поэтому делайте резервные копии.

Некоторые USB-переходники, RAID-контроллеры и виртуальные машины не передают SMART; такие диски показываются без данных.

## Сборка

```sh
go build .
go test .
```

Лицензия: [GPL-3.0](LICENSE).
