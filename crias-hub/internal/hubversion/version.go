// Package hubversion identifies the Hub independently of Crias-Server releases.
package hubversion

import "runtime/debug"

const Candidate = "C03 RC7-dev"

// String includes the source revision so two builds of a candidate can be
// distinguished even on a machine without Git.
func String(program string) string {
	rev := "unknown"
	dirty := false
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
	}
	if dirty {
		rev += "-dirty"
	}
	return program + " " + Candidate + " " + rev
}
