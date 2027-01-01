# AgentToolKit Integration into AgentFoundry

## 1. Purpose

This document defines the proposed promotion strategy
for integrating AgentToolKit into canonical AgentFoundry.

It does not authorize integration or repository changes.

## 2. Component identity

AgentToolKit is a native AgentFoundry component.

Proposed canonical placement:

    AgentFoundry/
        AgentDoctrine/
        AgentProtocol/
        AgentOrchestrator/
        AgentCodex/
        AgentZero/
        AgentToolKit/

AgentZero remains an optional customization profile.

AgentToolKit must not depend on AgentZero activation.

## 3. Laboratory isolation

Current development location:

    <isolated-laboratory-workspace>/AgentToolKit

Canonical AgentFoundry must remain unaffected by
laboratory implementation and qualification.

Do not create a canonical integration branch until
the integration procedure is explicitly authorized.

## 4. Proposed readiness gate

Before initial promotion, establish qualified foundations
for the following:

- Portable CLI.
- System Probe.
- Process Probe.
- Session Health.
- Initial provider and host adapter contracts.
- Versioned reporting.
- Deterministic failure handling.
- Evidence preservation.

Complete an independent review of a frozen candidate.

Resolve blocking findings or document explicitly
accepted limitations.

The exact promotion boundary remains subject to approval.

## 5. Authority and responsibility boundaries

AgentDoctrine retains governing authority.

AgentProtocol retains procedural requirements.

AgentOrchestrator retains execution coordination.

AgentCodex retains engineering rigor and verification
requirements.

AgentZero remains an optional customization profile.

AgentToolKit supplies deterministic operational
capabilities without assuming those responsibilities.

Tools report observations and explicit failures.

Agents interpret observations within their authorized
scope.

Humans authorize consequential actions.

## 6. Integration preparation

Before promotion:

- Inspect the current canonical AgentFoundry baseline.
- Verify repository, branch, and working-tree state.
- Confirm integration scope and authorized destinations.
- Freeze the qualified laboratory candidate.
- Verify source and evidence fingerprints.
- Review dependencies and platform requirements.
- Review reporting and invocation contracts.
- Establish an explicit rollback procedure.
- Obtain human authorization.

Do not assume historical canonical repository
fingerprints remain current.

## 7. History preservation

Preserve genuine laboratory Git history where practical.

Retain retrospective pre-Git development records.

Preserve completed experiment evidence packages
and their original integrity manifests.

Do not fabricate historical commits.

Do not silently rewrite failed attempts or findings.

Select the final history-preserving integration method
after inspecting the canonical repository.

## 8. Integration execution

Proposed sequence:

1. Establish an authorized integration branch.
2. Introduce the qualified AgentToolKit candidate.
3. Update AgentFoundry architectural documentation.
4. Update the canonical development roadmap.
5. Define operational invocation boundaries.
6. Verify component independence.
7. Execute integration qualification.
8. Preserve evidence and independent review findings.
9. Obtain explicit merge authorization.

This sequence is a proposal, not an execution directive.

## 9. Integration qualification

Required qualification categories:

- Source and history integrity.
- Build compatibility.
- Automated regression testing.
- Native platform execution.
- Reporting compatibility.
- Component responsibility boundaries.
- Read-only diagnostic safety.
- Failure and unavailable-data handling.
- Evidence completeness.
- Documentation consistency.

Native Linux AMD64 execution remains deferred under
the documented laboratory qualification policy.

Any limitation affecting canonical integration must
be disclosed and evaluated at the integration gate.

## 10. LLM-GKeys interoperability

LLM-GKeys remains an independent project.

It may invoke qualified AgentToolKit capabilities
through an explicitly supported interface.

AgentToolKit must not require Logitech hardware,
G HUB, or LLM-GKeys.

LLM-GKeys should not duplicate deterministic
AgentToolKit implementation logic.

The final invocation interface remains pending.

## 11. Visual identity

AgentToolKit will receive a dedicated component avatar
in its canonical README.

The existing AgentZero avatar must be preserved.

Artwork and asset conventions will be coordinated
across the named AgentFoundry components.

## 12. Merge authority

Passing laboratory qualification does not authorize
canonical integration.

Passing integration qualification does not authorize
merging.

Human approval is required at the corresponding gates.

Until explicitly authorized:

    Canonical integration: HOLD
    Canonical merge: HOLD

## 13. Current disposition

Laboratory development remains active.

Qualified foundations:

- EXP-001: Portable CLI.
- EXP-002: System Probe.
- EXP-003: Process Probe.
- EXP-004: Session Health.
- EXP-005: Portable telemetry contracts and historical
  Codex reference adapter.

EXP-004 integrated native regression qualification:

- Windows AMD64: 664/664.
- Linux ARM64: 652/652.
- Public CLI execution checks: 18/18.

Native Linux AMD64 execution remains deferred.

EXP-004 evidence is sealed in the laboratory archive (evidence/EXP-004-Final).

EXP-004 local qualification commit closure is complete.

EXP-005 qualification disposition:
CLOSED - PASS WITH DOCUMENTED LIMITATIONS.

EXP-005 local closure is established by its authorized
qualification commit (99843a1).

EXP-005 evidence: preserved in the laboratory archive (evidence/EXP-005-Final).

Qualified EXP-005 builds use Go 1.27.5 and the approved
github.com/klauspost/compress v1.21.0 dependency.

EXP-006 independent review disposition:
REJECT - CORRECTIVE ACTION REQUIRED against frozen candidate
99843a1 for promotion.

EXP-007 disposition:
CLOSED - ACCEPT WITH DOCUMENTED LIMITATIONS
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

Build and distribution restriction (H-OBS-02):

Phase F binaries are qualification artifacts only (built without
`-trimpath`) and are not approved for distribution. Future
distributable binaries must be rebuilt from accepted integration
source with `-trimpath`, followed by build provenance, privacy
and security verification.

Remaining integration prerequisites:

- Completion of Foundation Integration preparation phases
  (starting with Phase A documentation housekeeping on
  prep/agenttoolkit-foundation-integration).
- Evaluation of documented qualification limitations and
  Phase H follow-up items (H-01, H-03, H-OBS-01..03).
- Current canonical repository inspection and integration plan.
- Explicit owner integration and merge authorization.

Canonical integration and merge remain on HOLD.
