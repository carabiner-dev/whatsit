// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import "testing"

func TestClassify(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]Answer{
		// What people install, whatever it is called.
		"cosign-linux-amd64":    {Class: Software, Kind: KindBinary, OS: "linux", Arch: "amd64"},
		"jq-win64.exe":          {Class: Software, Kind: KindBinary, Format: "exe", OS: "windows", Arch: "amd64"},
		"composer.phar":         {Class: Software, Kind: KindBinary, Format: "phar"},
		"libfoo.so.1.2":         {Class: Software, Kind: KindBinary, Format: "so"},
		"bat_0.26.0_i686.deb":   {Class: Software, Kind: KindPackage, Format: "deb", OS: "linux", Arch: "386"},
		"poetry-2.0.whl":        {Class: Software, Kind: KindPackage, Format: "whl"},
		"gh_linux_amd64.tgz":    {Class: Software, Kind: KindArchive, Format: "tar.gz", OS: "linux", Arch: "amd64"},
		"metal-amd64.iso":       {Class: Software, Kind: KindSystemImage, Format: "iso", Arch: "amd64"},
		"install.sh":            {Class: Software, Kind: KindScript, Format: "sh"},
		"caddy_2.11_src.tar.gz": {Class: Software, Kind: KindSource, Format: "tar.gz"},

		// What goes along with it.
		"cosign-linux-amd64.sig":                {Class: NotSoftware, Kind: KindSignature, Format: "sig", OS: "linux", Arch: "amd64"},
		"checksums.txt.sigstore.json":           {Class: NotSoftware, Kind: KindSignature, Format: "sigstore.json"},
		"release-cosign.pub":                    {Class: NotSoftware, Kind: KindKey, Format: "pub"},
		"checksums.txt":                         {Class: NotSoftware, Kind: KindChecksum, Format: "txt"},
		"checksums.txt.gz":                      {Class: NotSoftware, Kind: KindChecksum, Format: "gz"},
		"sha256.sum":                            {Class: NotSoftware, Kind: KindChecksum, Format: "sum"},
		"SHA2-256SUMS":                          {Class: NotSoftware, Kind: KindChecksum},
		"terraform-provider_3.7.1_SHA256SUMS":   {Class: NotSoftware, Kind: KindChecksum},
		"termux+apt-android-7-debug_sha256sums": {Class: NotSoftware, Kind: KindChecksum, OS: "android"},
		"syft_linux_amd64.sbom":                 {Class: NotSoftware, Kind: KindSBOM, Format: "sbom", OS: "linux", Arch: "amd64"},
		"bom.json":                              {Class: NotSoftware, Kind: KindSBOM, Format: "json"},
		"sbom.tar.gz":                           {Class: NotSoftware, Kind: KindSBOM, Format: "tar.gz"},
		"multiple.intoto.jsonl":                 {Class: NotSoftware, Kind: KindAttestation, Format: "intoto.jsonl"},
		"drop-v0.2.2.provenance.json":           {Class: NotSoftware, Kind: KindAttestation, Format: "json"},
		"OBS-Studio-macOS-Apple-dSYMs.tar.xz":   {Class: NotSoftware, Kind: KindDebug, Format: "tar.xz", OS: "darwin"},
		"symbols-x64.zip":                       {Class: NotSoftware, Kind: KindDebug, Format: "zip", Arch: "amd64"},
		"kotlin-stdlib-sources.jar":             {Class: Software, Kind: KindSource, Format: "jar"},
		"kotlin-stdlib-javadoc.jar":             {Class: NotSoftware, Kind: KindDocument, Format: "jar"},
		"keycloak-api-docs-26.8.3.zip":          {Class: NotSoftware, Kind: KindDocument, Format: "zip"},
		"README.md":                             {Class: NotSoftware, Kind: KindDocument, Format: "md"},
		"LICENSE":                               {Class: NotSoftware, Kind: KindDocument},
		"nvim-linux-x86_64.appimage.zsync":      {Class: NotSoftware, Kind: KindMetadata, Format: "zsync", OS: "linux", Arch: "amd64"},

		// Programs named after what they handle.
		"bom-amd64-linux":                {Class: Software, Kind: KindBinary, OS: "linux", Arch: "amd64"},
		"sbom-tool-linux-x64":            {Class: Software, Kind: KindBinary, OS: "linux", Arch: "amd64"},
		"sbom-tool-1.0.tar.gz":           {Class: Unknown, Kind: KindArchive, Format: "tar.gz"},
		"bom_linux_amd64.tar.gz":         {Class: Software, Kind: KindArchive, Format: "tar.gz", OS: "linux", Arch: "amd64"},
		"extract-checksum.sh":            {Class: Software, Kind: KindScript, Format: "sh"},
		"web-selfhosted-open-source.zip": {Class: Unknown, Kind: KindArchive, Format: "zip"},

		// What a name does not settle is not a no.
		"cert-manager.yaml":    {Class: Unknown, Kind: KindData, Format: "yaml"},
		"jq-1.8.2.tar.gz":      {Class: Unknown, Kind: KindArchive, Format: "tar.gz"},
		"material-symbols.zip": {Class: Unknown, Kind: KindArchive, Format: "zip"},
		"k3s":                  {Class: Unknown, Kind: KindUnknown},
		"tool-1.2":             {Class: Unknown, Kind: KindUnknown},
		"":                     {Class: Unknown, Kind: KindUnknown},

		// Other ways of naming an artifact.
		"dist/checksums.txt":            {Class: NotSoftware, Kind: KindChecksum, Format: "txt"},
		"ghcr.io/acme/widgets:v1.2":     {Class: Software, Kind: KindContainerImage},
		"localhost:5000/widgets:latest": {Class: Software, Kind: KindContainerImage},
		"widgets@sha256:0123":           {Class: Software, Kind: KindContainerImage},
		// A repository alone, as provenance names an image, is one under
		// a known registry; elsewhere it could be a file's path.
		"us-docker.pkg.dev/acme-builds/images/widgets":          {Class: Software, Kind: KindContainerImage},
		"ghcr.io/acme/widgets":                                  {Class: Software, Kind: KindContainerImage},
		"123456789012.dkr.ecr.us-east-1.amazonaws.com/widgets":  {Class: Software, Kind: KindContainerImage},
		"s3.amazonaws.com/acme/widgets":                         {Class: Unknown, Kind: KindUnknown},
		"example.com/downloads/widgets":                         {Class: Unknown, Kind: KindUnknown},
		"github.com/acme/widgets":                               {Class: Unknown, Kind: KindUnknown},
		"pkg:oci/widgets@sha256%3Aabc":                          {Class: Software, Kind: KindContainerImage},
		"pkg:npm/%40acme/widgets@1.0":                           {Class: Software, Kind: KindPackage},
		"pkg:github/acme/widgets@v1#widgets_linux_arm64.tar.gz": {Class: Software, Kind: KindArchive, Format: "tar.gz", OS: "linux", Arch: "arm64"},
		"pkg:github/acme/widgets@v1#checksums.txt":              {Class: NotSoftware, Kind: KindChecksum, Format: "txt"},
	} {
		if got := Classify(name); got != want {
			t.Errorf("Classify(%q)\n got %+v\nwant %+v", name, got, want)
		}
	}
}

// A media type settles what the name does not, and nothing else.
func TestClassifyWithMediaType(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, mediaType string
		want            Kind
	}{
		{"yt-dlp", "application/octet-stream", KindUnknown},
		{"yt-dlp", "application/x-executable", KindBinary},
		{"notes", "text/plain; charset=utf-8", KindDocument},
		{"widgets", "application/vnd.oci.image.index.v1+json", KindContainerImage},
		{"cosign-linux-amd64", "text/plain", KindBinary},
		{"release-cosign.pub", "application/vnd.exstream-package", KindKey},
	} {
		if got := Classify(tc.name, WithMediaType(tc.mediaType)); got.Kind != tc.want {
			t.Errorf("Classify(%q, %q) = %q, want %q", tc.name, tc.mediaType, got.Kind, tc.want)
		}
	}
}

// Every kind the extensions name has a class.
func TestEveryKindHasAClass(t *testing.T) {
	t.Parallel()
	for kind := range extensions {
		class := classOf(&Answer{Kind: kind})
		if class == Unknown && kind != KindArchive && kind != KindData {
			t.Errorf("%s has no class", kind)
		}
	}
	seen := map[string]Kind{}
	for kind, list := range extensions {
		for _, ext := range list {
			if other, ok := seen[ext]; ok {
				t.Errorf("%q is both %s and %s", ext, other, kind)
			}
			seen[ext] = kind
		}
	}
}
