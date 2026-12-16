// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import "strings"

const formatTarBz2 = "tar.bz2"

// extensions are the endings of a name that say what a file is, without
// their first dot. The longest that matches a name counts.
var extensions = map[Kind][]string{
	KindBinary: {"exe", "dll", "so", "dylib", "a", "lib", "o", archWASM, "run", "bin", "elf", "phar", "pyz", "node", "ko"},
	KindPackage: {
		"deb", "udeb", "rpm", "apk", "snap", "flatpak", "flatpakref", "appimage", "pkg.tar.zst", "pkg.tar.xz", "ipk", "opk",
		"msi", "msix", "msixbundle", "appx", "appxbundle", "dmg", "pkg", "ipa", "aab", "aar",
		"whl", "egg", "conda", "jar", "war", "ear", "nupkg", "gem", "crate", "hex.tar",
		"vsix", "xpi", "crx", "mltbx", "jpi", "hpi", "mcpb", "dxt",
	},
	KindArchive: {
		"tar", "tar.gz", "tgz", "tar.xz", "txz", formatTarBz2, "tbz", "tbz2", "tar.zst", "tzst", "tar.lz", "tar.lz4", "tar.br",
		"zip", "7z", "rar", "gz", "xz", "bz2", "zst", "lz4", "br", "lzma", "tpz", "cab",
	},
	KindSystemImage: {"iso", "img", "qcow2", "vmdk", "vhd", "vhdx", "vdi", "ova", "ovf", "wic", "raucb", "swu", "uf2", "hex", "fw", "efi", "dtb"},
	KindScript:      {"sh", "bash", "zsh", "fish", "ps1", "psm1", "bat", "cmd", "py", "rb", "pl", "lua", "js", "mjs", "cjs", "php"},
	KindSource:      {"c", "h", "cc", "cpp", "hpp", "go", "rs", "ts", "java", "kt", "swift", "proto", "bzl", "patch", "diff", "src.rpm"},

	KindChecksum: {
		"md5", "sha", "sha1", "sha224", "sha256", "sha384", "sha512", "b2", "b3", "blake3", "sum",
		"md5sum", "sha1sum", "sha256sum", "sha384sum", "sha512sum", "b2sum", "b3sum", "digest", "checksum", "checksums",
		"md5sums", "sha1sums", "sha256sums", "sha512sums",
	},
	KindSignature: {
		"sig", "asc", "sign", "signature", "p7s", "p7b", "minisig", "minisig2", "sigstore", "sigstore.json", "bundle", "idsig", "proof", "tsr",
	},
	KindKey:         {"pem", "crt", "cer", "cert", "der", "pub", "gpg", "key"},
	KindSBOM:        {"sbom", "sbom.json", "sbom.xml", "spdx", "spdx.json", "spdx.rdf", "spdx.xml", "spdx.yaml", "spdx.yml", "cdx", "cdx.json", "cdx.xml", "cyclonedx.json", "cyclonedx.xml"},
	KindAttestation: {"intoto", "intoto.json", "intoto.jsonl", "att", "attestation", "provenance", "prov", "vex", "vex.json", "openvex.json", "vsa.json"},
	KindDebug:       {"pdb", "dsym", "debug", "dbg", "ddeb", "snupkg", "sym", "map"},
	KindDocument:    {"txt", "md", "markdown", "rst", "adoc", "html", "htm", "pdf", "epub", "doc", "docx", "log", "csv", "tsv"},
	KindMedia:       {"png", "jpg", "jpeg", "gif", "svg", "webp", "ico", "icns", "mp4", "mov", "webm", "mp3", "wav"},
	KindMetadata:    {"blockmap", "zsync", "bsdiff", "delta", "buildinfo", "changes", "dsc", "manifest"},

	KindData: {"json", "jsonl", "json5", "yaml", "yml", "toml", "xml", "ini", "conf", "pom", "module", "cue", "plist"},
}

type extension struct {
	kind   Kind
	format string
}

var byExtensionName = func() map[string]extension {
	out := map[string]extension{}
	for kind, list := range extensions {
		for _, ext := range list {
			out[ext] = extension{kind: kind, format: ext}
		}
	}
	// The same format by another name.
	for alias, ext := range map[string]string{"tgz": "tar.gz", "txz": "tar.xz", "tbz": formatTarBz2, "tbz2": formatTarBz2, "tzst": "tar.zst"} {
		out[alias] = extension{kind: KindArchive, format: ext}
	}
	return out
}()

// byExtension reads the kind and the format of a file from the end of its
// name, in lower case, and returns the name without it. An ending no rule
// knows is part of the name: the .2 of tool-1.2, the .amd64 of kind.amd64.
func byExtension(name string) (kind Kind, format, stem string) {
	// From the first dot on the endings get shorter: the first one known
	// is the longest.
	for i := range len(name) {
		if name[i] != '.' || i == 0 {
			continue
		}
		if ext, ok := byExtensionName[name[i+1:]]; ok {
			return ext.kind, ext.format, name[:i]
		}
	}
	// A shared library may end in its version: libfoo.so.1.2.
	if stem, rest, found := strings.Cut(name, ".so."); found && strings.Trim(rest, "0123456789.") == "" {
		return KindBinary, "so", stem
	}
	return KindUnknown, "", name
}
