// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestSelectorMatch(t *testing.T) {
	t.Parallel()
	names := []string{
		"tool-linux-amd64", "tool-linux-arm64.tgz", "tool-darwin-universal.tar.gz", "tool-win64.exe",
		"tool_1.0_amd64.deb", "composer.phar", "cert-manager.yaml", "checksums.txt",
		"ghcr.io/acme/tool:v1", "pkg:github/acme/tool@v1#Tool%2Barm64.rpm",
	}
	for title, tc := range map[string]struct {
		selector *Selector
		want     []string
	}{
		"nothing set":            {&Selector{}, names},
		"no selector":            {nil, names},
		"a class":                {&Selector{Classes: []Class{NotSoftware}}, []string{"checksums.txt"}},
		"any value of a field":   {&Selector{Classes: []Class{NotSoftware, Unknown}}, []string{"cert-manager.yaml", "checksums.txt"}},
		"a kind":                 {&Selector{Kinds: []Kind{KindContainerImage}}, []string{"ghcr.io/acme/tool:v1"}},
		"every field":            {&Selector{Kinds: []Kind{KindPackage}, OSes: []string{"linux"}, Arches: []string{"amd64"}}, []string{"tool_1.0_amd64.deb"}},
		"a format by its alias":  {&Selector{Formats: []string{".TGZ"}}, []string{"tool-linux-arm64.tgz", "tool-darwin-universal.tar.gz"}},
		"a platform by its name": {&Selector{OSes: []string{"macOS", "Windows"}}, []string{"tool-darwin-universal.tar.gz", "tool-win64.exe"}},
		"an arch by its alias":   {&Selector{Arches: []string{"aarch64"}}, []string{"tool-linux-arm64.tgz", "pkg:github/acme/tool@v1#Tool%2Barm64.rpm"}},
		"no arch in the name": {
			&Selector{Classes: []Class{Software}, Arches: []string{Unspecified}},
			[]string{"composer.phar", "ghcr.io/acme/tool:v1"},
		},
		"a platform or none": {
			&Selector{Classes: []Class{Software}, OSes: []string{"windows", Unspecified}},
			[]string{"tool-win64.exe", "composer.phar", "ghcr.io/acme/tool:v1"},
		},
		"include":                {&Selector{Include: []string{"TOOL-*"}}, []string{"tool-linux-amd64", "tool-linux-arm64.tgz", "tool-darwin-universal.tar.gz", "tool-win64.exe"}},
		"include on a full name": {&Selector{Include: []string{"ghcr.io/acme/*"}}, []string{"ghcr.io/acme/tool:v1"}},
		"include a purl's file":  {&Selector{Include: []string{"tool+*.rpm"}}, []string{"pkg:github/acme/tool@v1#Tool%2Barm64.rpm"}},
		"exclude wins":           {&Selector{Include: []string{"tool-*"}, Exclude: []string{"*linux*", "*.exe"}}, []string{"tool-darwin-universal.tar.gz"}},
		"patterns and fields":    {&Selector{OSes: []string{"linux"}, Exclude: []string{"*.deb", "*.rpm"}}, []string{"tool-linux-amd64", "tool-linux-arm64.tgz"}},
	} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()
			got := []string{}
			for _, name := range names {
				ok, err := tc.selector.Match(name, Classify(name))
				if err != nil {
					t.Fatal(err)
				}
				if ok {
					got = append(got, name)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("picked %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSelectorValidate(t *testing.T) {
	t.Parallel()
	// Every value that is listed is one a selector takes.
	all := &Selector{
		Classes: Classes(), Kinds: Kinds(), Formats: append(Formats(), Unspecified),
		OSes: append(OSes(), Unspecified), Arches: append(Arches(), Unspecified),
	}
	if err := all.Validate(); err != nil {
		t.Errorf("the listed values: %v", err)
	}

	// All that is wrong is told at once, and nothing is picked with it.
	bad := &Selector{
		Classes: []Class{"good"}, Kinds: []Kind{"file"}, Formats: []string{""}, OSes: []string{"temple", "linux"},
		Arches: []string{"pdp11"}, Include: []string{""}, Exclude: []string{"[a"},
	}
	err := bad.Validate()
	if !errors.Is(err, ErrInvalidSelector) {
		t.Fatalf("err = %v, want ErrInvalidSelector", err)
	}
	for _, want := range []string{
		`class "good"`, `kind "file"`, `format ""`, `operating system "temple"`, `architecture "pdp11"`, `include pattern ""`, `exclude pattern "[a"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q is not told of in %q", want, err)
		}
	}
	if ok, err := bad.Match("tool", Classify("tool")); ok || !errors.Is(err, ErrInvalidSelector) {
		t.Errorf("Match = %v, %v, want ErrInvalidSelector", ok, err)
	}
}
