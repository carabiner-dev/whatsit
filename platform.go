// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"regexp"
	"slices"
	"strings"
)

// ArchUniversal is the architecture of a file that runs on every one its
// operating system has: a macOS universal binary.
const ArchUniversal = "universal"

// The operating systems the rules name, as Go does.
const (
	osAndroid = "android"
	osDarwin  = "darwin"
	osLinux   = "linux"
	osWindows = "windows"
)

// The architectures the rules name, as Go does.
const (
	arch386   = "386"
	archAMD64 = "amd64"
	archARM   = "arm"
	archARM64 = "arm64"
	archWASM  = "wasm"
)

// osLabels are the ways a filename says each operating system.
var osLabels = map[string][]string{
	"aix":       {"aix"},
	osAndroid:   {"android"},
	osDarwin:    {"darwin", "macosx", "macos", "osx", "mac", "apple"},
	"dragonfly": {"dragonflybsd", "dragonfly"},
	"freebsd":   {"freebsd"},
	"illumos":   {"illumos"},
	"ios":       {"ios"},
	osLinux:     {"linux", "manylinux", "musllinux"},
	"netbsd":    {"netbsd"},
	"openbsd":   {"openbsd"},
	"plan9":     {"plan9"},
	"solaris":   {"solaris", "sunos"},
	osWindows:   {"windows", "win"},
}

// archLabels are the ways a filename says each architecture.
var archLabels = map[string][]string{
	arch386:       {"386", "i386", "i486", "i586", "i686", "x86", "x86_32", "x86-32", "ia32", "32bit", "32-bit"},
	archAMD64:     {"amd64", "x86_64", "x86-64", "x64", "64bit", "64-bit"},
	archARM:       {"arm", "arm32", "armhf", "armhfp", "armel", "armeabi", "armv5", "armv5l", "armv6", "armv6l", "armv6hf", "armv7", "armv7l", "armv7a", "armv7h", "armv7hl", "armv7hf"},
	archARM64:     {"arm64", "aarch64", "aarch_64", "arm64e", "arm64ec", "armv8", "armv8l"},
	"loong64":     {"loong64", "loongarch64"},
	"mips":        {"mips"},
	"mips64":      {"mips64"},
	"mips64le":    {"mips64le", "mips64el"},
	"mipsle":      {"mipsle", "mipsel"},
	"ppc64":       {"ppc64", "powerpc64"},
	"ppc64le":     {"ppc64le", "ppc64el", "powerpc64le", "ppcle_64"},
	"riscv64":     {"riscv64", "riscv64gc", "riscv_64"},
	"s390x":       {"s390x", "s390_64"},
	archWASM:      {archWASM, "wasm32", "wasm64"},
	ArchUniversal: {"universal", "universal2"},
}

var (
	osByLabel   = byLabel(osLabels)
	archByLabel = byLabel(archLabels)

	// A label counts only as a word of its own, so "arm" is not read in
	// "charm" nor "win" in "darwin". An operating system may have an
	// architecture or a version stuck to it (linux64, winarm64, macos14),
	// and amd64 its level (amd64v3).
	osPattern = regexp.MustCompile(`(?:^|[^a-z0-9])(` + alternatives(osByLabel) +
		`)(?:(` + alternatives(archByLabel) + `|64|32)|musl|\d{1,2})?(?:$|[^a-z0-9])`)
	// A distribution says Linux only next to an architecture: Ubuntu.zip is
	// a typeface.
	distroPattern = regexp.MustCompile(`(?:^|[^a-z0-9])(?:almalinux|alpine|centos|debian|fedora|rhel|ubuntu)(?:\d{1,2})?(?:$|[^a-z0-9])`)
	archPattern   = regexp.MustCompile(`(?:^|[^a-z0-9])(` + alternatives(archByLabel) + `)(?:v\d)?(?:$|[^a-z0-9])`)
)

// Platform reads the operating system and the architecture a file is for
// from its name, in the terms of Go's GOOS and GOARCH, with ArchUniversal
// for one that runs on them all. What the name does not say is empty.
func Platform(name string) (os, arch string) {
	name = strings.ToLower(baseName(name))
	stuck := ""
	if m := osPattern.FindStringSubmatch(name); m != nil {
		os, stuck = osByLabel[m[1]], m[2]
	}
	if m := archPattern.FindStringSubmatch(name); m != nil {
		arch = archByLabel[m[1]]
	}
	// "win32-x64" is how some say Windows on amd64: what stands on its own
	// is believed over what is stuck to the system.
	if arch == "" {
		switch stuck {
		case "64":
			arch = archAMD64
		case "32":
			arch = arch386
		default:
			arch = archByLabel[stuck]
		}
	}
	if os == "" {
		os = osFromExtension(name, arch)
	}
	if os == "" && arch != "" && distroPattern.MatchString(name) {
		os = osLinux
	}
	return os, arch
}

// osFromExtension is the operating system of a file format only one has.
func osFromExtension(name, arch string) string {
	switch {
	case hasAnySuffix(name, ".exe", ".msi", ".msix", ".msixbundle", ".appx", ".appxbundle", ".dll"):
		return osWindows
	case hasAnySuffix(name, ".dmg", ".pkg", ".dylib"):
		return osDarwin
	case hasAnySuffix(name, ".deb", ".rpm", ".snap", ".flatpak", ".appimage", ".pkg.tar.zst", ".pkg.tar.xz"):
		return osLinux
	case hasAnySuffix(name, ".aab"):
		return osAndroid
	case hasAnySuffix(name, ".apk"):
		// Alpine's packages and Android's share the extension. Android's
		// say their ABI in its own words, or none.
		switch {
		case strings.Contains(name, "armeabi"), strings.Contains(name, "arm64-v8a"), arch == ArchUniversal:
			return osAndroid
		case arch != "":
			return osLinux
		}
	}
	return ""
}

// byLabel turns a table of labels around.
func byLabel(labels map[string][]string) map[string]string {
	out := map[string]string{}
	for value, list := range labels {
		for _, label := range list {
			out[label] = value
		}
	}
	return out
}

// alternatives is the pattern that matches any of the labels, the longest
// first.
func alternatives(labels map[string]string) string {
	list := make([]string, 0, len(labels))
	for label := range labels {
		list = append(list, regexp.QuoteMeta(label))
	}
	slices.SortFunc(list, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	return strings.Join(list, "|")
}

// baseName is the last element of a path, written either way.
func baseName(name string) string {
	name = strings.TrimSpace(name)
	return name[strings.LastIndexAny(name, `/\`)+1:]
}

func hasAnySuffix(s string, suffixes ...string) bool {
	return slices.ContainsFunc(suffixes, func(suffix string) bool { return strings.HasSuffix(s, suffix) })
}
