package main

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
)

func TestWizardChoices(t *testing.T) {
	choices := []string{"-bluetooth", "", "-printing"}
	for _, input := range []string{"2", "1 2", "0", "4", "-confirm", "11", "cups"} {
		if _, e := wizardOptions(input, choices); e == nil {
			t.Fatal(input)
		}
	}
	for input, want := range map[string][]string{"": nil, "1 3,1": {"-bluetooth", "-printing"}, "3": {"-printing"}} {
		got, e := wizardOptions(input, choices)
		if e != nil || !slices.Equal(got, want) {
			t.Fatal(input, got, e)
		}
	}
}
func TestUsageDelta(t *testing.T) {
	a, b, c := 100, 80, 150
	d := compareUsage(cleanupUsage{&a, &a}, cleanupUsage{&b, &c})
	if *d.Delta.AvailableRAMMiB != -20 || *d.Delta.FreeUsrMiB != 50 {
		t.Fatal(d)
	}
	if compareUsage(cleanupUsage{}, d.Before).Delta.FreeUsrMiB != nil {
		t.Fatal("unknown usage reported as zero")
	}
}
func TestPrintingCleanup(t *testing.T) {
	for _, mode := range []string{"ok", "process", "socket", "path", "late", "spool", "temporary", "link", "unknown", "wrong-selection", "dependency"} {
		t.Run(mode, func(t *testing.T) {
			const keep = "base 1\nlibcups 1\nopenssh 1\nmodemmanager 1\navahi 1\nsddm 1\njdk17-openjdk 1\n"
			const remove = "cups 1\ncups-filters 1\n"
			root := fstest.MapFS{"proc/1/comm": {Data: []byte("systemd")}, "var/spool/cups/tmp": {Mode: 0755 | fs.ModeDir}}
			switch mode {
			case "process":
				root["proc/2/comm"] = &fstest.MapFile{Data: []byte("cupsd")}
			case "spool":
				root["var/spool/cups/d0001-001"] = &fstest.MapFile{}
			case "temporary":
				root["var/spool/cups/tmp/print"] = &fstest.MapFile{}
			case "link":
				root["var/spool/cups"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("/tmp")}
			}
			writes := 0
			late := false
			run := func(interactive bool, cmd string, args ...string) (string, error) {
				if cmd == systemctl && !interactive {
					if mode == "unknown" {
						return "", errors.New("no bus")
					}
					if args[0] == "list-unit-files" {
						if mode == "path" {
							return "cups.path enabled disabled", nil
						}
						return "cups.service disabled disabled\nsshd.service enabled enabled", nil
					}
					if args[0] == "list-units" && args[1] == "--no-pager" {
						if mode == "socket" || mode == "late" && late {
							return "cups.socket loaded active listening", nil
						}
						return "cups.service loaded inactive dead\nsshd.service loaded active running", nil
					}
					if args[0] == "list-units" {
						late = true
						return "", nil
					}
				}
				if cmd != pacman {
					t.Fatal(cmd)
				}
				if !interactive && slices.Equal(args, []string{"-Q"}) {
					if writes > 0 {
						return keep, nil
					}
					return keep + remove, nil
				}
				if !interactive && slices.Equal(args, []string{"-Rp", "--print-format", "%n %v", "cups", "cups-filters"}) {
					if mode == "dependency" {
						return "", errors.New("other depends on cups")
					}
					return remove, nil
				}
				if interactive && slices.Equal(args, []string{"-R", "cups", "cups-filters"}) {
					writes++
					return "", nil
				}
				t.Fatal(args)
				return "", nil
			}
			c := cleanupChoice{Printing: true}
			p, e := cleanPackages(run, root, "fixture", c, "")
			if writes != 0 {
				t.Fatal("preview wrote")
			}
			if mode == "dependency" || mode == "unknown" {
				if e == nil {
					t.Fatal("unsafe plan")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if mode == "process" || mode == "socket" || mode == "path" {
				if p.Confirm != "" || len(p.Active) == 0 {
					t.Fatal(p)
				}
				return
			}
			if p.Confirm == "" {
				t.Fatal("expected plan")
			}
			if mode == "wrong-selection" {
				c.Audio = true
			}
			result, e := cleanPackages(run, root, "fixture", c, p.Confirm)
			if mode == "ok" {
				if e != nil || writes != 1 || !result.Applied || result.Comparison == nil || result.Confirm != "" {
					t.Fatal(result, e)
				}
			} else if e == nil || writes != 0 {
				t.Fatal(mode, result, e)
			}
		})
	}
}

func TestWizardFromAudit(t *testing.T) {
	r := auditReport{PackagesRead: true, Groups: []auditGroup{
		{option: "-bluetooth", Packages: []string{"bluez 1"}, Preview: "ready"},
		{option: "-audio", Packages: []string{"pipewire 1"}, Processes: []string{"pipewire"}},
		{option: "-printing", Packages: []string{"cups 1"}, Preview: "ready"},
		{Name: "Rede", Packages: []string{"openssh 1"}},
	}}
	for _, key := range []string{"2", "4", "1 2 3"} {
		if _, e := chooseCleanup(r, func(string) string { return key }); e == nil {
			t.Fatal(key)
		}
	}
	got, e := chooseCleanup(r, func(string) string { return "1 3" })
	if e != nil || !slices.Equal(got, []string{"-bluetooth", "-printing"}) {
		t.Fatal(got, e)
	}
	r.PackagesRead = false
	got, e = chooseCleanup(r, func(string) string { t.Fatal("asked without inventory"); return "" })
	if e != nil || len(got) > 0 {
		t.Fatal(got, e)
	}
}
