// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The lists name every value the rules answer for the real names, and every
// kind an extension has.
func TestValuesCoverTheAnswers(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(namesFile)
	if err != nil {
		t.Fatal(err)
	}
	classes, kinds, formats, oses, arches := Classes(), Kinds(), Formats(), OSes(), Arches()
	for line := range strings.Lines(string(data)) {
		name := strings.TrimSpace(line[strings.LastIndex(line, "\t")+1:])
		a := Classify(name)
		if !slices.Contains(classes, a.Class) || !slices.Contains(kinds, a.Kind) {
			t.Errorf("%s: class %q or kind %q is not listed", name, a.Class, a.Kind)
		}
		if a.Format != "" && !slices.Contains(formats, a.Format) {
			t.Errorf("%s: format %q is not listed", name, a.Format)
		}
		if a.OS != "" && !slices.Contains(oses, a.OS) {
			t.Errorf("%s: operating system %q is not listed", name, a.OS)
		}
		if a.Arch != "" && !slices.Contains(arches, a.Arch) {
			t.Errorf("%s: architecture %q is not listed", name, a.Arch)
		}
	}
	for kind := range extensions {
		if !slices.Contains(kinds, kind) {
			t.Errorf("kind %q is not listed", kind)
		}
	}
}

// A format goes by one name: the aliases are not listed.
func TestFormats(t *testing.T) {
	t.Parallel()
	formats := Formats()
	for name, want := range map[string]bool{"deb": true, "tar.gz": true, "tgz": false, "": false} {
		if got := slices.Contains(formats, name); got != want {
			t.Errorf("Formats() has %q = %v, want %v", name, got, want)
		}
	}
	if !slices.IsSorted(formats) || len(slices.Compact(slices.Clone(formats))) != len(formats) {
		t.Error("Formats() is not sorted or repeats a value")
	}
}
