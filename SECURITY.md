# Security

Use the latest stable release. Report suspected vulnerabilities through [GitHub private vulnerability reporting](https://github.com/ynlmz/cpat/security/advisories/new). Include a minimal reproduction, the affected version, and the platform. Keep private filenames and clipboard contents out of reports.

The CLI passes text to the clipboard program on standard input. It never evaluates paths as shell commands. Use trusted clipboard programs on your PATH. For headless environments, use `--stdout` to avoid launching one.

The installer uses HTTPS and compares the archive to the SHA-256 digest published in the same release. This detects a damaged or mismatched download. It does not independently authenticate the publisher. Review the installer before running it, or build from a reviewed Git revision.
