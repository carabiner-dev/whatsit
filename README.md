# whatsit

Tells what a published file is from its name alone: is it software, or
one of the checksums, signatures, SBOMs and documents that go along with
it? It has no dependencies and never reads the file.

## Install

```
go get github.com/carabiner-dev/whatsit
```

## Use

```golang
answer := whatsit.Classify("jq-win64.exe")

answer.Class  // software
answer.Kind   // binary
answer.Format // exe
answer.OS     // windows
answer.Arch   // amd64
```

`Classify` takes a filename, a path, a package url or a container image
reference. When the media type is known, `WithMediaType` settles some of
what the name leaves open.

There are three classes:

| class | what it is | for example |
|---|---|---|
| `software` | what somebody installs, runs, pulls or builds | `cosign-linux-amd64`, `bat_0.26.0_i686.deb`, `install.sh` |
| `not-software` | what goes along with it | `checksums.txt`, `bom.json`, `cosign.sig`, `dSYMs.tar.xz` |
| `unknown` | what the name does not settle | `jq-1.8.2.tar.gz`, `cert-manager.yaml`, `k3s` |

**Unknown is not a no.** To leave noise out, drop what is `not-software`
and keep the rest.

`Platform` reads only the operating system and the architecture, in the
terms of Go's `GOOS` and `GOARCH`.

`Classes`, `Kinds`, `Formats`, `OSes` and `Arches` list every value an
answer may have, to offer them in a menu or check what a user typed.

## The names behind the rules

[`testdata/names.tsv`](testdata/names.tsv) has the names of the files of
real releases, with what the rules answer for each. A test holds the rules
to it, so a change of rule shows every answer it changes:

```
go test -run TestNames -update
git diff testdata/names.tsv
```

To teach it a name, add a line with any answer, run the update and fix the
rules until the answer is right.

A name only says so much. An archive for a platform is taken for a
program, so `electron-linux-x64-debug.zip`, which holds debug symbols, is
called software.
