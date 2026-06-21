# Security Policy

## Reporting a vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.
Instead, report privately via:

- GitHub's [private vulnerability reporting](https://github.com/redscaresu/mockingbird/security/advisories/new) (preferred).
- Email: `ukashouri@gmail.com` with subject prefix `[security] mockingbird:`.

Include: description, impact, steps to reproduce, affected commit, any mitigations you've identified.

## What to expect

- Acknowledgement within 5 working days.
- Assessment within 14 days of acknowledgement.
- Coordinated disclosure with credit unless you decline.

## Scope

In scope:

- This repository (`redscaresu/mockingbird`).
- Vulnerabilities in the generator itself — a crafted OpenAPI spec, HAR
  capture, or SDK source tree that causes mockingbird to write outside
  `--out <dir>`, execute arbitrary code during generation, or exfiltrate
  filesystem contents.
- Vulnerabilities in the **emitted** mock skeleton that would let a crafted
  HTTP request to the generated mock execute arbitrary code, escape the
  container, or exfiltrate host state. The generated mock is sandboxed by
  Docker; report any path that breaks that sandbox.

Out of scope:

- Issues in dependencies (`go-chi`, `modernc.org/sqlite`,
  `testcontainers-go`, etc.) — please report upstream.
- **Fidelity gaps** in emitted mocks. "The generated mock accepts a request
  the real API would reject" is a fidelity bug, not a vulnerability —
  file a regular issue with the `fidelity` label and include the source
  modality (spec / HAR / SDK) so we can decide which adapter to fix.
- **Auth is intentionally lenient** in emitted mocks. The mocks accept any
  bearer token / client credential pair as long as the *shape* matches
  what the source modality declared — they don't validate the secret
  value. This is by design (the mock's purpose is wire-shape fidelity,
  not credential gatekeeping). Don't report this as a vulnerability.

## Pre-commit hook

`make install-hooks` configures `gitleaks protect --staged` to block
accidental credential commits. The hook also runs `go test ./...`.
Full-history `gitleaks detect` runs in CI.

## Generated mock security guidance

Mockingbird-generated mocks are **for local development and CI only**.
Do not expose them to untrusted networks. They:

- Accept any auth credential whose *shape* matches the source modality.
- Persist state in-process (no encryption at rest).
- Log requests verbosely by default.

If you need a mock fronting untrusted traffic, harden the emitted output
before deployment — `--out` is write-once for a reason, and downstream
hardening is your responsibility.
