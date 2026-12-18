# Contributing to typecat

Thanks for wanting to make typecat better! 🐱

## Getting started

You need [Go](https://go.dev/dl/) 1.25 or newer. For linting you also need
[golangci-lint](https://golangci-lint.run/welcome/install/) v2.

```sh
git clone https://github.com/alanoic/typecat.git
cd typecat
make check   # vet, lint and tests
```

## Making a change

1. Create a branch from `main`, for example `fix/nul-byte-output` or `feature/stdin`.
2. Make your change and add or update tests. Transform tests live in
   `internal/catspeak/catspeak_test.go`, and larger samples go in
   `internal/catspeak/testdata/`.
3. Run `make fmt` and `make check` before you push.
4. Open a pull request. CI must pass, and `main` needs one approving review.

## Labels and release notes

Release notes are generated from merged pull requests, so give each pull
request a clear title and one of these labels:

| Label | Section in the release notes |
| --- | --- |
| `breaking` | 💥 Breaking changes |
| `feature` / `enhancement` | ✨ Features |
| `bug` / `fix` | 🐛 Bug fixes |
| `documentation` | 📚 Documentation |
| `dependencies` | 📦 Dependencies |
| `skip-changelog` | Left out of the release notes |

Anything else goes under 🔧 Maintenance.

## Editing the dictionary

The dictionary is `internal/catspeak/data/dictionary.yml`. Keys are uppercase
English words and values are their catspeak translation. An empty value (`""`)
drops the word from the output. Keep the file sorted alphabetically.
