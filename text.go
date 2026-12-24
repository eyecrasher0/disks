package main

import (
	"os"
	"strings"
)

var russian bool

// setLanguage picks the output language: an explicit choice, then the locale.
func setLanguage(choice string) {
	if choice == "" {
		for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
			if choice = os.Getenv(v); choice != "" {
				break
			}
		}
	}
	if choice == "" {
		choice = systemLanguage()
	}
	russian = strings.HasPrefix(strings.ToLower(choice), "ru")
}

func tr(key string) string {
	t, ok := texts[key]
	if !ok {
		return key
	}
	if russian {
		return t[1]
	}
	return t[0]
}

var texts = map[string][2]string{
	"title":   {"DRIVE HEALTH SUMMARY (SMART) — DRIVES: %d", "СВОДКА ЗДОРОВЬЯ НАКОПИТЕЛЕЙ (SMART) — ДИСКОВ: %d"},
	"unknown": {"Unknown model", "Неизвестная модель"},
	"na":      {"n/a", "н/д"},

	"usage":    {"Usage:", "Наработка:"},
	"hours":    {"%s h (~%.1f y)", "%s ч (~%.1f г.)"},
	"cycles":   {"Power-ons: %s", "Включений: %s"},
	"temp":     {"Temp.: %s", "Темп.: %s"},
	"traffic":  {"Data W/R:", "Запись/Чт.:"},
	"wear":     {"Wear: %s (left %.0f%%)", "Износ: %s (ост. %.0f%%)"},
	"wear_na":  {"Wear: n/a", "Износ: н/д"},
	"parks":    {"Head parks: %s", "Парковок: %s"},
	"health":   {"Health:", "Здоровье:"},
	"ok":       {"OK", "Ок"},
	"warning":  {"Warning", "Внимание"},
	"critical": {"CRITICAL", "КРИТИЧНО"},
	"bad":      {"Bad sectors: %s", "Битых: %s"},
	"errors":   {"Errors: %s", "Ошибки: %s"},
	"spare":    {"Spare: %.0f%%", "Резерв: %.0f%%"},
	"left":     {"By wear: %s y left", "По износу: ещё %s г."},
	"left_hdd": {"To %dk h: %s y", "До %dk ч: %s г."},
	"past_hdd": {"Older than %dk h", "Старше %dk ч"},
	"tb":       {"TB", "ТБ"},
	"gb":       {"GB", "ГБ"},
	"summary":  {"Total: OK %d · warnings %d · critical %d · no data %d", "Итог: ок %d · внимание %d · критично %d · нет данных %d"},
	"backup":   {"Back up the data from the drives marked CRITICAL now.", "Сделайте копию данных с дисков с пометкой КРИТИЧНО прямо сейчас."},

	"smart_failed": {"the drive's own SMART check failed", "диск не прошёл собственную проверку SMART"},
	"nvme_warning": {"NVMe critical warning 0x%02x", "критическое предупреждение NVMe 0x%02x"},
	"spare_low":    {"spare blocks are running out: %.0f%%", "заканчиваются резервные блоки: %.0f%%"},
	"media_errors": {"uncorrected errors: %.0f", "неисправленные ошибки: %.0f"},
	"attr_failed":  {"%s is below its threshold", "%s ниже допустимого порога"},
	"reallocated":  {"reallocated sectors: %.0f", "переназначенные сектора: %.0f"},
	"pending":      {"unreadable sectors: %.0f", "нечитаемые сектора: %.0f"},
	"crc":          {"cable (CRC) errors over its life: %.0f", "ошибки кабеля (CRC) за всё время: %.0f"},
	"worn_out":     {"rated endurance is used up", "заявленный ресурс записи исчерпан"},
	"wear_high":    {"wear is high: %.0f%%", "большой износ: %.0f%%"},
	"hot":          {"hot: %.0f°C", "перегрев: %.0f°C"},
	"no_smart":     {"The drive or its adapter does not report SMART data", "Диск или его переходник не отдаёт данные SMART"},

	"no_smartctl": {"smartctl was not found. Install smartmontools 7.0 or newer:", "Не найден smartctl. Установите smartmontools 7.0 или новее:"},
	"old":         {"smartctl gave no JSON output; smartmontools 7.0 or newer is needed", "smartctl не выдал JSON; нужен smartmontools 7.0 или новее"},
	"no_disks":    {"No drives with SMART support were found.", "Не найдено дисков с поддержкой SMART."},
	"root":        {"Run the program as administrator (root) to read SMART data.", "Для чтения SMART запустите программу от имени администратора (root)."},
	"enter":       {"Press Enter to close…", "Нажмите Enter, чтобы закрыть…"},
	"both":        {"--file and device names cannot be used together", "--file нельзя совмещать с именами дисков"},
	"help": {`disks %s — drive health from SMART in one screen

Usage: disks [options] [device ...]

Without devices, all drives are shown, except removable ones on Linux.

  -a, --all        include removable drives (Linux)
  -j, --json       print JSON
      --lang LANG  en or ru (default: system language)
      --no-color   no colors (also: NO_COLOR=1)
      --file FILE  read a saved "smartctl -a -j" report ("-" for stdin)
      --version    print the version
  -h, --help       print this help

DISKS_SMARTCTL sets the path to smartctl.
Exit code: 0 all fine, 1 error, 2 a drive needs attention.
`, `disks %s — здоровье накопителей по SMART на одном экране

Запуск: disks [параметры] [диск ...]

Без указания дисков показываются все, кроме съёмных в Linux.

  -a, --all        показать и съёмные диски (Linux)
  -j, --json       вывести JSON
      --lang LANG  en или ru (по умолчанию язык системы)
      --no-color   без цвета (также NO_COLOR=1)
      --file FILE  разобрать сохранённый отчёт "smartctl -a -j" ("-" — stdin)
      --version    показать версию
  -h, --help       показать эту справку

DISKS_SMARTCTL задаёт путь к smartctl.
Код выхода: 0 — всё хорошо, 1 — ошибка, 2 — диск требует внимания.
`},
}
