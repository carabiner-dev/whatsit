// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package whatsit

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// Unspecified selects, among the formats, operating systems and
// architectures, the files whose name does not say.
const Unspecified = "unspecified"

// ErrInvalidSelector is what a Selector with a value that does not exist or
// a malformed pattern fails with.
var ErrInvalidSelector = errors.New("invalid selector")

// Selector picks files by what they are and by their name. A file is
// picked when every field that is set admits it, and a field admits it when
// any of its values does. An empty selector picks every file.
type Selector struct {
	Classes []Class
	Kinds   []Kind
	// Formats, OSes and Arches may be written any way a filename says
	// them: tgz is tar.gz, macos is darwin, x86_64 is amd64. A file whose
	// name does not say is picked only by Unspecified, and one for
	// ArchUniversal only by that.
	Formats []string
	OSes    []string
	Arches  []string
	// Include and Exclude are patterns on the name, as path.Match reads
	// them but without regard to case. Each is tried on the whole name and
	// on its last element, so both "*.deb" and "ghcr.io/acme/*" work.
	// A name any Exclude matches is not picked, whatever Include says.
	Include []string
	Exclude []string
}

// Validate checks that every value exists and every pattern is well formed,
// and reports all that is wrong as an ErrInvalidSelector.
func (s *Selector) Validate() error {
	_, err := s.resolve()
	return err
}

// Match tells if the selector picks a file, from its name and what Classify
// said of it. It fails only when the selector is not valid.
func (s *Selector) Match(name string, answer Answer) (bool, error) { //nolint:gocritic // an Answer is a value
	r, err := s.resolve()
	if err != nil {
		return false, err
	}
	if !admits(r.Classes, answer.Class) || !admits(r.Kinds, answer.Kind) ||
		!admits(r.Formats, answer.Format) || !admits(r.OSes, answer.OS) || !admits(r.Arches, answer.Arch) {
		return false, nil
	}
	if len(r.Include) > 0 && !matchesAny(r.Include, name) {
		return false, nil
	}
	return !matchesAny(r.Exclude, name), nil
}

// resolve returns the selector with its values as an Answer has them.
func (s *Selector) resolve() (*Selector, error) {
	if s == nil {
		return &Selector{}, nil
	}
	out := &Selector{}
	errs := make([]error, 7)
	out.Classes, errs[0] = resolveAll("class", s.Classes, oneOf(Classes()))
	out.Kinds, errs[1] = resolveAll("kind", s.Kinds, oneOf(Kinds()))
	out.Formats, errs[2] = resolveAll("format", s.Formats, orUnspecified(func(v string) (string, bool) {
		ext, ok := byExtensionName[strings.TrimPrefix(v, ".")]
		return ext.format, ok
	}))
	out.OSes, errs[3] = resolveAll("operating system", s.OSes, orUnspecified(labeled(osByLabel)))
	out.Arches, errs[4] = resolveAll("architecture", s.Arches, orUnspecified(labeled(archByLabel)))
	out.Include, errs[5] = resolveAll("include pattern", s.Include, pattern)
	out.Exclude, errs[6] = resolveAll("exclude pattern", s.Exclude, pattern)
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return out, nil
}

// resolveAll looks up every value of a field, in lower case.
func resolveAll[T ~string](field string, values []T, lookup func(string) (T, bool)) ([]T, error) {
	out := make([]T, 0, len(values))
	var errs []error
	for _, value := range values {
		resolved, ok := lookup(strings.ToLower(strings.TrimSpace(string(value))))
		if !ok {
			errs = append(errs, fmt.Errorf("%w: %s %q", ErrInvalidSelector, field, value))
			continue
		}
		out = append(out, resolved)
	}
	return out, errors.Join(errs...)
}

func oneOf[T ~string](known []T) func(string) (T, bool) {
	return func(v string) (T, bool) { return T(v), slices.Contains(known, T(v)) }
}

func labeled(byLabel map[string]string) func(string) (string, bool) {
	return func(v string) (string, bool) {
		value, ok := byLabel[v]
		return value, ok
	}
}

// orUnspecified makes Unspecified the empty value an Answer has.
func orUnspecified(lookup func(string) (string, bool)) func(string) (string, bool) {
	return func(v string) (string, bool) {
		if v == Unspecified {
			return "", true
		}
		return lookup(v)
	}
}

func pattern(v string) (string, bool) {
	_, err := path.Match(v, "")
	return v, v != "" && err == nil
}

// admits tells if a field admits a value: one that is not set admits all.
func admits[T comparable](field []T, value T) bool {
	return len(field) == 0 || slices.Contains(field, value)
}

// matchesAny tells if any of the patterns, all well formed, matches a name.
func matchesAny(patterns []string, name string) bool {
	name = strings.TrimSpace(name)
	if strings.HasPrefix(name, purlPrefix) {
		if file, _, ok := fromPurl(name); !ok {
			name = file
		}
	}
	name = strings.ToLower(name)
	last := baseName(name)
	return slices.ContainsFunc(patterns, func(p string) bool {
		return matches(p, name) || matches(p, last)
	})
}

func matches(pattern, name string) bool {
	ok, err := path.Match(pattern, name)
	return err == nil && ok
}
