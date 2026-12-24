package main

import (
	"fmt"
	"strings"
)

const (
	hoursPerYear = 8766
	// hddHours is a rough service life to compare a hard disk's age with. It is
	// a reference point, not something SMART can predict.
	hddHours = 75000
)

type level int

const (
	unknown level = iota
	good
	warning
	critical
)

func (l level) MarshalText() ([]byte, error) {
	return []byte([]string{"unknown", "ok", "warning", "critical"}[l]), nil
}

// disk is what is shown for one drive. Nil means the drive does not report it.
type disk struct {
	Device       string   `json:"device"`
	Model        string   `json:"model"`
	Serial       string   `json:"serial,omitempty"`
	Firmware     string   `json:"firmware,omitempty"`
	Kind         string   `json:"kind"`
	RPM          int      `json:"rpm,omitempty"`
	Bytes        float64  `json:"capacity_bytes,omitempty"`
	Hours        *float64 `json:"power_on_hours"`
	Cycles       *float64 `json:"power_cycles"`
	Temp         *float64 `json:"temperature_c"`
	WrittenBytes *float64 `json:"written_bytes"`
	ReadBytes    *float64 `json:"read_bytes"`
	WearPercent  *float64 `json:"wear_percent"`
	SparePercent *float64 `json:"spare_percent"`
	BadSectors   *float64 `json:"bad_sectors"`
	MediaErrors  *float64 `json:"media_errors"`
	Parks        *float64 `json:"head_parks"`
	YearsLeft    *float64 `json:"estimated_years_left"`
	Health       level    `json:"health"`
	Notes        []string `json:"notes"`
	Error        string   `json:"error,omitempty"`
}

func ptr(n num) *float64 { f := float64(n); return &f }

// raise records a finding and lowers the health to at least l.
func (d *disk) raise(l level, note string, args ...any) {
	d.Health = max(d.Health, l)
	d.Notes = append(d.Notes, fmt.Sprintf(tr(note), args...))
}

func analyze(name string, r *smartReport) disk {
	d := disk{Device: clean(name), Model: clean(r.Model), Serial: clean(r.Serial), Firmware: clean(r.Firmware),
		Kind: "disk", Bytes: float64(r.Capacity.Bytes), Notes: []string{}}
	if d.Model == "" {
		d.Model = clean(r.SCSIModel)
	}
	if r.PowerOn != nil {
		d.Hours = ptr(r.PowerOn.Hours)
	}
	if r.Cycles != nil {
		d.Cycles = ptr(*r.Cycles)
	}
	if r.Temperature != nil && r.Temperature.Current != 0 {
		d.Temp = ptr(r.Temperature.Current)
	}

	hasStatus := r.SmartStatus != nil && r.SmartStatus.Passed != nil
	hasATA := r.ATA != nil && len(r.ATA.Table) > 0
	if !hasStatus && !hasATA && r.NVMe == nil && r.SCSIDefects == nil && r.SCSICounters == nil {
		d.setKind(r)
		d.Error = tr("no_smart")
		for _, m := range r.Smartctl.Messages {
			if m.Severity == "error" {
				d.Error = clean(m.String)
				break
			}
		}
		return d
	}

	d.Health = good
	d.setKind(r)
	if hasStatus && !*r.SmartStatus.Passed {
		d.raise(critical, "smart_failed")
	}
	switch {
	case r.NVMe != nil:
		d.nvme(r)
	case hasATA:
		d.ata(r)
	default:
		d.scsi(r)
	}

	if d.WearPercent != nil {
		w := *d.WearPercent
		if w >= 100 {
			d.raise(critical, "worn_out")
		} else if w >= 90 {
			d.raise(warning, "wear_high", w)
		}
		if w > 0 && d.Hours != nil && *d.Hours > 0 {
			y := max(0, *d.Hours/hoursPerYear*(100-w)/w)
			d.YearsLeft = &y
		}
	} else if d.Kind == "hdd" && d.Hours != nil {
		y := max(0, (hddHours-*d.Hours)/hoursPerYear)
		d.YearsLeft = &y
	}
	limit := 70.0
	if d.Kind == "hdd" {
		limit = 55
	}
	if d.Temp != nil && *d.Temp >= limit {
		d.raise(warning, "hot", *d.Temp)
	}
	return d
}

func (d *disk) setKind(r *smartReport) {
	switch {
	case r.NVMe != nil || strings.EqualFold(r.Device.Protocol, "NVMe"):
		d.Kind = "nvme"
	case r.Rotation != nil && *r.Rotation == 0:
		d.Kind = "ssd"
	case r.Rotation != nil && *r.Rotation > 0:
		d.Kind, d.RPM = "hdd", int(*r.Rotation)
	case r.attr(3, "spin_up") != nil:
		// Old hard disks do not report their speed, but only they spin up.
		d.Kind = "hdd"
	}
}

func (d *disk) nvme(r *smartReport) {
	n := r.NVMe
	// An NVMe data unit is 1000 blocks of 512 bytes.
	d.WrittenBytes, d.ReadBytes = ptr(n.Written*512000), ptr(n.Read*512000)
	d.WearPercent, d.MediaErrors = ptr(n.Used), ptr(n.MediaErrors)
	if n.Spare != nil {
		d.SparePercent = ptr(*n.Spare)
	}
	if n.CriticalWarning != 0 {
		d.raise(critical, "nvme_warning", int(n.CriticalWarning))
	}
	if n.Spare != nil && n.SpareThreshold > 0 && *n.Spare <= n.SpareThreshold {
		d.raise(critical, "spare_low", float64(*n.Spare))
	}
	if n.MediaErrors > 0 {
		d.raise(warning, "media_errors", float64(n.MediaErrors))
	}
}

func (d *disk) ata(r *smartReport) {
	for _, a := range r.ATA.Table {
		if a.WhenFailed == "now" {
			d.raise(critical, "attr_failed", clean(a.Name))
		}
	}

	realloc := r.attr(5, "realloc", "retired", "bad")
	pending := r.attr(197, "pending")
	offline := r.attr(198, "uncorrect")
	if realloc != nil || pending != nil || offline != nil {
		var moved, waiting float64
		if realloc != nil {
			moved = float64(realloc.Raw.Value)
		}
		// 197 and 198 usually count the same sectors, so they are not added up.
		if pending != nil {
			waiting = float64(pending.Raw.Value)
		}
		if offline != nil {
			waiting = max(waiting, float64(offline.Raw.Value))
		}
		bad := moved + waiting
		d.BadSectors = &bad
		if moved > 0 {
			d.raise(warning, "reallocated", moved)
		}
		if waiting > 0 {
			d.raise(critical, "pending", waiting)
		}
	}
	if a := r.attr(199, "crc"); a != nil && a.Raw.Value > 0 {
		// Counted over the whole life and never reset, so it is only a hint.
		d.raise(good, "crc", float64(a.Raw.Value))
	}
	if a := r.attr(193, "load"); a != nil && d.Kind == "hdd" {
		d.Parks = ptr(a.Raw.Value)
	}

	block := float64(r.BlockSize)
	if block == 0 {
		block = 512
	}
	if v, ok := r.devStat(1, 24); ok {
		v *= block
		d.WrittenBytes = &v
	} else {
		d.WrittenBytes = r.attrBytes("write", "written")
	}
	if v, ok := r.devStat(1, 40); ok {
		v *= block
		d.ReadBytes = &v
	} else {
		d.ReadBytes = r.attrBytes("read")
	}
	if d.Kind != "hdd" {
		d.WearPercent = r.ataWear()
	}
}

// attrBytes finds the host traffic counter. Its unit depends on the vendor and
// is part of the attribute name.
func (r *smartReport) attrBytes(words ...string) *float64 {
	units := []struct {
		name string
		size float64
	}{{"lbas", 512}, {"32mib", 32 << 20}, {"gib", 1 << 30}, {"gb", 1 << 30}, {"mib", 1 << 20}}
	for _, id := range []int{241, 242, 246, 225} {
		a := r.attr(id, words...)
		if a == nil || a.Raw.Value == 0 {
			continue
		}
		name := strings.ToLower(a.Name)
		if strings.Contains(name, "nand") || strings.Contains(name, "flash") {
			continue
		}
		for _, u := range units {
			if strings.Contains(name, u.name) {
				v := float64(a.Raw.Value) * u.size
				return &v
			}
		}
	}
	return nil
}

func (r *smartReport) ataWear() *float64 {
	if r.Endurance != nil {
		return ptr(r.Endurance.Used)
	}
	if v, ok := r.devStat(7, 8); ok {
		return &v
	}
	// The normalized value of these attributes is the life left, 100 to 0.
	for _, id := range []int{231, 202, 169, 233, 177, 173} {
		a := r.attr(id, "life_left", "lifetime_remain", "life_remain", "remaining_life", "wearout", "wear_leveling", "ssd_life")
		if a != nil && a.Value <= 100 {
			return ptr(100 - a.Value)
		}
	}
	return nil
}

func (d *disk) scsi(r *smartReport) {
	if r.Endurance != nil {
		d.WearPercent = ptr(r.Endurance.Used)
	}
	if r.SCSIDefects != nil {
		d.BadSectors = ptr(*r.SCSIDefects)
		if *r.SCSIDefects > 0 {
			d.raise(warning, "reallocated", float64(*r.SCSIDefects))
		}
	}
	if c := r.SCSICounters; c != nil {
		d.WrittenBytes, d.ReadBytes = ptr(c.Write.GB*1e9), ptr(c.Read.GB*1e9)
		e := c.Read.Uncorrected + c.Write.Uncorrected + c.Verify.Uncorrected
		d.MediaErrors = ptr(e)
		if e > 0 {
			d.raise(warning, "media_errors", float64(e))
		}
	}
}

// clean drops control characters, so that a drive cannot write escape
// sequences to the terminal through its model name.
func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || (r >= 127 && r < 160) {
			return -1
		}
		return r
	}, s))
}
