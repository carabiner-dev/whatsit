// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import "testing"

func TestPlatform(t *testing.T) {
	t.Parallel()
	for name, want := range map[string][2]string{
		"cosign-linux-amd64":                                    {"linux", "amd64"},
		"dist/cosign-linux-amd64":                               {"linux", "amd64"},
		`dist\tool-windows-arm64.exe`:                           {"windows", "arm64"},
		"buf-Darwin-x86_64":                                     {"darwin", "amd64"},
		"jq-win64.exe":                                          {"windows", "amd64"},
		"jq-linux64":                                            {"linux", "amd64"},
		"ffmpeg-master-latest-linuxarm64-gpl.tar.xz":            {"linux", "arm64"},
		"ffmpeg-master-latest-winarm64-gpl.zip":                 {"windows", "arm64"},
		"electron-v44.13.0-win32-x64.zip":                       {"windows", "amd64"},
		"electron-v44.13.0-win32-ia32.zip":                      {"windows", "386"},
		"protoc-33.1-win32.zip":                                 {"windows", "386"},
		"protoc-33.1-linux-x86_32.zip":                          {"linux", "386"},
		"protoc-33.1-linux-aarch_64.zip":                        {"linux", "arm64"},
		"rg-x86_64-unknown-linux-musl.tar.gz":                   {"linux", "amd64"},
		"uv-aarch64-apple-darwin.tar.gz":                        {"darwin", "arm64"},
		"buildx-v0.39.1.linux-arm-v7":                           {"linux", "arm"},
		"gh_2.107.0_macOS_universal.pkg":                        {"darwin", "universal"},
		"tool_linux_amd64v3.tar.gz":                             {"linux", "amd64"},
		"pyarrow-27.0.0-cp311-cp311-manylinux_2_28_aarch64.whl": {"linux", "arm64"},
		"istioctl-1.32.1-win.zip":                               {"windows", ""},
		"k3s-armhf":                                             {"", "arm"},
		// The format says the system.
		"OBS-Studio.dmg":                {"darwin", ""},
		"rclone-v1.76.1.deb":            {"linux", ""},
		"tool-1-x86_64.pkg.tar.zst":     {"linux", "amd64"},
		"cosign_2.6.6_aarch64.apk":      {"linux", "arm64"},
		"app-arm64-v8a-release.apk":     {"android", "arm64"},
		"app-universal-release.apk":     {"android", "universal"},
		"org.fdroid.fdroid_1018050.apk": {"", ""},
		// So does a distribution, with an architecture.
		"debian-trixie-amd64.tar.gz": {"linux", "amd64"},
		"cpptools-alpine-arm64.vsix": {"linux", "arm64"},
		"almalinux-10-x86_64.tar.gz": {"linux", "amd64"},
		// No word of these is a platform.
		"Ubuntu.zip":       {"", ""},
		"charm-1.0.tar.gz": {"", ""},
		"darwinia.tar.gz":  {"", ""},
		"winner.zip":       {"", ""},
		"composer.phar":    {"", ""},
		"":                 {"", ""},
	} {
		if os, arch := Platform(name); os != want[0] || arch != want[1] {
			t.Errorf("Platform(%q) = %q, %q, want %q, %q", name, os, arch, want[0], want[1])
		}
	}
}
