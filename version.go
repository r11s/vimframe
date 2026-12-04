// version.go: the version number and what tells one build from another.

package main

import "strings"

// version is the version number of vimframe, it is only here.
const version = "0.2.0"

// built is the date and time of the build and commit the commit it was built
// from, with a "+" if files were changed since then. The build scripts set both
// (buildinfo.sh, option -X of the linker); with a plain "go build" they are
// empty.
var built, commit string

// describe puts the version number, the time of the build and the commit
// together: "0.2.0 · 2026-12-04 14:32 · 27c3251+". Parts that are not known
// are left out.
func describe(version, built, commit string) string {
	parts := []string{version}
	for _, part := range []string{built, commit} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

// Version is shown by the dialog "About vimframe": the version number, and
// which build it is.
func (s *TerminalService) Version() string { return describe(version, built, commit) }
