# AgentToolKit

> Native deterministic operational capabilities for AgentFoundry.

<p align="center">
  <img src="assets/agenttoolkit-avatar.png" alt="AgentToolKit" width="240">
</p>

## Status
Experimental development - version 0.1.

AgentToolKit is currently developed in an isolated laboratory
pending qualification and integration into AgentFoundry.

## Repository status

- Local Git repository initialized on main.
- No remote configured.
- Canonical AgentFoundry integration remains on HOLD.
- Initial qualified baseline commit: c938da4.
- Attribution hook qualification: 23/23 direct tests.
- Git-managed hook qualification: 6/6 tests.
- Historical experiment checksums: 27/27 verified.

## Purpose

AgentToolKit provides reusable deterministic capabilities
for observation, diagnostics, verification, and operational
assurance across agent hosts and model providers.

Deterministic tools collect facts.
LLMs interpret facts.
Humans authorize consequential actions.

## Current capabilities

- Portable CLI foundation.
- Read-only System Probe.
- Versioned text and JSON reporting.
- Qualified experimental Windows Process Probe collector.
- Qualified experimental Linux Process Probe collector.
- Qualified integrated Session Health observation and comparison.
- Portable provider and host telemetry contracts.
- Qualified experimental historical Codex telemetry adapter.

The Process Probe is available through the CLI:

    atk process-probe --pid 1234
    atk process-probe --pid 1234 --json
    atk process-probe --help

The probe reports process identity, existence, parent PID,
name, start time and elapsed milliseconds where available.

Unavailable observations are reported explicitly.
Process existence does not establish useful progress.

On Linux, kernel process names (`/proc/<pid>/comm`) are
limited to 15 bytes; a longer valid UTF-8 process name may
be truncated mid-character by the kernel and reported as
`representation_loss` under the accepted identity policy.

## Session Health

    atk session-health --pid 1234
    atk session-health --pid 1234 --json
    atk session-health --pid 1234 --activity-path "reviewer.log"
    atk session-health --pid 1234 --interval 5s --json
    atk session-health --help

Session Health combines system, process and optional
file activity observations.

An optional interval of 1s through 60s requests exactly
two observations and a deterministic comparison.

The interval is a delay between observations, not a
total execution timeout.

Report status describes observation completeness,
not agent health, productivity or task completion.

Provider-specific telemetry is collected separately
from native Session Health observations.

## Historical telemetry

    atk telemetry --adapter codex --source session.jsonl.zst
    atk telemetry --adapter codex --source session.jsonl --json
    atk telemetry --help

The Codex adapter collects historical context capacity,
reported token consumption and quota-window observations.

Consumer contract:

- Successful collection does not guarantee that a requested
  measurement is available; a valid observation may contain
  unavailable measurements.
- A measured zero is distinct from an unavailable value.
- Missing measurements are neither fabricated nor backfilled
  from earlier records.
- Consumers must evaluate value availability, provenance,
  source, observation time, scope, freshness and derivation
  basis as applicable to their decisions.
- Absence of any matching telemetry event remains a collection
  failure, and invalid observations remain errors.
- Historical observations must not be represented as current
  live measurements, current provider state, context occupancy,
  useful progress or agent health.

## Usage

    atk version
    atk help
    atk system-probe
    atk system-probe --json

## Qualification

- EXP-003 Windows AMD64 native regression: 288/288 subtests.
- Deterministic Windows collector subtests: 39/39.
- Deterministic Linux collector subtests: 29/29.
- Linux parser and timing subtests: 106/106.
- External Go dependencies during EXP-003: zero.
- Windows AMD64: integrated native qualification 288/288.
- Linux ARM64: integrated native qualification 276/276.
- Linux AMD64: integrated cross-build qualification PASS; native execution deferred.

EXP-003 disposition: PASS WITH DOCUMENTED LIMITATIONS.

Integrated Process Probe qualification is complete with
documented limitations.

- Combined native subtest executions: 564/564.
- Public CLI execution checks: 18/18.
- Integrated cross-build artifacts: 12/12.
- Cross-target static analysis: 3/3.
- Final evidence checksums: 47/47.

Final qualification evidence: preserved in the laboratory archive (evidence/EXP-003-Final).

Independent review remains outstanding.
Canonical AgentFoundry integration remains on HOLD.
EXP-004 disposition: PASS WITH DOCUMENTED LIMITATIONS.

- Windows AMD64 native regression: 664/664.
- Linux ARM64 native regression: 652/652.
- Combined native regression executions: 1316/1316.
- Public CLI execution checks: 18/18.
- Integrated cross-build artifacts: 15/15.
- Cross-target static analysis: 3/3.
- Final evidence checksums: 68/68.
- Final evidence inventory: 69/69.

Final qualification evidence: preserved in the laboratory archive (evidence/EXP-004-Final).

Native Linux AMD64 execution remains deferred.
Race testing and independent review remain outstanding.

EXP-005 disposition: PASS WITH DOCUMENTED LIMITATIONS.

- Native patched regression: six packages passed per platform.
- Patched executable cross-builds: 3/3.
- Patched source and binary vulnerability scans: 6/6.
- Additional native boundary executions: 6/6.
- Original qualification artifacts preserved: 14/14.
- Upstream dependency license files preserved: 10/10.

Qualified EXP-005 toolchain: Go 1.27.5.

The project has one external Go module:
github.com/klauspost/compress v1.21.0.

Earlier Go 1.27.0 executables are not qualified release
candidates following the EXP-005 security finding.

Qualification evidence: preserved in the laboratory archive (evidence/EXP-005-Final).

EXP-005 local closure was established at commit 99843a1
with documented limitations.

EXP-006 independently reviewed the frozen candidate (99843a1)
and issued REJECT - CORRECTIVE ACTION REQUIRED for promotion.

EXP-007 disposition: CLOSED - ACCEPT WITH DOCUMENTED LIMITATIONS
(candidate commit 155023b4b7848279bfaf88aabd1828e15cbbae2d,
tree 48ef8157df8f3973fb93574dca0fee512b49aa97).

- All seven original EXP-006 findings (C-01 through C-05,
  D-01, D-02) resolved within stated boundaries.
- Windows AMD64 native qualification (Go 1.27.5): 145 top-level
  tests / 987 pass events, 0 failures; 13/13 public CLI checks.
- Linux ARM64 native qualification (Go 1.27.5):
  143 top-level tests / 973 pass events, 0 failures; 13/13
  public CLI checks; 8/8 native C-03 identity controls.
- Linux AMD64 cross-build, go vet and govulncheck verification:
  PASS; native Linux AMD64 execution remains deferred.
- Independent Phase H review: ACCEPT WITH DOCUMENTED LIMITATIONS
  - READY FOR INTEGRATION CONSIDERATION.

Documented limitations and follow-up items:

- Native Linux AMD64 execution and CGO race testing remain
  deferred.
- Pre-existing invalid UTF-8 hostname representation defect
  (H-01: System Probe and Session Health system section) is
  registered as a nonblocking future corrective assignment.
- Phase F binaries are qualification artifacts only (built
  without `-trimpath`) and are not approved for distribution;
  distributable binaries must be rebuilt from accepted
  integration source with `-trimpath` and verified (H-OBS-02).
- Linux 15-byte process-name truncation may report long valid
  UTF-8 names as `representation_loss` (H-OBS-03).

Canonical AgentFoundry integration and merge remain on HOLD.

## Documentation

- [Architecture](ARCHITECTURE.md)
- [Development history](DEVELOPMENT-HISTORY.md)
- [Architectural decisions](DECISIONS.md)
- [Engineering findings](FINDINGS.md)
- [Development roadmap](ROADMAP.md)
- [AgentFoundry integration](INTEGRATION.md)
- [Git attribution policy](GIT-ATTRIBUTION-POLICY.md)
- [Third-party notices](THIRD-PARTY-NOTICES.md)

## Identity

AgentToolKit is a native component of AgentFoundry,
not a separate permanent project.

A dedicated component avatar will be added during
the AgentFoundry visual identity initiative.
