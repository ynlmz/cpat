# cpat

> Copy file paths to your clipboard from the terminal.

[![Go](https://img.shields.io/github/go-mod/go-version/ynlmz/cpat)](go.mod)
[![Release](https://img.shields.io/github/v/release/ynlmz/cpat)](https://github.com/ynlmz/cpat/releases)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ynlmz/cpat/ci.yml?label=CI)](https://github.com/ynlmz/cpat/actions)

<!-- TODO: add demo GIF — record with: brew install vhs -->

## Why?

Ever tried to paste a file path into a message, config, or script but had to
navigate Finder or type the path out by hand? `cpat` solves that in one keystroke.

```shell
ls ~
# Desktop/  Documents/  Downloads/  Movies/  Music/  Pictures/  Projects/
cpat Dow<TAB>   # tab-completes to: cpat Downloads/
# ✓ Copied: /Users/you/Downloads
```

## Install

### Homebrew (macOS + Linux) — recommended

```bash
brew tap ynlmz/cpat
brew install cpat
```

> Completions are installed automatically with Homebrew.

### go install

```bash
go install github.com/ynlmz/cpat@latest
```

### curl (one-liner)

```bash
curl -fsSL https://raw.githubusercontent.com/ynlmz/cpat/main/install.sh | bash
```

## Usage

```bash
# Copy absolute path of a file
cpat notes.txt
# ✓ Copied: /Users/you/Documents/notes.txt

# Copy multiple paths (newline-separated)
cpat notes.txt report.pdf
# ✓ Copied: /Users/you/Documents/notes.txt
# ✓ Copied: /Users/you/Documents/report.pdf

# Copy relative path from current directory
cpat --relative notes.txt
# ✓ Copied: notes.txt

# Copy to clipboard only (no terminal output)
cpat --quiet notes.txt

# Copy without trailing newline
cpat --no-newline notes.txt
```

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--relative` | `-r` | Copy path relative to current directory |
| `--quiet` | `-q` | Copy to clipboard only, suppress terminal output |
| `--no-newline` | | Do not append trailing newline |
| `--version` | `-v` | Print version |
| `--help` | `-h` | Show help |

## Shell Completion

Tab completion works out of the box after setup.

### zsh

```bash
cpat completion zsh > "${fpath[1]}/_cpat"
# Restart your shell, or:
source ~/.zshrc
```

> With Homebrew: completions are installed automatically.

### bash

```bash
cpat completion bash > /etc/bash_completion.d/cpat
```

### fish

```bash
cpat completion fish > ~/.config/fish/completions/cpat.fish
```

## Linux Requirements

`cpat` needs a clipboard tool installed:

| Display Server | Install |
|---------------|---------|
| X11 | `sudo apt install xclip` |
| Wayland | `sudo apt install wl-clipboard` |

`cpat` auto-detects the available tool (wl-copy → xclip → xsel).

## Notes

- `~` expansion is **not** supported — use full paths (e.g. `/Users/you/file`)
- If multiple files are given and any one doesn't exist, **nothing** is copied
- Symlinks are **not** resolved — the path you pass is the path you get

## License

MIT © ynlmz
