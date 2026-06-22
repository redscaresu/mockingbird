# Changelog

All notable changes to mockingbird are documented in this file. The format
loosely follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the project will adhere to [Semantic Versioning](https://semver.org/)
once a `v0.1.0` cut ships at S10 close-out.

## [Unreleased]

### Changed

- **Framing pivot (2026-06-22)**: arc plan reframed from "generate a
  mock for any public API" to "generate a *stateful* mock for APIs
  where Prism falls down." Rationale: pure-OpenAPI mocking is
  commoditised by Prism / Mockoon / WireMock. Mockingbird's wedge is
  statefulness (CRUD round-trip, cascade, state machines,
  default-value derivation) and no-spec inputs (HAR + SDK). The four
  sibling fakes exist precisely because Prism wasn't enough — that
  pattern is what mockingbird generalises.
- **Gauntlet small-tier swapped**: Petstore → mockway `lb_with_ip`
  subset. Petstore is a Prism sweet spot; the mockway subset is the
  smallest stateful surface in the sibling-fake family and dogfoods
  "can mockingbird regenerate a hand-built sibling fake?".
- **Slice plan restructured**: S2 promoted to **vertical
  proof-of-wedge kill-switch slice** — IR + OpenAPI adapter +
  minimal LLM stateful augmentation, end-to-end against the mockway
  subset, with a CRUD round-trip test Prism objectively fails. S3-S10
  now deepen each layer horizontally. If S2 doesn't ship green, the
  arc gets killed instead of slow-marching.
- **New IR fields committed**: `StateMachine`, `CascadeRule`,
  `DefaultValueRule`, `IdempotencyKey`. These are what make emitted
  mocks *not Prism*.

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
  (mockway `lb_with_ip` + GitHub subset + OpenAI subset). Includes a
  "Why not Prism?" decision recap and a "stateful by default"
  architectural commitment.
