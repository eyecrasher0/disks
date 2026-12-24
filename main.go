// Command disks shows the health of all drives on one screen, from SMART data.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
)

// version is set by the release build.
var version = ""

func main() {
	code := run(os.Args[1:])
	if ownConsole() {
		fmt.Print(tr("enter"))
		fmt.Scanln()
	}
	os.Exit(code)
}

func run(args []string) int {
	fs := flag.NewFlagSet("disks", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var all, asJSON, noColor, showVersion bool
	var lang, file string
	fs.BoolVar(&all, "all", false, "")
	fs.BoolVar(&all, "a", false, "")
	fs.BoolVar(&asJSON, "json", false, "")
	fs.BoolVar(&asJSON, "j", false, "")
	fs.BoolVar(&noColor, "no-color", false, "")
	fs.BoolVar(&showVersion, "version", false, "")
	fs.StringVar(&lang, "lang", "", "")
	fs.StringVar(&file, "file", "", "")
	err := fs.Parse(args)
	setLanguage(lang)
	switch {
	case err == flag.ErrHelp:
		fmt.Printf(tr("help"), programVersion())
		return 0
	case err != nil:
		return fail(err)
	case showVersion:
		fmt.Println("disks", programVersion())
		return 0
	case file != "" && fs.NArg() > 0:
		return fail(fmt.Errorf("%s", tr("both")))
	}

	var disks []disk
	if file != "" {
		disks, err = fromFile(file)
	} else {
		disks, err = fromDrives(fs.Args(), all)
	}
	if err != nil {
		return fail(err)
	}

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		err = enc.Encode(disks)
	} else {
		st, serr := os.Stdout.Stat()
		terminal := serr == nil && st.Mode()&os.ModeCharDevice != 0
		color = terminal && !noColor && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && enableColor(os.Stdout.Fd())
		render(os.Stdout, disks)
	}
	if err != nil {
		return fail(err)
	}
	return exitCode(disks)
}

func exitCode(disks []disk) int {
	readable := false
	for _, d := range disks {
		if d.Health >= warning {
			return 2
		}
		readable = readable || d.Error == ""
	}
	if !readable {
		if !isAdmin() && runtime.GOOS == "windows" {
			fmt.Fprintln(os.Stderr, tr("root"))
		}
		return 1
	}
	return 0
}

func fromFile(name string) ([]disk, error) {
	in := os.Stdin
	if name != "-" {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		in = f
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	r, err := parseReport(b)
	if err != nil {
		return nil, err
	}
	device := r.Device.Name
	if device == "" {
		device = name
	}
	return []disk{analyze(device, r)}, nil
}

func fromDrives(names []string, all bool) ([]disk, error) {
	s, err := findSmartctl()
	if err != nil {
		return nil, err
	}
	// The scan also asks for the password once, before the parallel queries.
	targets, err := s.scan(all || len(names) > 0)
	if err != nil {
		return nil, err
	}
	if len(names) > 0 {
		known := targets
		targets = nil
		for _, n := range names {
			matched := false
			for _, t := range known {
				if t.Name == n || displayName(t) == n {
					targets, matched = append(targets, t), true
				}
			}
			if !matched {
				if n == "" || n[0] == '-' { // never let a name become a smartctl option
					return nil, fmt.Errorf("%q?", n)
				}
				targets = append(targets, target{Name: n})
			}
		}
	}
	if len(targets) == 0 {
		msg := tr("no_disks")
		if !isAdmin() {
			msg += "\n" + tr("root")
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return s.query(targets), nil
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "disks:", err)
	return 1
}

func programVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}
