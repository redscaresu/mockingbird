# Contributing to mockingbird

`mockingbird` is a generator: it emits a Docker mock + `testcontainers-go`
module for any public HTTP API, from an OpenAPI spec, HAR capture, or SDK
source tree. It's the fifth sibling in the [InfraFactory](https://github.com/redscaresu/infrafactory)
family of mocks — the meta-mock that extracts and generalises the pattern
the four hand-built sibling fakes converged on.

AI coding agents should start with [`AGENTS.md`](AGENTS.md) and
[`docs/plans/mockingbird-arc-plan.md`](docs/plans/mockingbird-arc-plan.md).

## TL;DR

1. Open an issue first for non-trivial changes (especially new adapters
   or new IR fields).
2. Each adapter / codegen feature lands as a **bundle**: adapter +
   IR additions + codegen updates + examples + contract-audit
   additions — all in one PR.
3. `make test` must be green; pre-commit hook enforces.
4. Pre-commit hook (`make install-hooks`) runs `gitleaks` + `go vet` +
   `gofmt` + whitespace check + YAML/JSON parse + `go test`.
5. **Generated output is write-once.** Don't add two-way-merge logic.

## Setup

Required: Go 1.25+, `make`. Optional: `gitleaks`, Docker (for the
container-build path tests), `gh` (for PR workflow).

```bash
git clone https://github.com/redscaresu/mockingbird.git
cd mockingbird
go mod download
make install-hooks
make build
make test
```

## Standing rules

- **Fix at source.** A bug in a generated mock is a codegen / adapter / IR
  bug in mockingbird; never hand-patch the generated output.
- **Spec-first / capture-second / SDK-third** reconciliation when multiple
  modalities feed one generation. See arc plan § "Spec-first ... adapter
  priority".
- **Reverse-fidelity rule.** If the source modality doesn't declare a
  constraint, the generated mock doesn't enforce it. Don't add
  validation that the spec/capture/SDK didn't show.
- **Generated output is write-once.** Two-way merge is out of scope.
- **No CI nightly LLM jobs without explicit ask.** Mockingbird's
  LLM-augmentation runs on demand (`MOCKINGBIRD_ENABLE_LLM=1`), not
  every push.
- **testify-first** for assertions where it improves readability. See
  arc plan § "Standing rules inherited".

## Adapter additions

When adding a new adapter:

1. Add input fixture under `examples/<modality>/<api>/input/`.
2. Add expected IR under `examples/<modality>/<api>/expected-ir/`
   (golden file).
3. Write the adapter in `internal/adapter/<modality>/`.
4. Add `TestAdapter<modality>_<api>` round-tripping input → IR.
5. If the adapter discovers input the IR can't express, fix the IR
   first — do NOT lossy-cast.

## Codegen additions

When extending the codegen (new IR field → new emitted shape):

1. Add the IR field with a comment explaining what it captures and what
   it deliberately omits.
2. Update `internal/codegen/handlers.go` to emit for the new field.
3. Add expected-handlers fixture under `examples/<modality>/<api>/expected-handlers/`.
4. Update `internal/verify/contract.go` with the corresponding
   contract-test axis.
5. Land all four in one PR.

## Anti-nitpick rule

Codex review loops are a real correctness tool but will produce style
nitpicks indefinitely. **Filter:**

- ✅ Act on: wire-shape correctness, missing contract-test coverage that
  hides a behavioural assumption, broken auth/security in generated
  mocks, idempotency violations, adapter bugs that drop spec content.
- ❌ Ignore: "could be more idiomatic", repeat findings on patterns
  matching sibling conventions, suggestions to add tests that don't pin
  behaviour we'd accept changing later.

Stop iterating when codex returns either two consecutive
`NOTHING_TO_IMPROVE` or two consecutive passes where every finding is
in the "Ignore" category. Document declined findings in
`docs/review-passes/passN.md`.

## Code of Conduct

See [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md). Reports go to
`ukashouri@gmail.com`.

## License

By contributing, you agree your contributions are licensed under
[Apache-2.0](LICENSE).
