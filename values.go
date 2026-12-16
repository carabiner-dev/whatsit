// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"maps"
	"slices"
)

// Classes lists every class an Answer may have.
func Classes() []Class {
	return []Class{Software, NotSoftware, Unknown}
}

// Kinds lists every kind an Answer may have: software first, then what goes
// along with it, then what the name does not settle.
func Kinds() []Kind {
	return []Kind{
		KindBinary, KindPackage, KindArchive, KindContainerImage, KindSystemImage, KindScript, KindSource,
		KindChecksum, KindSignature, KindKey, KindSBOM, KindAttestation, KindDebug, KindDocument, KindMedia, KindMetadata,
		KindData, KindUnknown,
	}
}

// Formats lists every format an Answer may have, sorted.
func Formats() []string {
	out := make([]string, 0, len(byExtensionName))
	for _, ext := range byExtensionName {
		out = append(out, ext.format)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// OSes lists every operating system an Answer may have, sorted.
func OSes() []string {
	return slices.Sorted(maps.Keys(osLabels))
}

// Arches lists every architecture an Answer may have, sorted.
func Arches() []string {
	return slices.Sorted(maps.Keys(archLabels))
}
