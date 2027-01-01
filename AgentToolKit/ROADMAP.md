# AgentToolKit Roadmap

## 1. Development strategy

AgentToolKit is a native component of AgentFoundry.

Initial development takes place in an isolated laboratory
to avoid disrupting active AgentFoundry and Parallax work.

Progress through discrete experiments, preserving
qualification evidence and development history.

Do not expand an active experiment without explicit
scope review.

## 2. Completed foundations

### EXP-001 - Portable CLI foundation

Status: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

- Portable Go executable.
- Version and help commands.
- CLI argument handling.
- Automated tests.
- Cross-platform builds.
- Native Windows AMD64 and Linux ARM64 execution.
- Evidence and checkpoint preservation.

### EXP-002 - System Probe

Status: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

- Portable system observation contract.
- Versioned reporting envelope.
- Text and JSON rendering.
- System Probe CLI integration.
- Cross-platform qualification.
- Source snapshot and evidence preservation.

## 3. Active development

### DOC-001 - Documentation and repository foundation

Status: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

- A: Read-only inventory - PASS.
- B: Retrospective development history - PASS.
- C: Architecture and decisions - PASS.
- D: Roadmap and integration - PASS.
- E: Git ignore and attribution policy - PASS.
- F: Local Git initialization - PASS.
- G: Initial qualified commit - PASS.

### EXP-003 - Process Probe

Status: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

Closure baseline: authorized local EXP-003 qualification commit.

Final integrated qualification: 564/564 native subtests
and 18/18 public CLI execution checks.

Completed:

- A: Common process observation contract.
- B1/B2: Windows API reconnaissance.
- B3: Windows process snapshot collector.
- B4: Windows process timing collector.
- B5a: Native process-state reconnaissance.
- B5b: Combined Windows process collector.
- B5c.1: Qualified baseline inspection.
- B5c.2: Native operations abstraction.
- B5c.3: Dependency injection integration.
- B5c.4: Deterministic failure injection - 17/17 PASS.
- B5c.5: Process identity and resource cleanup - PASS.
- B5c.6: Windows qualification - PASS WITH DOCUMENTED LIMITATIONS.
- Deterministic Windows collector subtests: 39/39.
- Native Windows platform subtests: 65/65.
- Native Linux ARM64 portable platform subtests: 12/12.
- CLI and platform test compilation: 6/6.
- C1: Linux native interface reconnaissance - PASS.
- C2: Linux collection contract - PASS.
- C3: Linux parsers and timing arithmetic - 106/106 PASS.
- C4: Native Linux collector implementation - PASS.
- C5: Deterministic and native Linux qualification - PASS.
- C6: Linux collector qualification - PASS WITH DOCUMENTED LIMITATIONS.
- Deterministic Linux collector subtests: 29/29.
- Native Linux collector subtests: 8/8.
- Native Linux process lifecycle subtests: 4/4.
- Final native Linux ARM64 platform subtests: 159/159.
- Final Linux platform test cross-builds: 2/2.
- Linux qualification evidence checksums: 11/11.

- D: CLI integration and reporting - PASS.
- E1: Integrated cross-platform artifacts - 12/12 PASS.
- E1: Cross-target static analysis - 3/3 PASS.
- E2: Windows AMD64 native regression - 288/288 PASS.
- E3: Linux ARM64 native regression - 276/276 PASS.
- Public CLI execution checks - 18/18 PASS.
- F2: Final evidence checksums - 47/47 PASS.
- F2: Final evidence inventory - 48/48 PASS.

Final evidence: preserved in the laboratory archive (evidence/EXP-003-Final).

Local closure includes documentation, evidence sealing and Git verification.

Subsequent experiment: EXP-004 - Session Health.
Independent review and canonical integration remain pending.

## 4. Planned foundation experiments

### EXP-004 - Session Health

Status: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

Disposition: PASS WITH DOCUMENTED LIMITATIONS.

Completed:

- A: Portable observation contract.
- B: Read-only activity metadata collection.
- C: Pure process and activity comparison.
- D: Observation and comparison aggregation.
- E: Session Health CLI and reporting.
- F: Integrated cross-platform qualification.
- G1/G2: Evidence consolidation and sealing.

Qualification:

- Windows AMD64 native regression: 664/664.
- Linux ARM64 native regression: 652/652.
- Combined native regression executions: 1316/1316.
- Public CLI execution checks: 18/18.
- Integrated cross-build artifacts: 15/15.
- Cross-target static analysis: 3/3.
- Final evidence checksums: 68/68.
- Final evidence inventory: 69/69.
- Protected source fingerprints: 24/24.

Final evidence: preserved in the laboratory archive (evidence/EXP-004-Final).

Process presence alone does not establish useful progress.
Unchanged metadata alone does not establish a stall.

Provider-specific telemetry and observable provider
interruptions remain EXP-005 scope.

Local closure includes staged integrity verification
and an authorized qualification commit.

### EXP-005 - Provider and host adapters

Status: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

Disposition: PASS WITH DOCUMENTED LIMITATIONS.

Completed:

- A: Baseline reconciliation.
- B: Portable telemetry observation contracts.
- C: Explicit adapter contract.
- D: Historical Codex source reconnaissance.
- E: Historical Codex reference adapter.
- F: Public telemetry CLI integration.
- G: Integrated cross-platform qualification.
- H1: Security remediation and source analysis.
- H2: Patched executable qualification.
- H3: Resource and filesystem boundary qualification.
- H4: Third-party license preservation.

Qualification:

- Native patched regression: six packages per platform.
- Patched executable cross-builds: 3/3.
- Patched source vulnerability scans: 3/3.
- Patched binary vulnerability scans: 3/3.
- Additional native boundary executions: 6/6.
- Original evidence artifacts preserved: 14/14.
- Upstream license files preserved: 10/10.

Qualified toolchain: Go 1.27.5.

Final evidence: preserved in the laboratory archive (evidence/EXP-005-Final).

Local closure was established at authorized qualification
commit 99843a1 with documented limitations.

Live telemetry and additional provider adapters
remain future implementation candidates.

Native Linux AMD64 execution remains deferred.

### EXP-006 - Independent agent review

Status: COMPLETED - REJECT (CORRECTIVE ACTION REQUIRED)

Independently reviewed the frozen EXP-005 candidate (99843a1)
for promotion across:

- Correctness.
- Safety boundaries.
- Portability.
- Failure handling.
- Process identity.
- Resource cleanup.
- Reporting contracts.
- Evidence quality.
- Integration readiness.

Disposition: REJECT - CORRECTIVE ACTION REQUIRED for promotion.
Sealed review evidence is preserved separately under
qualification/EXP-006.

### EXP-007 - Review findings remediation

Status: CLOSED - ACCEPT WITH DOCUMENTED LIMITATIONS

Frozen candidate commit:
155023b4b7848279bfaf88aabd1828e15cbbae2d
(tree 48ef8157df8f3973fb93574dca0fee512b49aa97).

Completed:

- Phases A through E: corrective implementation, test
  strengthening and documentation reconciliation (C-01 through
  C-05, D-01, D-02, A-OBS-001).
- Phase F: consolidated qualification under Go 1.27.5 —
  Windows AMD64 native (145 top-level / 987 pass events, 13/13
  CLI), Linux ARM64 native (143 top-level / 973 pass
  events, 13/13 CLI, 8/8 native C-03), Linux AMD64 cross-build
  (native execution deferred), 6/6 govulncheck source/binary
  scans clean.
- Phase G: evidence consolidation, sealing and authorized
  local candidate freeze.
- Phase H: independent corrective delta review — ACCEPT WITH
  DOCUMENTED LIMITATIONS - READY FOR INTEGRATION CONSIDERATION.

Follow-up items registered from Phase H:

- H-01 (Low, nonblocking): pre-existing invalid UTF-8 hostname
  representation defect in System Probe and Session Health
  system section; registered as a future corrective assignment.
- H-02 (Low, doc): resolved in Foundation Integration Phase A.
- H-03 (Low, evidence): evidence capture gaps recorded for
  future AgentFoundry evidence standards.
- H-OBS-01..03: fingerprint correction, non-distributable
  Phase F binaries (`-trimpath` rebuild required before
  distribution), and Linux 15-byte process-name truncation.

Canonical integration and merge remain on HOLD.

## 5. Future capability backlog

These capabilities are candidates, not authorized
implementation commitments.

### Health

- Agent session observation.
- System resource observations.
- Local LLM runtime diagnostics.
- GPU and accelerator observations.

### Preflight

- Working-directory validation.
- Repository and branch verification.
- Module and project identity verification.
- Required file and dependency checks.
- Authorized scope validation.
- Environment readiness checks.

### Verify

- Evidence inventory verification.
- File fingerprint verification.
- Source baseline verification.
- Schema validation.
- Manifest consistency checks.

### Checkpoint

- Discrete goal completion records.
- Evidence inventory creation.
- Resume-point preservation.
- Handoff readiness verification.

### Doctor

- Environment diagnostics.
- Tool availability and version checks.
- Configuration diagnostics.
- Network and storage observations.

### Execution Integrity

- Deterministic child-process execution.
- Reliable exit-code collection.
- Standard output and error capture.
- Execution duration.
- Timeout and termination reporting.
- Command transport integrity.
- Pre-execution syntax validation.

### Guarded Source Transformation

- Source fingerprint preconditions.
- Expected replacement occurrence counts.
- Destination boundary checks.
- Post-transformation verification.

### Shell Interoperability

- Script encoding observations.
- Line-ending diagnostics.
- Script termination validation.
- Local and remote shell compatibility.

## 6. Platform qualification

Initial platform targets:

- Windows AMD64: primary Windows qualification host.
- Linux ARM64: secondary Linux ARM64 qualification host.
- Linux AMD64: future dedicated Linux workstation.

Continue Windows AMD64 and Linux ARM64 native
qualification throughout laboratory development.

Maintain Linux AMD64 cross-build qualification.

Native Linux AMD64 execution remains deferred until
dedicated hardware becomes available.

This deferral does not block laboratory development
or experiment closure with documented limitations.

## 7. Outstanding engineering obligations

- Native qualification of restricted procfs visibility.
- Independent qualification of Linux time namespaces and wall-clock adjustments.
- Independent qualification of native process races and actual kernel cleanup failures.
- Qualification of simultaneous process and snapshot handle cleanup failures.
- Shared partial-result reporting abstractions beyond
  the qualified command-specific implementations.
- Native activity symbolic-link and permission-denial qualification.
- Independent investigation of the observed Linux timing discrepancy.
- Formal JSON Schema validation.
- Race testing when the environment supports it.
- Native Linux AMD64 qualification.
- Independent review.
- AgentFoundry integration qualification.
- Dynamic qualification of concurrent telemetry source mutation.
- Telemetry filesystem containment and runtime resource hardening
  before unattended collection.
- Distribution-specific third-party license review.
- Patched toolchain enforcement and `-trimpath` rebuild
  verification for future distributable release builds (H-OBS-02).
- Pre-existing invalid UTF-8 hostname representation defect
  in System Probe and Session Health system section (H-01).
- Documented Linux 15-byte `/proc/<pid>/comm` process-name
  truncation limitation (H-OBS-03).

## 8. AgentFoundry integration

The proposed initial integration boundary follows
qualification of the System Probe, Process Probe,
Session Health, and initial adapter foundations.

Independent review precedes promotion.

The exact integration boundary remains subject to
human approval and AgentFoundry readiness.

See INTEGRATION.md.

Integration does not require implementation of
the entire future capability backlog.

## 9. Visual identity

Each named AgentFoundry architectural component
will receive its own README avatar.

Existing artwork:

- AgentZero: preserve existing avatar.

New artwork required:

- AgentDoctrine.
- AgentProtocol.
- AgentOrchestrator.
- AgentCodex.
- AgentToolKit.

Develop a cohesive visual identity using the existing
AgentZero artwork as a reference.

Final artwork, asset placement, and presentation
require separate design approval.

Ordinary utility directories do not require avatars.

## 10. Roadmap maintenance

Update this roadmap at discrete qualified checkpoints.

Distinguish completed, active, planned, deferred,
blocked, and rejected work.

Record implementation details and historical outcomes
in DEVELOPMENT-HISTORY.md.

Record architectural rationale in DECISIONS.md.

Record empirical observations in FINDINGS.md.
