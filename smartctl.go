package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type target struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// smartctl runs the program with the rights that reading SMART needs.
type smartctl struct{ prefix []string }

func findSmartctl() (*smartctl, error) {
	path := os.Getenv("DISKS_SMARTCTL")
	if path == "" {
		path, _ = exec.LookPath("smartctl")
	}
	if path == "" {
		// The administrator's directories are often missing from a user's PATH.
		dirs := []string{"/usr/sbin", "/usr/local/sbin", "/sbin", "/opt/homebrew/sbin", "/opt/homebrew/bin",
			"/usr/local/bin", "/opt/local/sbin", "/usr/pkg/sbin", "/opt/ooce/sbin", "/opt/csw/sbin"}
		name := "smartctl"
		if runtime.GOOS == "windows" {
			name, dirs = "smartctl.exe", nil
			for _, v := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
				if p := os.Getenv(v); p != "" {
					dirs = append(dirs, filepath.Join(p, "smartmontools", "bin"))
				}
			}
		}
		for _, dir := range dirs {
			if p := filepath.Join(dir, name); isFile(p) {
				path = p
				break
			}
		}
	}
	if path == "" {
		return nil, errors.New(tr("no_smartctl") + "\n  " + installHint())
	}
	s := &smartctl{prefix: []string{path}}
	if !isAdmin() && runtime.GOOS != "windows" {
		for _, tool := range []string{"sudo", "doas", "pfexec"} {
			if p, err := exec.LookPath(tool); err == nil {
				s.prefix = []string{p, path}
				break
			}
		}
	}
	return s, nil
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// run returns the JSON output. The exit status is a bit mask that is also set
// for failing drives, so output is what tells success.
func (s *smartctl) run(args ...string) ([]byte, error) {
	all := append(append([]string{}, s.prefix[1:]...), args...)
	cmd := exec.Command(s.prefix[0], all...)
	cmd.Stdin, cmd.Stderr = os.Stdin, os.Stderr
	out, err := cmd.Output()
	if len(out) > 0 && json.Valid(out) {
		return out, nil
	}
	if len(out) > 0 {
		return nil, errors.New(tr("old"))
	}
	if err == nil {
		err = errors.New(tr("old"))
	} else if !isAdmin() {
		err = errors.New(tr("root") + " (" + err.Error() + ")")
	}
	return nil, err
}

func (s *smartctl) scan(all bool) ([]target, error) {
	out, err := s.run("--scan", "-j")
	if err != nil {
		return nil, err
	}
	var list struct {
		Devices []target `json:"devices"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, err
	}
	var found []target
	seen := map[target]bool{}
	for _, t := range list.Devices {
		if seen[t] || (!all && isRemovable(t.Name)) {
			continue
		}
		seen[t] = true
		found = append(found, t)
	}
	return found, nil
}

// query reads all drives at once: a sleeping one takes seconds to spin up.
func (s *smartctl) query(targets []target) []disk {
	disks := make([]disk, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			args := []string{"-a", "-l", "devstat", "-j"}
			// The scan reports SATA drives as "scsi" too. Without -d, smartctl
			// finds out which one it is.
			if t.Type != "" && t.Type != "scsi" {
				args = append(args, "-d", t.Type)
			}
			name := displayName(t)
			out, err := s.run(append(args, t.Name)...)
			var r *smartReport
			if err == nil {
				r, err = parseReport(out)
			}
			if err != nil {
				disks[i] = disk{Device: name, Kind: "disk", Notes: []string{}, Error: clean(err.Error())}
				return
			}
			disks[i] = analyze(name, r)
		}()
	}
	wg.Wait()
	return disks
}

func displayName(t target) string {
	name := t.Name
	if strings.HasPrefix(name, "IOService:") { // macOS registry path
		name = name[strings.LastIndexAny(name, "/:")+1:]
	}
	if strings.Contains(t.Type, ",") { // a drive behind a RAID controller
		name += " (" + t.Type + ")"
	}
	return name
}

// isRemovable tells flash drives and card readers, on Linux only.
func isRemovable(dev string) bool {
	b, err := os.ReadFile("/sys/block/" + filepath.Base(dev) + "/removable")
	return err == nil && strings.TrimSpace(string(b)) == "1"
}

func installHint() string {
	switch runtime.GOOS {
	case "windows":
		return "winget install smartmontools.smartmontools"
	case "darwin":
		return "brew install smartmontools"
	case "freebsd", "dragonfly":
		return "pkg install smartmontools"
	case "openbsd":
		return "pkg_add smartmontools"
	case "netbsd":
		return "pkgin install smartmontools"
	case "linux":
		for _, m := range [][2]string{{"apt", "apt install"}, {"dnf", "dnf install"}, {"pacman", "pacman -S"},
			{"zypper", "zypper install"}, {"apk", "apk add"}, {"xbps-install", "xbps-install"}, {"emerge", "emerge"}} {
			if _, err := exec.LookPath(m[0]); err == nil {
				return "sudo " + m[1] + " smartmontools"
			}
		}
	}
	return "https://www.smartmontools.org/wiki/Download"
}
