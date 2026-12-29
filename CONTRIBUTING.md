# Contributing to cpat

Use Go 1.25 or newer. Keep the public command, clipboard adapters and path formatting independently testable. Tests must never change a developer's real clipboard.

## Local checks

```sh
go mod tidy -diff
go vet ./...
go test -race -cover ./...
go build -o ./bin/cpat .
./bin/cpat --stdout --relative README.md
```

Run `gofmt` on changed Go files. After changing flags or commands, regenerate the checked-in completions with the newly built binary.

```sh
for shell in bash zsh fish; do
  ./bin/cpat completion "$shell" > "completions/cpat.$shell"
done
```

For packaging changes, install GoReleaser v2 and ShellCheck. Run these commands from the repository root. The installer test uses a local download stub and a temporary directory, including a deliberately damaged archive.

```sh
shellcheck install.sh scripts/*.sh
goreleaser check
goreleaser release --snapshot --clean
sh scripts/test-install.sh
```

Keep pull requests focused and include a regression test for behavior changes. For clipboard issues, include your operating system, shell, display server, clipboard tool and `cpat --version`. Replace personal paths with sample names.

## Maintainer release checklist

1. Update the changelog and confirm CI passed on the intended main commit.
2. Push an annotated stable tag in the form `vMAJOR.MINOR.PATCH`. The release workflow repeats CI before publishing the four archives and `checksums.txt`.
3. Test the public installer in a temporary directory. Verify the version and run `cpat --stdout README.md`.
4. Update the version and four SHA-256 values in `Formula/cpat.rb` from the published checksums. Test the tap with `brew fetch ynlmz/cpat/cpat`.
5. Check the release notes and the download links. Publish corrections under a new version instead of replacing existing archives.
