# cpat

[![CI](https://github.com/ynlmz/cpat/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ynlmz/cpat/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/ynlmz/cpat)](https://github.com/ynlmz/cpat/releases/latest)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Copy file and directory paths from your terminal. `cpat` checks that every path exists before changing the clipboard. It copies paths, never file contents.

```console
$ cpat -r "Project Notes.md" src
'Project Notes.md'
src
$ cpat -r --raw "Project Notes.md"
Project Notes.md
```

By default, the clipboard and standard output receive the same text. Use `--raw` for an editor or file picker, `--quiet` to copy silently, or `--stdout` on a remote machine.

## Install

Prebuilt binaries support macOS and Linux on Apple Silicon, ARM64 and x86-64.

```sh
curl -fsSL https://raw.githubusercontent.com/ynlmz/cpat/main/install.sh | sh
```

The [installer](install.sh) downloads the matching [release](https://github.com/ynlmz/cpat/releases/latest), verifies the archive against the published SHA-256 checksum and checks the binary version before replacing `cpat`. Run the same command to update. It needs `curl`, `tar`, and either `shasum` or `sha256sum`. It never requests root privileges or edits shell profiles.

The default location is `~/.local/bin/cpat`. If your shell cannot find it, add the following line to `~/.zshrc` or `~/.bashrc` and start a new shell.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

For another location, pass `CPAT_INSTALL_DIR=/absolute/path` to `sh`. To uninstall the default installation, remove `~/.local/bin/cpat`.

### Homebrew

This repository doubles as a Homebrew tap. The [formula](Formula/cpat.rb) installs the release binary and shell completions. Review it before granting trust. Older Homebrew versions without the `trust` command can skip that line.

```sh
brew tap ynlmz/cpat https://github.com/ynlmz/cpat
brew trust --formula ynlmz/cpat/cpat
brew install ynlmz/cpat/cpat
```

Later, run `brew upgrade ynlmz/cpat/cpat` to update.

### Install with Go

With Go 1.25 or newer and your Go binary directory on `PATH`, run

```sh
go install github.com/ynlmz/cpat@latest
```

### Clipboard support

| Environment | Clipboard provider |
| --- | --- |
| macOS | Built-in `pbcopy` |
| Linux with Wayland | `wl-copy` from `wl-clipboard` |
| Linux with X11 | `xclip` or `xsel` |
| SSH, containers or CI | `--stdout` works without a clipboard |

To copy a remote path to your Mac's clipboard, run this from your Mac, replacing the host and path as needed. The conditional protects your clipboard if the remote command fails.

```sh
path=$(ssh my-host 'cpat --stdout --raw /etc/hosts') && printf '%s' "$path" | pbcopy
```

## Usage

```sh
cpat README.md                     # Absolute path
cpat -r README.md cmd              # One relative path per line
cpat --quiet --raw --no-newline .  # Copy the literal current directory
cpat --stdout --raw README.md      # Print without a clipboard
cpat -- -draft.txt                 # Path beginning with a dash
cpat ./completion                  # File named like a subcommand
```

| Option | Effect |
| --- | --- |
| `-r`, `--relative` | Make paths relative to the current working directory. |
| `-q`, `--quiet` | Copy without printing. Incompatible with `--stdout`. |
| `--stdout` | Print without invoking a clipboard program. |
| `--raw` | Preserve literal paths instead of quoting special characters. |
| `--no-newline` | Omit the final newline. |
| `-v`, `--version` | Print the installed version. |
| `-h`, `--help` | Show usage and examples. |

Paths are absolute by default. Shells expand an unquoted `~` before invoking the program. Symlink names are preserved. A missing file or broken link fails the entire request.

The default format quotes each path for a POSIX shell and appends a newline. Multiple paths are separate lines, not a single argument list. For a single argument at an interactive prompt, use `--no-newline`. Review pasted text before executing it. Literal paths can contain newlines.

## Shell completion

Choose the command for your shell. For Zsh, run it after `compinit`. Bash needs bash-completion.

```sh
source <(cpat completion zsh)    # Zsh
source <(cpat completion bash)   # Bash
cpat completion fish | source    # Fish
```

To load completions in each session, add the matching line to your shell configuration.

## Project

See [contributing](CONTRIBUTING.md) for development and release checks, [changes](CHANGELOG.md) for release notes and [security](SECURITY.md) for private reporting. Licensed under [MIT](LICENSE).
