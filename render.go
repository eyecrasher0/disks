package main

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

const width = 72

var color bool

func paint(code, s string) string {
	if !color {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

const (
	bold   = "1"
	red    = "1;31"
	green  = "1;32"
	yellow = "1;33"
	purple = "1;35"
	cyan   = "1;36"
)

func render(w io.Writer, disks []disk) {
	fmt.Fprintf(w, "\n%s\n %s\n%s\n", strings.Repeat("═", width),
		paint(bold, fmt.Sprintf(tr("title"), len(disks))), strings.Repeat("═", width))
	var count [4]int
	for _, d := range disks {
		count[d.Health]++
		renderDisk(w, d)
		fmt.Fprintln(w, strings.Repeat("─", width))
	}
	if len(disks) > 1 {
		fmt.Fprintf(w, " "+tr("summary")+"\n", count[good], count[warning], count[critical], count[unknown])
	}
	if count[critical] > 0 {
		fmt.Fprintln(w, " "+paint(red, tr("backup")))
	}
	fmt.Fprintln(w)
}

func renderDisk(w io.Writer, d disk) {
	model := d.Model
	if model == "" {
		model = tr("unknown")
	}
	size := ""
	if d.Bytes > 0 {
		size = " · " + bytesText(d.Bytes)
	}
	fmt.Fprintf(w, " %s %s — %s%s\n", paint(cyan, "● "+d.Device), kindText(d), paint(bold, model), size)
	if d.Error != "" {
		line(w, "health", paint(yellow, d.Error))
		return
	}

	hours := tr("na")
	if d.Hours != nil {
		hours = fmt.Sprintf(tr("hours"), count(d.Hours), *d.Hours/hoursPerYear)
	}
	temp := tr("na")
	if d.Temp != nil {
		temp = fmt.Sprintf("%.0f°C", *d.Temp)
	}
	line(w, "usage", hours, fmt.Sprintf(tr("cycles"), count(d.Cycles)), fmt.Sprintf(tr("temp"), temp))

	traffic := []string{paint(yellow, optBytes(d.WrittenBytes)) + " / " + optBytes(d.ReadBytes)}
	if d.WearPercent != nil {
		c := green
		if *d.WearPercent >= 90 {
			c = red
		} else if *d.WearPercent >= 70 {
			c = yellow
		}
		traffic = append(traffic, fmt.Sprintf(tr("wear"), paint(c, fmt.Sprintf("%.0f%%", *d.WearPercent)), max(0, 100-*d.WearPercent)))
	} else if d.Kind == "ssd" {
		traffic = append(traffic, tr("wear_na"))
	}
	if d.Parks != nil {
		traffic = append(traffic, fmt.Sprintf(tr("parks"), count(d.Parks)))
	}
	line(w, "traffic", traffic...)

	status := map[level]string{good: paint(green, tr("ok")), warning: paint(yellow, tr("warning")), critical: paint(red, tr("critical"))}[d.Health]
	health := []string{status}
	if d.BadSectors != nil {
		health = append(health, fmt.Sprintf(tr("bad"), count(d.BadSectors)))
	}
	if d.SparePercent != nil {
		health = append(health, fmt.Sprintf(tr("spare"), *d.SparePercent))
	}
	if d.MediaErrors != nil {
		health = append(health, fmt.Sprintf(tr("errors"), count(d.MediaErrors)))
	}
	if d.YearsLeft != nil {
		years := fmt.Sprintf("~%.1f", *d.YearsLeft)
		if *d.YearsLeft > 50 {
			years = ">50"
		}
		if d.WearPercent != nil {
			health = append(health, fmt.Sprintf(tr("left"), years))
		} else if *d.YearsLeft == 0 {
			health = append(health, fmt.Sprintf(tr("past_hdd"), hddHours/1000))
		} else {
			health = append(health, fmt.Sprintf(tr("left_hdd"), hddHours/1000, years))
		}
	}
	line(w, "health", health...)
	c := map[level]string{good: bold, warning: yellow, critical: red}[d.Health]
	for _, n := range d.Notes {
		fmt.Fprintf(w, "   %s %s\n", paint(c, "!"), n)
	}
}

func line(w io.Writer, label string, parts ...string) {
	l := tr(label)
	fmt.Fprintf(w, "   %s%s %s\n", l, strings.Repeat(" ", max(0, 12-utf8.RuneCountInString(l))), strings.Join(parts, " | "))
}

func kindText(d disk) string {
	switch d.Kind {
	case "nvme":
		return paint(purple, "[NVMe]")
	case "ssd":
		return paint(cyan, "[SSD]")
	case "hdd":
		if d.RPM > 0 {
			return paint(yellow, fmt.Sprintf("[HDD %d rpm]", d.RPM))
		}
		return paint(yellow, "[HDD]")
	}
	return "[DISK]"
}

func count(v *float64) string {
	if v == nil {
		return tr("na")
	}
	return fmt.Sprintf("%.0f", *v)
}

func optBytes(v *float64) string {
	if v == nil {
		return tr("na")
	}
	return bytesText(*v)
}

func bytesText(b float64) string {
	if b >= 1e12 {
		return fmt.Sprintf("%.2f %s", b/1e12, tr("tb"))
	}
	return fmt.Sprintf("%.0f %s", b/1e9, tr("gb"))
}
