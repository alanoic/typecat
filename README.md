<div align="center">

<img src="assets/logo.png" alt="typecat logo: a cat peeking over a terminal window" width="180">

# typecat

**Like `cat`, but your files come out in catspeak.**

[![CI](https://github.com/alanoic/typecat/actions/workflows/ci.yml/badge.svg)](https://github.com/alanoic/typecat/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/alanoic/typecat?sort=semver)](https://github.com/alanoic/typecat/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/alanoic/typecat.svg)](https://pkg.go.dev/github.com/alanoic/typecat)
[![Go Report Card](https://goreportcard.com/badge/github.com/alanoic/typecat)](https://goreportcard.com/report/github.com/alanoic/typecat)
[![Go version](https://img.shields.io/github/go-mod/go-version/alanoic/typecat)](go.mod)
[![License: GPL v3](https://img.shields.io/github/license/alanoic/typecat)](LICENSE)

[Install](#-install) · [Usage](#-usage) · [How it works](#-how-it-works) · [Development](#-development) · [Releasing](#-releasing)

</div>

---

Typecat is a command-line utility that translates text files into "lolcat" or "catspeak". Instead of letting your terminal spout boring prose, typecat gives your files the meow treatment they deserve.

```console
$ typecat story.txt
TEH QUICK BROWN FOX JUMPS OVAR TEH LAZY DOG.
DIS IZ DEMONSTRATION OV TEH TYPECAT UTILITY.
```

## 📦 Install

### Download a binary

Grab the archive for your platform from the [latest release](https://github.com/alanoic/typecat/releases/latest). Builds are available for Linux, macOS and Windows on both `amd64` and `arm64`. Unpack it and put `typecat` (or `typecat.exe`) somewhere on your `PATH`.

Each release includes a `checksums.txt` so you can verify the download:

```sh
sha256sum --ignore-missing -c checksums.txt
```

### With Go

Requires Go 1.25 or newer.

```sh
go install github.com/alanoic/typecat@latest
```

### From source

```sh
git clone https://github.com/alanoic/typecat.git
cd typecat
make build        # binary ends up in ./bin
```

## 🐾 Usage

```text
Usage: typecat [options] <path-to-file>

Options:
  -h, --help   show this help and exit
  --version    print version information and exit
```

| Command | What it does |
| --- | --- |
| `typecat notes.txt` | Print `notes.txt` translated into catspeak |
| `typecat --version` | Print the version, plus the commit and build date when known |
| `typecat -h` or `typecat --help` | Show help |

The translation is written to stdout. Errors go to stderr, and typecat exits with code 1 if the file can't be read (2 for an unknown flag), so it works in scripts and pipelines.

### Example

**Input**

```text
The quick brown fox jumps over the lazy dog.
This is a demonstration of the typecat utility.
```

**Output**

```text
TEH QUICK BROWN FOX JUMPS OVAR TEH LAZY DOG.
DIS IZ DEMONSTRATION OV TEH TYPECAT UTILITY.
```

## 🧶 How it works

1. typecat reads the whole file.
2. Every word (letters in any language, digits and apostrophes, straight or curly) is looked up, case-insensitively, ignoring quotes around it, in a dictionary of about 2,250 catspeak translations, so `the` becomes `TEH` and `it's` becomes `IZ`.
3. Words the dictionary doesn't know are simply SHOUTED in uppercase. Some words, like `a`, are dropped entirely.

The dictionary lives in [`internal/catspeak/data/dictionary.yml`](internal/catspeak/data/dictionary.yml) and is embedded into the binary with Go's `embed` package, so the executable is fully self-contained.

## 🛠️ Development

```text
.
├── main.go                      # entry point and version info
├── internal/
│   ├── cli/                     # flags, file reading, output
│   └── catspeak/                # the translation and its dictionary
│       ├── data/dictionary.yml
│       └── testdata/            # golden-file test fixtures
├── .github/workflows/           # CI and release pipelines
├── .goreleaser.yaml             # release build configuration
└── Makefile
```

Common tasks (run `make help` for the full list):

| Command | What it does |
| --- | --- |
| `make build` | Build `./bin/typecat` |
| `make run FILE=README.md` | Build and run on a file |
| `make test` | Run the tests with the race detector |
| `make cover` | Run the tests with a coverage report |
| `make lint` | Run [golangci-lint](https://golangci-lint.run/welcome/install/) |
| `make check` | Run vet, lint and tests, the same checks as CI |
| `make release-snapshot` | Build every release archive locally, without publishing |

### Continuous integration

Every push to `main` and every pull request runs:

- **Lint**: checks that `go.mod` is tidy, then runs `go vet` and golangci-lint.
- **Test**: runs `go test -race` on Linux, Windows and macOS, plus the latest Go release.
- **Vulnerability check**: runs `govulncheck` against the Go vulnerability database.
- **Release dry run**: builds every release archive with GoReleaser, without publishing anything.

Dependabot keeps Go modules and GitHub Actions up to date every week.

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to propose changes.

## 🚀 Releasing

Releases are cut by pushing a [semantic version](https://semver.org) tag:

```sh
git checkout main && git pull
git tag -a v1.1.0 -m "v1.1.0"
git push origin v1.1.0
```

The [Release workflow](.github/workflows/release.yml) then runs the tests and uses [GoReleaser](https://goreleaser.com) to build every platform, attach the archives and checksums, and publish a GitHub Release. The release notes are generated from the merged pull requests and grouped by label (see [`.github/release.yml`](.github/release.yml)), so the [Releases page](https://github.com/alanoic/typecat/releases) is the changelog. Tags with a suffix such as `v1.2.0-rc.1` are marked as pre-releases.

## 🙏 Credits

- The dictionary is adapted from [lolspeak](http://www.dribin.org/dave/lolspeak/) by Dave Dribin.
- The dictionary file itself comes from the [lolspeak](https://github.com/matthewhadley/lolspeak) project by Matthew Hadley.

## 📄 License

typecat is free software, licensed under the [GNU General Public License v3.0](LICENSE).
