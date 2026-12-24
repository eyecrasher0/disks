package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func load(t *testing.T, name string) disk {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	r, err := parseReport(b)
	if err != nil {
		t.Fatal(err)
	}
	return analyze("/dev/x", r)
}

func near(t *testing.T, what string, got *float64, want float64) {
	t.Helper()
	if got == nil {
		t.Errorf("%s: not reported, want %v", what, want)
	} else if math.Abs(*got-want) > math.Abs(want)*0.01 {
		t.Errorf("%s = %v, want %v", what, *got, want)
	}
}

func TestReports(t *testing.T) {
	setLanguage("en")
	for name, want := range map[string]struct {
		kind   string
		health level
	}{
		"nvme.json":            {"nvme", good},
		"hdd-crc.json":         {"hdd", good},
		"hdd-old.json":         {"hdd", good}, // does not report its speed
		"hdd-failing.json":     {"hdd", critical},
		"ssd-samsung.json":     {"ssd", good},
		"ssd-intel-32mib.json": {"ssd", good},
		"sas.json":             {"hdd", good},
		"no-smart.json":        {"hdd", unknown},
	} {
		if d := load(t, name); d.Kind != want.kind || d.Health != want.health {
			t.Errorf("%s: %s, health %d, notes %q", name, d.Kind, d.Health, d.Notes)
		}
	}
}

func TestValues(t *testing.T) {
	d := load(t, "ssd-intel-32mib.json") // counts writes in units of 32 MiB
	near(t, "written", d.WrittenBytes, 62594010.0*(32<<20))
	near(t, "wear", d.WearPercent, 85)
	d = load(t, "ssd-samsung.json")
	near(t, "written", d.WrittenBytes, 64777770148.0*512)
	near(t, "wear", d.WearPercent, 19)
	near(t, "bad sectors", load(t, "hdd-failing.json").BadSectors, 1975+8)
}

func ata(attrs string) *smartReport {
	r, _ := parseReport([]byte(`{"rotation_rate":0,"smart_status":{"passed":true},"ata_smart_attributes":{"table":[` + attrs + `]}}`))
	return r
}

func TestAttributesAreMatchedByName(t *testing.T) {
	// The same sectors in 197 and 198 must not be counted twice.
	d := analyze("x", ata(`{"id":197,"name":"Current_Pending_Sector","raw":{"value":3}},{"id":198,"name":"Offline_Uncorrectable","raw":{"value":3}}`))
	near(t, "bad sectors", d.BadSectors, 3)
	if d.Health != critical {
		t.Error("unreadable sectors must be critical")
	}
	// Other vendors keep unrelated values under the ids of the wear attributes.
	d = analyze("x", ata(`{"id":231,"name":"Temperature_Celsius","value":60,"raw":{"value":40}},{"id":202,"name":"Exception_Mode_Status","value":100,"raw":{"value":0}}`))
	if d.WearPercent != nil {
		t.Errorf("wear %v taken from an unrelated attribute", *d.WearPercent)
	}
}

func TestNVMeProblems(t *testing.T) {
	r, _ := parseReport([]byte(`{"nvme_smart_health_information_log":{"critical_warning":4,"available_spare":5,"available_spare_threshold":10,"percentage_used":120,"data_units_written":"99999999999999999999"}}`))
	d := analyze("x", r)
	if d.Health != critical || len(d.Notes) != 3 {
		t.Errorf("health %d, notes %q", d.Health, d.Notes)
	}
	var b strings.Builder
	render(&b, []disk{d})
	if !strings.Contains(b.String(), "left 0%") {
		t.Error("remaining life must not go below zero")
	}
}

func TestCleanAndTexts(t *testing.T) {
	if got := clean(" \x1b[31mDisk\u009b\n "); got != "[31mDisk" {
		t.Errorf("clean = %q", got)
	}
	for k, v := range texts {
		if v[0] == "" || v[1] == "" || strings.Count(v[0], "%") != strings.Count(v[1], "%") {
			t.Errorf("translations of %q do not match", k)
		}
	}
}

func TestExitCode(t *testing.T) {
	for _, c := range []struct {
		want  int
		disks []disk
	}{
		{0, []disk{{Health: good}, {Error: "x"}}},
		{1, []disk{{Error: "x"}}},
		{2, []disk{{Health: good}, {Health: warning}}},
	} {
		if got := exitCode(c.disks); got != c.want {
			t.Errorf("exit code %d, want %d", got, c.want)
		}
	}
}
