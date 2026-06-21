# Changelog

All notable changes to mockingbird are documented in this file. The format
loosely follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the project will adhere to [Semantic Versioning](https://semver.org/)
once a `v0.1.0` cut ships at S10 close-out.

## [Unreleased]

### Added

- **S1 scaffold** — Apache-2.0 LICENSE, AGENTS.md, README, Makefile,
  go.mod (`github.com/redscaresu/mockingbird`, go 1.25),
  CONTRIBUTING/SECURITY/CODE_OF_CONDUCT, `.githooks/pre-commit` mirroring
  the sibling fakes, gitleaks config, CI workflow.
- **CLI flag contract** at `cmd/mockingbird/main.go`: `--from-openapi`,
  `--from-har`, `--from-sdk`, `--out`. All generation paths return
  "not yet implemented" until the matching slice lands.
- **Founding arc plan** at `docs/plans/mockingbird-arc-plan.md` —
  10-slice plan, mature scope, reference-API gauntlet win condition
  (Petstore + GitHub subset + OpenAI subset).
