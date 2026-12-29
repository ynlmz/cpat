# Changelog

## 0.2.0

First packaged release for macOS and Linux on Intel/AMD and ARM64.

- Add `--raw` for literal paths and `--stdout` for remote shells and pipelines.
- Avoid waiting for background clipboard owners on Linux. Bound slow clipboard commands and report failures.
- Validate completion shells and reject conflicting output options.
- Check every input before copying, with regression tests for spaces, quotes, missing paths and option-like filenames.
- Verify downloads with SHA-256 and test installation and upgrades on each release.
