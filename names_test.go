// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"flag"
	"os"
	"slices"
	"strings"
	"testing"
)

const namesFile = "testdata/names.tsv"

var update = flag.Bool("update", false, "write what the rules answer now to "+namesFile)

// TestNames holds the rules to the names of real release files. A change
// of rule that changes any answer fails here until the file is updated
// (go test -run TestNames -update) and its diff reviewed.
func TestNames(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(namesFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 6 {
			t.Fatalf("%s:%d: %d fields, want class, kind, os, arch, project and name", namesFile, i+1, len(fields))
		}
		project, name := fields[4], fields[5]
		a := Classify(name)
		got := strings.Join([]string{string(a.Class), string(a.Kind), orDash(a.OS), orDash(a.Arch), project, name}, "\t")
		if !*update && got != line {
			t.Errorf("%s:%d: %s\n got %s %s %s/%s\nwant %s %s %s/%s", namesFile, i+1, name,
				a.Class, a.Kind, orDash(a.OS), orDash(a.Arch), fields[0], fields[1], fields[2], fields[3])
		}
		out = append(out, got)
	}
	if *update {
		slices.Sort(out)
		if err := os.WriteFile(namesFile, []byte(strings.Join(out, "\n")+"\n"), 0o600); err != nil { //nolint:gosec // the path is a constant
			t.Fatal(err)
		}
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
