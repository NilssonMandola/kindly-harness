# Security

Report a vulnerability through [GitHub's private vulnerability reporting](https://github.com/NilssonMandola/kindly-harness/security/advisories/new), not in a public issue.

kindly prints instructions that an AI follows, and writes to a project's instruction files, so reports about either are as welcome as reports about the CLI. It makes no network requests and collects nothing. Releases are built by GitHub Actions from a tag on main, with SHA-256 checksums and [build provenance](https://github.com/NilssonMandola/kindly-harness/attestations) you can check with `gh attestation verify`.
