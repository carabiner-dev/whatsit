// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// Class answers the question: is it software?
type Class string

const (
	// Software is what somebody installs, runs, pulls or builds.
	Software Class = "software"
	// NotSoftware is what goes along with software: checksums,
	// signatures, evidence, documents.
	NotSoftware Class = "not-software"
	// Unknown is what the name does not settle. It is not a no.
	Unknown Class = "unknown"
)

// Kind is what a file is.
type Kind string

const (
	KindBinary         Kind = "binary"
	KindPackage        Kind = "package"
	KindArchive        Kind = "archive"
	KindContainerImage Kind = "container-image"
	// KindSystemImage is a disk image, a firmware or a boot image.
	KindSystemImage Kind = "system-image"
	KindScript      Kind = "script"
	KindSource      Kind = "source"

	KindChecksum  Kind = "checksum"
	KindSignature Kind = "signature"
	// KindKey is a public key or a certificate.
	KindKey         Kind = "key"
	KindSBOM        Kind = "sbom"
	KindAttestation Kind = "attestation"
	// KindDebug is the debug symbols of something else.
	KindDebug    Kind = "debug-symbols"
	KindDocument Kind = "document"
	KindMedia    Kind = "media"
	// KindMetadata is what a build or an updater writes for itself about
	// other files: build records, block maps, binary deltas.
	KindMetadata Kind = "metadata"

	// KindData is structured text: a manifest people apply, a
	// configuration, the output of a tool.
	KindData    Kind = "data"
	KindUnknown Kind = "unknown"
)

// Answer is what a name says of a file.
type Answer struct {
	Class Class
	Kind  Kind
	// Format is the format of a package, an archive or any other file
	// its extension names: deb, tar.gz, exe. Empty when there is none.
	Format string
	// OS and Arch are the platform the file is for (see Platform).
	OS, Arch string
}

// Option gives Classify something to go by besides the name.
type Option func(*options)

type options struct {
	mediaType string
}

// WithMediaType gives the media type the file is served with. Those are
// often guessed from the extension or plain wrong, so it only settles what
// the name leaves unknown.
func WithMediaType(mediaType string) Option {
	return func(o *options) { o.mediaType = mediaType }
}

// Classify tells what a file is from its name: a filename, a path, a
// package url or a container image reference.
func Classify(name string, opts ...Option) Answer {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}
	name = strings.TrimSpace(name)
	if strings.HasPrefix(name, purlPrefix) {
		inner, answer, ok := fromPurl(name)
		if ok {
			return answer
		}
		name = inner
	}
	if isImageReference(name) {
		return Answer{Class: Software, Kind: KindContainerImage}
	}

	answer := Answer{}
	answer.OS, answer.Arch = Platform(name)
	answer.Kind, answer.Format = kindOf(strings.ToLower(baseName(name)), answer.OS != "" || answer.Arch != "")
	if answer.Kind == KindUnknown {
		answer.Kind = kindOfMediaType(o.mediaType)
	}
	answer.Class = classOf(&answer)
	return answer
}

// classOf says if a kind of file is software.
func classOf(a *Answer) Class {
	switch a.Kind {
	case KindBinary, KindPackage, KindContainerImage, KindSystemImage, KindScript, KindSource:
		return Software
	case KindChecksum, KindSignature, KindKey, KindSBOM, KindAttestation, KindDebug, KindDocument, KindMedia, KindMetadata:
		return NotSoftware
	case KindArchive:
		// An archive can hold anything. One made for a platform holds a
		// program.
		if a.OS != "" || a.Arch != "" {
			return Software
		}
		return Unknown
	case KindData, KindUnknown:
		return Unknown
	}
	return Unknown
}

const purlPrefix = "pkg:"

// fromPurl answers for a package url. One of a file (a GitHub release
// asset is the repository's purl with the file as the subpath) is not
// answered: the file's name is returned to go on with.
func fromPurl(purl string) (file string, answer Answer, ok bool) {
	rest := strings.TrimPrefix(purl, purlPrefix)
	if _, subpath, found := strings.Cut(rest, "#"); found && subpath != "" {
		if plain, err := url.PathUnescape(subpath); err == nil {
			subpath = plain
		}
		return subpath, Answer{}, false
	}
	kind := KindPackage
	purlType, _, _ := strings.Cut(rest, "/")
	if purlType = strings.ToLower(purlType); purlType == "oci" || purlType == "docker" {
		kind = KindContainerImage
	}
	return "", Answer{Class: Software, Kind: kind}, true
}

// imagePattern is an image reference that can be told from a path: it has
// a repository and ends in a tag.
var imagePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*(?::\d+)?(?:/[a-z0-9][a-z0-9._-]*)+:[a-zA-Z0-9_][a-zA-Z0-9._-]*$`)

// repositoryPattern is an image's repository with neither a tag nor a
// digest: a host and a path under it. Provenance names an image so, with
// the digest beside the name.
var repositoryPattern = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9.-]*)(?::\d+)?(?:/[a-z0-9][a-z0-9._-]*)+$`)

// registries are the hosts that serve container images and nothing a
// path under them could be taken for. A dot leads the ones that are a
// suffix: every host under it is a registry.
var registries = []string{
	"docker.io", "ghcr.io", "gcr.io", ".gcr.io", ".pkg.dev", "quay.io",
	"registry.k8s.io", "mcr.microsoft.com", ".azurecr.io", "public.ecr.aws",
	".amazonaws.com", "cgr.dev", "registry.gitlab.com", "nvcr.io",
}

func isImageReference(name string) bool {
	if strings.Contains(name, "@sha256:") {
		return true
	}
	if imagePattern.MatchString(name) {
		return true
	}
	// A path with no tag is an image only under a host known to be a
	// registry: any other could as well be a file's path.
	m := repositoryPattern.FindStringSubmatch(name)
	return len(m) == 2 && isRegistry(strings.ToLower(m[1]))
}

// isRegistry says if a host is known to serve container images. Of the
// hosts under amazonaws.com only the registries count (ECR).
func isRegistry(host string) bool {
	for _, r := range registries {
		if !strings.HasPrefix(r, ".") {
			if host == r {
				return true
			}
			continue
		}
		if !strings.HasSuffix(host, r) {
			continue
		}
		if r == ".amazonaws.com" && !strings.Contains(host, ".ecr.") {
			continue
		}
		return true
	}
	return false
}

// hashName is how a name says the algorithm of a checksum.
const hashName = `(?:md5|sha[-_]?(?:1|224|256|384|512)|sha2[-_](?:224|256|384|512))`

// version is what may follow the word that says what a file is:
// api-docs-26.8.3.zip.
const version = `(?:[-_.]v?\d[a-z0-9.+_-]*)?$`

// The words that say what a file is when its extension does not: an
// archive, a text or nothing at all. Each counts as a word of its own and,
// where it could as well be in the name of a program (sbom-tool, docs-cli),
// only as the last one.
var (
	checksumWords = regexp.MustCompile(`(?:^|[^a-z0-9])(?:checksums?|hashes|` + hashName + `[-_.]?sums?|shasums\d*|` + hashName + `)(?:$|[^a-z0-9])`)
	// A name that ends so is a list of checksums, for a platform or not.
	checksumList  = regexp.MustCompile(`(?:^|[^a-z0-9])(?:checksums|` + hashName + `sums)$`)
	sbomWords     = regexp.MustCompile(`(?:^|[-_.])(?:s?boms?|cyclonedx|spdx)` + version)
	evidenceWords = regexp.MustCompile(`(?:^|[-_.])(?:attestations?|provenance|in-?toto|s?vex|openvex|vsa)` + version)
	debugWords    = regexp.MustCompile(`(?:^|[^a-z0-9])(?:dsyms?|pdbs?|dbgsyms?|dbg|debug-?info|debugsource|debug[-_]?(?:symbols|elfs?))(?:$|[^a-z0-9])`)
	symbolWords   = regexp.MustCompile(`(?:^|[^a-z0-9])symbols(?:$|[^a-z0-9])`)
	documentWords = regexp.MustCompile(`(?:^|[-_.])(?:docs?|documentation|javadocs?|man[-_]?pages?(?:[-_]only)?)` + version)
	sourceWords   = regexp.MustCompile(`(?:^|[-_.])(?:src|sources?)` + version)
	openSource    = regexp.MustCompile(`open[-_.]source` + version)
)

// documentNames are the files that go by their name alone.
var documentNames = []string{
	"authors", "changelog", "changes", "contributing", "copying", "copyright", "license", "licenses", "licence",
	"maintainers", "news", "notice", "notices", "readme", "release_notes", "release-notes", "third-party-notices", "todo", "version",
}

// kindOf tells the kind and the format of a file from its name, in lower
// case. Platform says if the name has one.
func kindOf(name string, platform bool) (kind Kind, format string) {
	kind, format, stem := byExtension(name)
	if kind == KindUnknown {
		return bareKind(name, platform), ""
	}
	if kind == KindData || kind == KindDocument {
		return textKind(stem, kind), format
	}
	if kind == KindArchive {
		return archiveKind(stem, platform), format
	}
	if kind == KindPackage {
		return packageKind(stem), format
	}
	return kind, format
}

// textKind tells what a text is about.
func textKind(stem string, kind Kind) Kind {
	switch {
	case checksumWords.MatchString(stem):
		return KindChecksum
	case sbomWords.MatchString(stem):
		return KindSBOM
	case evidenceWords.MatchString(stem):
		return KindAttestation
	}
	return kind
}

// archiveKind tells what an archive holds.
func archiveKind(stem string, platform bool) Kind {
	// One file compressed, or the archive of one: checksums.txt.gz.
	inner, _, innerStem := byExtension(stem)
	switch {
	case inner == KindDocument:
		return textKind(innerStem, inner)
	case inner != KindUnknown && inner != KindArchive && inner != KindData:
		return inner
	case debugWords.MatchString(stem), platform && symbolWords.MatchString(stem):
		return KindDebug
	case platform:
		return KindArchive
	case sbomWords.MatchString(stem):
		return KindSBOM
	case evidenceWords.MatchString(stem):
		return KindAttestation
	case documentWords.MatchString(stem):
		return KindDocument
	case sourceWords.MatchString(stem) && !openSource.MatchString(stem):
		return KindSource
	}
	return KindArchive
}

// packageKind tells the packages that carry something else than a
// program.
func packageKind(stem string) Kind {
	switch {
	case debugWords.MatchString(stem):
		return KindDebug
	case strings.HasSuffix(stem, "-javadoc"):
		return KindDocument
	case strings.HasSuffix(stem, "-sources"), strings.HasSuffix(stem, ".src"):
		return KindSource
	}
	return KindPackage
}

// bareKind tells what a file is with no extension to go by.
func bareKind(name string, platform bool) Kind {
	switch {
	case slices.Contains(documentNames, name):
		return KindDocument
	case checksumList.MatchString(name):
		return KindChecksum
	case platform:
		return KindBinary
	case checksumWords.MatchString(name):
		return KindChecksum
	}
	return KindUnknown
}

// kindOfMediaType tells the kind of a file from the media types that leave
// no doubt.
func kindOfMediaType(mediaType string) Kind {
	mediaType, _, _ = strings.Cut(strings.ToLower(mediaType), ";")
	switch strings.TrimSpace(mediaType) {
	case "application/x-executable", "application/x-elf", "application/x-sharedlib", "application/x-mach-binary",
		"application/x-msdownload", "application/vnd.microsoft.portable-executable", "application/wasm":
		return KindBinary
	case "application/vnd.debian.binary-package", "application/x-debian-package", "application/x-rpm", "application/x-redhat-package-manager",
		"application/java-archive", "application/vnd.android.package-archive", "application/x-apple-diskimage":
		return KindPackage
	case "application/zip", "application/gzip", "application/x-gzip", "application/x-tar", "application/x-gtar", "application/x-xz",
		"application/zstd", "application/x-bzip2", "application/x-7z-compressed":
		return KindArchive
	case "application/vnd.oci.image.manifest.v1+json", "application/vnd.oci.image.index.v1+json",
		"application/vnd.docker.distribution.manifest.v2+json", "application/vnd.docker.distribution.manifest.list.v2+json":
		return KindContainerImage
	case "application/x-sh", "application/x-shellscript", "text/x-shellscript", "text/x-sh", "text/x-python":
		return KindScript
	case "application/pgp-signature", "application/pkcs7-signature":
		return KindSignature
	case "application/pgp-keys", "application/x-pem-file", "application/x-x509-ca-cert":
		return KindKey
	case "application/spdx+json", "application/vnd.cyclonedx+json", "application/vnd.cyclonedx+xml":
		return KindSBOM
	case "application/vnd.in-toto+json":
		return KindAttestation
	case "text/plain", "text/markdown", "text/html", "application/pdf":
		return KindDocument
	case "application/json", "application/yaml", "application/x-yaml", "text/yaml", "application/xml", "text/xml":
		return KindData
	}
	return KindUnknown
}
