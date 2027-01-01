# AgentToolKit Development History

## Record classification

This document preserves the chronological development
history of AgentToolKit.

Entries preceding local Git initialization are retrospective
records reconstructed from development transcripts,
qualification results, and preserved experiment evidence.

They are not historical Git commits.

Historical `evidence/EXP-*` directories referenced below are
preserved in the laboratory archive rather than in the
public-ready canonical tree.

## Project identity

- Component: AgentToolKit
- Parent project: AgentFoundry
- Experimental version: 0.1
- Reporting schema version: 1.0
- Language: Go
- Experimental executable: atk
- Module: agentfoundry.local/agenttoolkit
- Development host: primary Windows AMD64 development host
- Secondary qualification host: secondary Linux ARM64 qualification host
- Development model: isolated experimental laboratory
- External Go dependencies: none

AgentToolKit is intended for integration into AgentFoundry
as its native deterministic operational toolset.

## 2026-12-28

### Project inception

AgentToolKit originated from operational requirements
identified during Parallax Studio development and
independent reviewer qualification.

The initial motivating use case was a read-only health
check of a running independent reviewer without interrupting,
restarting, duplicating, redirecting, or modifying it.

The architectural direction established a separation
between deterministic observations, agent interpretation,
and human authorization.

An isolated laboratory was established to avoid modifying
the active AgentFoundry and Parallax development baselines.

### EXP-001 - Portable CLI foundation

Disposition: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

Implemented:

- Go module and initial project structure.
- CLI version and help commands.
- Invalid-command handling.
- Automated CLI handler tests.
- Cross-platform build qualification.
- Evidence capture and experiment checkpoint.

Qualification:

- Automated tests: 8/8.
- Static analysis: PASS.
- Windows AMD64 build: PASS.
- Linux AMD64 build: PASS.
- Linux ARM64 build: PASS.
- Native Windows AMD64 execution: PASS.
- Native Linux ARM64 execution: PASS.
- External dependencies: zero.

Findings:

- PowerShell exit codes must be captured immediately.
- Separate interactive prompt evaluations produced
  misleading exit-code observations.
- The exact cause of the prompt discrepancy was not proven.
- Race testing was blocked by the disabled CGO environment.

Evidence:

- evidence/EXP-001/CHECKPOINT.md
- evidence/EXP-001/SHA256SUMS

### EXP-002 - System Probe

Disposition: CLOSED - PASS WITH DOCUMENTED LIMITATIONS

Implemented:

- Portable system observation contract.
- Hostname, OS, architecture, available logical CPUs,
  compiled Go runtime version, PID, and UTC observation time.
- Versioned generic reporting envelope.
- Human-readable and JSON report rendering.
- system-probe CLI integration.
- Collection and output failure handling.
- Cross-platform build and native execution qualification.

Qualification:

- Automated tests: 36/36.
- Static analysis: PASS.
- Cross-platform builds: 3/3.
- Native Windows AMD64 execution: PASS.
- Native Linux ARM64 execution: PASS.
- Evidence inventory verification: 20/20.
- External dependencies: zero.

Findings:

- PowerShell-to-Bash script transport required correction.
- The precise shell interoperability root cause remains
  unverified.
- An incomplete evidence manifest was detected.
- The original incomplete manifest was preserved.
- Corrected evidence inventory and hashes were verified.
- Collection success does not imply system health.

Evidence:

- evidence/EXP-002/CHECKPOINT.md
- evidence/EXP-002/SHELL-INTEROPERABILITY.md
- evidence/EXP-002/SHA256SUMS
- evidence/EXP-002-SHA256SUMS.incomplete

### EXP-003 - Process Probe

Disposition: IN PROGRESS

#### EXP-003-A - Common process observation contract

Status: PASS

Implemented nullable observations for:

- Process existence.
- Parent process ID.
- Executable name.
- Process creation timestamp.
- Elapsed process age.

Unavailable observations are distinct from confirmed
absence and legitimate zero values.

Qualification: 41/41 automated tests.

#### EXP-003-B1/B2 - Windows API reconnaissance

Status: PASS

Inspected the installed Go standard library for native
Windows process enumeration, timing, handle management,
and process-state APIs.

Selected restricted, read-only native process operations.

#### EXP-003-B3 - Windows process snapshot

Status: PASS

Implemented native process enumeration using the Windows
Toolhelp snapshot APIs.

Successful enumeration establishes presence or absence
within the snapshot, not continued process liveness.

Qualification: 48/48 automated tests.

#### EXP-003-B4 - Windows process timing

Status: PASS

Implemented restricted process handle access and retrieval
of creation timestamps and elapsed process age.

Qualification: 56/56 automated tests.

Limitation:

The standalone experimental timing helper requires further
review of its termination-state handling.

#### EXP-003-B5a - Process-state reconnaissance

Status: PASS

Selected nonblocking WaitForSingleObject checks to
distinguish running and terminated process objects.

Avoided reliance on the ambiguous STILL_ACTIVE exit code.

#### EXP-003-B5b - Combined Windows collector

Status: PASS

Combined restricted process handles, snapshot metadata,
creation timestamps, and nonblocking state checks.

Retained the process handle throughout the combined
observation to reduce process identity ambiguity.

Qualification: 63/63 automated tests.

Development incident:

A source creation attempt occurred from an incorrect
working directory. Qualification failed.

Subsequent inspection reported no corresponding source
files or Git status changes in the unintended repository.

The intended laboratory directory was verified before
guarded source creation resumed.

This incident established a practical requirement for
working-directory and module-identity preflight checks.

#### EXP-003-B5c.1 - Baseline inspection

Status: PASS

Verified qualified collector and test source fingerprints.
Inspected the common contract and native Windows collectors.

#### EXP-003-B5c.2 - Native operations abstraction

Status: PASS

Introduced injectable native operations covering:

- Process opening.
- Handle closing.
- Nonblocking state queries.
- Process snapshot collection.
- Process timing retrieval.
- Observation clock.

Qualification: 63/63 automated tests.

The original collector remained unchanged during this step.

#### EXP-003-B5c.3 - Dependency injection integration

Status: PASS

Integrated the native operations abstraction into the
combined Windows process collector.

Preserved the public collector interface and intended
existing production behavior.

An initial exact-text replacement failed because its
multiline pattern did not match the formatted source.

The replacement guard rejected the operation before writing.

A corrected whitespace-tolerant declaration replacement
succeeded while retaining source fingerprint checks and
expected replacement occurrence counts.

Qualification:

- Automated tests: 63/63.
- Formatting: PASS.
- Static analysis: PASS.
- External dependencies: zero.

Qualified source fingerprints:

process_collect_windows.go:
21692D0414BEC5B1B5EBDAD51D6DC4E6C8AF11CD9DE8E117908E95466BE2B8D7

process_native_windows.go:
E93DB1B07380BDFA4E63847CB21BE279E4815D0E1868D4F657C383E4CBDE05E9

process_collect_windows_test.go:
92B9AE48C48E081C224DDA8357D411BE144AA6577AF85F095F4EC4D5B842327F

### DOC-001 - Development history and repository foundation

Disposition: IN PROGRESS

Technical implementation paused at the qualified
EXP-003-B5c.3 boundary to establish permanent project
documentation and genuine local Git history.

#### DOC-001-A - Read-only inventory

Status: PASS

Confirmed:

- Correct isolated laboratory directory.
- Correct Go module.
- No existing Git repository.
- Nineteen Go source and test files.
- Two completed experiment evidence packages.
- No existing root-level project documentation.
- Configured Git identity.

#### DOC-001-B - Retrospective development history

Status: DOCUMENT CREATED - QUALIFICATION PENDING

Established this chronological record from available
development transcripts and qualification evidence.

## Standing limitations

- Native Linux AMD64 execution qualification is deferred
  until dedicated Linux x86-64 hardware is available.
- Linux AMD64 cross-build qualification remains required.
- Race testing remains outstanding.
- Formal JSON Schema qualification remains outstanding.
- Deterministic Windows failure injection remains pending.
- Linux native process collection remains pending.
- Independent agent review remains pending.
- Evidence hashes establish local integrity baselines,
  not independently authenticated provenance.
- Historical records do not substitute for original commits.

## Resume point

Complete DOC-001 before resuming EXP-003-B5c.4:
deterministic Windows failure testing.

Canonical AgentFoundry integration requires a separate
reviewed and authorized promotion procedure.

## History maintenance policy

Record each completed discrete development step with:

- Date and experiment identifier.
- Objective and implementation changes.
- Files added or modified.
- Qualification results.
- Source and evidence fingerprints where applicable.
- Findings, corrections, and outstanding limitations.
- Next development checkpoint.

Preserve failed attempts and corrective actions.

Do not fabricate historical commits or backdate records.
Do not silently rewrite prior qualification findings.


## DOC-001 continuation - Repository foundation

Record date: 2026-12-29

These entries supplement the original retrospective record.
Earlier dispositions are retained as historical observations.

### DOC-001-B - Final disposition

Status: PASS

Development history created and fingerprint verified.

### DOC-001-C - Architecture and decisions

Status: PASS

Created README.md, ARCHITECTURE.md, DECISIONS.md,
and FINDINGS.md.

An initial command transport failure was corrected
by avoiding nested Markdown code fences.

### DOC-001-D - Roadmap and integration

Status: PASS

Created ROADMAP.md and INTEGRATION.md.

Preserved laboratory isolation, deferred native Linux
AMD64 qualification, future integration boundaries,
and component visual identity requirements.

### DOC-001-E - Repository governance

Status: PASS

- Canonical attribution policy copied byte-for-byte.
- Repository ignore and attribute rules established.
- Commit-message hook created and syntax qualified.
- Initial direct hook tests: 17/17.
- Hook hardened to reject grep execution failures.
- Hardened hook qualification: 23/23.
- Historical experiment checksums: 27/27.
- Baseline fingerprints: 9/9.

Canonical attribution policy SHA-256:

06698D6E5B418E97593975ED1379B1CD7ED2197AB00E6332E4E744B58F332646

Hardened commit-message hook SHA-256:

04B12815EE91D655A02E1E47AB27559D89BB5A81D661D0721ECCD6FCFBA6C0A1

The hook supplements mandatory human attribution
verification. It is not a complete policy validator.

### DOC-001-F - Local Git initialization

Status: PASS

- Initialized isolated local repository on main.
- Disabled automatic line-ending conversion locally.
- Configured repository-local core.hooksPath.
- Preserved existing configured Git identity.
- No global Git configuration changes.
- No remote configured.
- Seven generated binaries excluded.
- Sixty-one prospective tracked files observed.
- Thirty historical evidence files retained.
- Evidence text conversion disabled.
- Hook LF attributes verified.
- Git-managed hook qualification: 6/6.
- No staged files or commits at completion.

The direct and Git-managed hook test matrices overlap.
Their combined count represents test executions,
not distinct policy behaviors.

### DOC-001-G - Initial qualified commit

Status: IN PROGRESS

Documentation inspection verified seven original
document fingerprints.

Remaining gates:

- Documentation reconciliation.
- Fresh technical qualification.
- Sensitive-content inspection.
- Staged inventory and byte verification.
- Authorized initial commit.
- Post-commit attribution and integrity verification.

Technical implementation remains paused at
EXP-003-B5c.3.

Resume at EXP-003-B5c.4 after DOC-001 closure.

Canonical AgentFoundry integration and merge remain
on HOLD.


## DOC-001 - Final closure

Status: PASS WITH DOCUMENTED LIMITATIONS

Initial commit local date: 2026-12-28
Initial commit local time: 18:44:34 -0600

The earlier continuation record used the UTC transcript
filename date of December 29. The local execution date
was December 28.

Commit:
c938da465a573bbc3c5266fbdb1ba94e8501cac2

Tree:
d485ce72ce64e0430a89e52ca0ffae32accb1553

Qualification:

- Automated Go subtests: 63/63.
- Static analysis: PASS.
- Source preservation: 19/19.
- External Go module dependencies: 0.
- Hook test executions: 29/29.
- Historical evidence checksums: 27/27.
- Credential pattern inspection: 61 files, zero matches.
- Staged blob verification: 61/61.
- Whitespace qualification: 60/60 plus approved exception.
- Inherited attribution policy fingerprint: MATCH.
- Human author and committer attribution: PASS.
- Commit message and tree integrity: PASS.
- Initial commit exit code: 0.
- Working tree after initial commit: CLEAN.
- Remote repositories: 0.

The inherited policy retains two intentional Markdown
hard breaks. The maintainer accepted this exception.

Historical evidence remains byte-preserved.

Standing limitations:

- Credential inspection is heuristic.
- Native Linux AMD64 execution remains deferred.
- Race testing remains outstanding.
- Independent technical review remains outstanding.

DOC-001 foundation qualification is complete.

Technical resume point: EXP-003-B5c.4.

Canonical AgentFoundry integration remains on HOLD.

## EXP-003-B5c.4 - Deterministic failure qualification

Status: PASS WITH DOCUMENTED LIMITATIONS

Qualification recorded at: 12/29/2026 09:36:47

Baseline commit:
eac2ca6158988743bfce0e88cc4d99ca974b1eca

### Qualified increments

- B5c.4a: Access failures - 4/4.
- B5c.4b: Wait failures and termination - 6/6.
- B5c.4c: Timing failures and invalid timestamps - 4/4.
- B5c.4d: Snapshot inconsistencies - 3/3.

### Qualification

- Automated subtests: 80/80.
- Deterministic failure subtests: 17/17.
- Failure and skip events: zero.
- Static analysis: PASS.
- External Go dependencies: zero.
- Production source modifications: zero.
- Qualified test source fingerprints: 4/4.
- Checkpoint evidence checksums: 5/5.

### Evidence

Directory: evidence/EXP-003-B5c.4

SHA256SUMS SHA-256:
7960CC9199732720C54934A29417CC7001B8531EB76A4B72E996865ADD2B1A4C

### Development incidents

B5c.4b creation preflight encountered an existing
candidate. The candidate was preserved and requalified
without rollback or duplicate implementation.

B5c.4e.2 documentation transformation failed before
writing because the roadmap contained mixed line endings.

Read-only diagnosis confirmed 299 standalone LF endings,
one CRLF ending, and no standalone CR endings.

The corrected transformation uses line-ending-independent
matching and predominant line endings for new content.
Existing document content is not globally normalized.

### Limitations

Native failure conditions were injected deterministically.
Actual operating-system races and clock adjustments were
not reproduced.

Successful-path cleanup, mismatched snapshot PID
validation, and handle-close error handling remain
outstanding.

Race testing and native Linux AMD64 qualification remain
deferred under existing laboratory policy.

The evidence manifest is a local integrity baseline,
not independent authentication.

### Documentation reconciliation

Corrected the stale DOC-001 roadmap status to CLOSED.
The historical 63/63 foundation record remains unchanged.

### Resume point

EXP-003-B5c.5 - Process identity and resource cleanup.

Canonical AgentFoundry integration remains on HOLD.

## EXP-003-B5c.5 and B5c.6 - Windows collector closure

Status: PASS WITH DOCUMENTED LIMITATIONS

Qualification recorded at: 2026-12-29T10:21:05.6390978-06:00

Baseline commit:
37b9ed757c5f3b80b8b348937c17a490e24166e8

### Implementation increments

- Successful process observation and retained-handle identity.
- Snapshot PID validation for retained-handle and fallback paths.
- Process handle cleanup error propagation.
- Preservation of valid observations during cleanup-only failures.
- Preservation of multiple error causes.
- Retirement of the redundant standalone timing helper.
- Integrated creation-time and UTC timestamp qualification.
- Snapshot handle cleanup error propagation.
- Distinction between retrieval failures and cleanup-only failures.
- Final production documentation restoration and candidate freeze.

### Qualification

- Automated regression subtests: 94/94.
- Deterministic Windows collector subtests: 39/39.
- Native Windows platform subtests: 65/65.
- Native Linux ARM64 portable platform subtests: 12/12.
- CLI builds: 3/3.
- Platform test compilation: 3/3.
- Binary integrity: 6/6.
- Static analysis: PASS.
- Failure and skip events: zero in the final regression run.
- External Go dependencies: zero.
- Evidence checksums: 8/8.

Windows qualification covers the native process collector.
Linux ARM64 qualification covers the common process contract
and System Probe, not native Linux process collection.

### Evidence

Directory: evidence/EXP-003-B5c.6

SHA256SUMS SHA-256:
9829E744E26193F09EA86DDC94B4D3DB284C912ED319DE68C626337B9A3B1CD2

The successful Windows and Linux execution logs were
preserved byte-for-byte. The binary manifest records all
six compiled artifacts. Compiled binaries remain outside Git.

### Development and qualification incidents

Deterministic tests exposed missing PID validation and
cleanup error propagation. Expected failing tests preceded
the corresponding production corrections.

The original Windows native test invocation failed with
exit code 2 and an invalid -test argument. Quoted argument
array splatting resolved the issue without rebuilding.
The exact parsing mechanism remains unproven.

The initial Linux ARM64 qualification encountered an unavailable
hostname utility. The recovery read the kernel hostname
through procfs without installing additional packages.

Evidence consolidation initially assumed the existence of
a standalone failed invocation log. Inspection confirmed
that the artifact was unavailable.

The existing evidence was preserved, and consolidation
resumed without recreating historical execution evidence.
The unavailable artifact is explicitly recorded in the
qualification record and checkpoint.

### Limitations

Actual kernel cleanup failures and native PID reuse races
were not independently reproduced.

Simultaneous failures of both handle cleanup operations
were not explicitly qualified.

Race-detector qualification remains outstanding with CGO
disabled. Native Linux AMD64 execution remains deferred
under established owner policy.

The original failed invocation log is unavailable.

Local evidence checksums establish integrity, not independent
authentication. Independent technical review remains outstanding.

### Resume point

EXP-003-C - Native Linux process collector.

Windows functional development is frozen.
Local commit closure follows this documentation update.
Canonical AgentFoundry integration remains on HOLD.

## EXP-003-C - Linux collector closure

Status: PASS WITH DOCUMENTED LIMITATIONS

Qualification recorded at: 2026-12-29T11:26:19.1088624-06:00

Baseline commit:
acf548f56b3ad10c57dcc469edac4366d94cc06e

### Native reconnaissance and implementation

- Linux procfs interface reconnaissance on Linux ARM64.
- Native auxiliary vector clock-frequency discovery.
- Boot timestamp and uptime timing observations.
- Retained process-directory lifecycle reconnaissance.
- Adoption of Go os.Root for process-directory identity.
- Portable process stat, auxiliary vector, boot and uptime parsers.
- Checked integer process timing arithmetic.
- Native Linux process collector and injected operations.
- Initial and final PID and start-tick validation.
- Conservative unknown-existence observations.
- Partial observations when timing is unavailable.
- Preservation of combined retrieval and cleanup errors.

The production implementation requires no external Go
dependencies, CGO, or subprocess invocations.

### Qualification

- Windows-host automated regression: 200/200.
- Native Linux ARM64 platform regression: 159/159.
- Portable platform foundation: 12/12.
- Linux parser and timing subtests: 106/106.
- Deterministic Linux collector subtests: 29/29.
- Native Linux collector subtests: 8/8.
- Native Linux process lifecycle subtests: 4/4.
- Final Linux ARM64 and AMD64 test cross-builds: 2/2.
- Candidate source fingerprints: 16/16.
- Final test binary fingerprints: 2/2.
- Formatting and static analysis: PASS.
- Failures and skipped subtests: zero.
- External Go dependencies: zero.

The native lifecycle test created, observed, terminated
and reaped a disposable test-owned child process.

The process identity remained stable and elapsed time
advanced from 0 to 250 milliseconds.

After termination, procfs retrieval failed with ENOENT.
The collector preserved unknown existence rather than
asserting definitive absence.

### Evidence

Directory: evidence/EXP-003-C6

SHA256SUMS SHA-256:
663B8AFA7CCE2FD6F2D4E225A222EE2A9B80EAF83E3B41299CEEE79A1D58F5E6

- Evidence checksums: 11/11.
- Evidence inventory: 12/12.
- Original native execution logs preserved: 4/4.
- Original evidence copies verified: 8/8.

Final test binaries remain outside Git.

### Development and qualification incidents

The initial Linux collector compilation exposed an
unused import. Its removal restored successful
compilation for both Linux target architectures.

The final native Bash harness used a command group
before an OR-list. Bash errexit may be suppressed
inside that conditional context.

The original log independently contains the overall
Go PASS marker, all 159 passing subtests, qualification
group counts and both binary integrity checks.

Future qualification harnesses must use explicit
status checks or avoid conditional contexts that
suppress errexit.

### Limitations

Actual PID reuse, restricted procfs visibility and
native kernel cleanup failures remain unqualified.

Cleanup failures were tested through deterministic
injection rather than induced in the operating system.

Process existence does not establish active execution
or useful progress.

Boot timestamp precision and uptime sampling limit
timing accuracy. Time namespace and wall-clock
adjustment behavior remain independently unqualified.

Race-detector qualification remains outstanding.

Native Linux AMD64 execution remains deferred under
established owner policy.

Local evidence fingerprints establish integrity,
not independent authentication or technical review.

### Resume point

EXP-003-D - Process Probe CLI integration.

Both native collector implementations are frozen.
Local commit closure follows this documentation update.
Canonical AgentFoundry integration remains on HOLD.


## EXP-003-D through F2 - Integrated Process Probe qualification

Date: 2026-12-29

### CLI integration

The Process Probe is available through:

    atk process-probe --pid 1234
    atk process-probe --pid 1234 --json
    atk process-probe --help

The CLI supports native Windows and Linux collectors,
versioned reporting, explicit unavailable values,
strict PID validation and text-safe diagnostic rendering.

CLI integration added 88 automated subtests.

### Integrated qualification

- Windows AMD64 native subtests: 288/288.
- Linux ARM64 native subtests: 276/276.
- Combined native subtests: 564/564.
- Public CLI execution checks: 18/18.
- Integrated cross-build artifacts: 12/12.
- Cross-target static analysis: 3/3.
- Failed or skipped native subtests: zero.
- External Go dependencies: zero.

Combined totals represent executions across platforms,
not a count of distinct test definitions.

### Evidence preservation

Final evidence directory:

    evidence/EXP-003-Final

Preserved evidence copies: 43/43.
Final evidence checksums: 47/47.
Final evidence inventory: 48/48.
Protected CLI candidate sources: 10/10.

SHA256SUMS fingerprint:

    2F12B9C96C29A5410945C6FF01E4A9D374A631F03E549DE93737E6CDE0805362

Earlier collector evidence remains preserved.

### Recovered incidents

Recurring SSH transport interruptions were recovered
using a single-connection TAR stream.

An evidence metadata writer failed because the PowerShell
provider location differed from the .NET working directory.
Recovery used explicitly constructed absolute paths.

No native qualification was repeated during recovery.
No production source changes were required.

### Qualification disposition

PASS WITH DOCUMENTED LIMITATIONS.

Native Linux AMD64 execution remains deferred.
Independent review remains outstanding.
Canonical AgentFoundry integration remains on HOLD.

Local closure is established by documentation,
staged-byte verification and the authorized qualification commit.

Next experiment: EXP-004 - Session Health.


## EXP-004 - Session Health qualification

Date: 2026-12-29

Disposition: PASS WITH DOCUMENTED LIMITATIONS.

Baseline commit:
2bea8dbeab8d913f7bfaef552a8f95d38599e534

### Implementation

- Portable session observation and provenance contracts.
- Read-only activity metadata collection.
- Pure temporal activity and process comparisons.
- Explicit execution-context compatibility checks.
- Aggregated observation and comparison contracts.
- Strict Session Health argument parsing.
- Injectable collection and interval execution.
- Versioned JSON and text-safe reporting.
- Native CLI dispatch and help integration.

The optional interval requests exactly two observations.
It does not establish a total execution deadline.

### Qualification

- Windows AMD64 native regression: 664/664.
- Linux ARM64 native regression: 652/652.
- Combined native regression executions: 1316/1316.
- Public CLI execution checks: 18/18.
- Native test package executions: 8/8.
- Regression failures and skips: zero.
- Integrated cross-build artifacts: 15/15.
- Cross-target static analysis: 3/3.
- Qualified source fingerprints: 24/24.

Combined totals count executions across platforms,
not distinct test definitions.

Native Linux AMD64 execution remains deferred.

### Evidence

Directory: evidence/EXP-004-Final

- Anchored fingerprints: 7/7.
- Windows output streams: 26/26.
- ARM64 evidence checksums: 30/30.
- Original evidence copies: 65/65.
- Original evidence preservation: 65/65.
- Final evidence checksums: 68/68.
- Final evidence inventory: 69/69.

SHA256SUMS SHA-256:

3DC212B220FC8E3890F36342FFB98BECF2C73E5A7E13D83F810A7776577D8CA1

Original evidence was preserved byte-for-byte.

Compiled binaries and transport archives remain in
the ignored dist directory.

### Development and qualification findings

An initial ARM64 activity-test deployment through cmd.exe
failed to resolve the SSH executable.

Recovery used explicitly resolved native PowerShell
SSH and TAR executables with binary-safe streaming.

A PowerShell multiline test-result filter also failed
after successful test execution. Corrected verification
established the expected regression results.

Native ARM64 observations exposed an approximately
327 ms difference between wall-clock-derived process
age and reported elapsed time.

Elapsed progression was 1000 ms over the comparison
interval. The cause of the absolute discrepancy
remains unverified.

### Limitations and boundaries

Provider telemetry is not implemented or represented
in the current Session Health JSON payload.

Report completeness is not an agent health verdict.
Observed metadata progression is not proof of useful work.

Race testing, formal JSON schema validation and
independent technical review remain outstanding.

Additional limitations are recorded in:

    evidence/EXP-004-Final/QUALIFICATION.md

The Windows regression receipt was verified against
its recorded output hashes but was not independently
anchored before final consolidation.

### Resume point

Following staged integrity verification and authorized
local commit closure:

EXP-005 - Provider and host adapters.

Adapter selection and implementation order require
separate scope review.

Canonical AgentFoundry integration remains on HOLD.

## EXP-005 - Provider and host adapters

Date: 2026-12-29

Disposition: PASS WITH DOCUMENTED LIMITATIONS.

Baseline:

d41a9cb72ab728a7a6a8a581149607291101ae85

### Implementation sequence

- A: Reconciled EXP-004 local qualification closure.
- B: Implemented portable telemetry observation contracts.
- C: Implemented explicit adapter contracts.
- D: Inspected historical Codex telemetry source structure.
- E: Implemented and qualified the historical Codex adapter.
- F: Integrated the public telemetry command.
- G: Completed integrated cross-platform qualification.
- H1: Identified and remediated a toolchain security finding.
- H2: Qualified patched executables.
- H3: Qualified additional resource and filesystem boundaries.
- H4: Preserved upstream dependency licensing material.
- H5: Consolidated qualification evidence and documentation.

### Qualification results

- Windows AMD64 patched native regression: six packages passed.
- Linux ARM64 patched native regression: six packages passed.
- Patched executable cross-builds: 3/3.
- Patched source vulnerability scans: 3/3.
- Patched binary vulnerability scans: 3/3.
- Additional native boundary executions: 6/6.
- Patched Windows historical measurement checks: 17/17.
- Original qualification artifacts preserved: 14/14.
- Upstream license files preserved: 10/10.

Qualified toolchain: Go 1.27.5.

Approved external module:

github.com/klauspost/compress v1.21.0

### Qualification incidents

Historical timestamp conversion initially produced
an incorrect expected UTC timestamp.

Independent source inspection corrected the qualification
harness without modifying production code.

Initial vulnerability analysis identified a reachable
standard-library vulnerability in Go 1.27.0.

Patched qualification used Go 1.27.5.

PowerShell success-stream contamination produced a
malformed executable inventory.

The original inventory was preserved and the corrected
inventory was reconstructed from anchored fingerprints.

No executable rebuilding was required for that recovery.

### Evidence and resume point

Detailed qualification report:

evidence/EXP-005-Final/QUALIFICATION.md

Historical qualification observations and retained
machine-generated artifacts have distinct provenance.

EXP-005 local closure was established by authorized
qualification commit 99843a13646d0d172ee2d6cc4162709821e14b5d
(`feat: qualify historical provider telemetry`), followed by
branding commit 2a673ca6b8bc7d4ec9a7d40e5d2c878de1e7a430
(`docs: add AgentToolKit project avatar`).

### Subsequent review and corrective status (reconciliation)

- **EXP-006 (Independent review):** Reviewed frozen candidate
  99843a13646d0d172ee2d6cc4162709821e14b5d and issued
  REJECT - CORRECTIVE ACTION REQUIRED for promotion. Sealed
  EXP-006 evidence remains preserved externally without
  modification.
- **EXP-007 (Review findings remediation):**
  **CLOSED - ACCEPT WITH DOCUMENTED LIMITATIONS** on branch
  `fix/exp-007-review-findings` at frozen candidate commit
  `155023b4b7848279bfaf88aabd1828e15cbbae2d`
  (tree `48ef8157df8f3973fb93574dca0fee512b49aa97`).
  - Resolved all seven original EXP-006 findings (`C-01`
    through `C-05`, `D-01`, `D-02`) and original `A-OBS-001`
    within stated boundaries across Phases A–E.
  - Phase F consolidated qualification (Go 1.27.5,
    `CGO_ENABLED=0`, `github.com/klauspost/compress v1.21.0`):
    Windows AMD64 native regression (`145` top-level / `987`
    pass events, `0` failures, `13/13` CLI), Linux ARM64
    native regression on Linux ARM64 (`143` top-level / `973` pass
    events, `0` failures, `13/13` CLI, `8/8` native C-03
    controls), Linux AMD64 cross-build and `go vet` passed
    (native execution deferred), `6/6` `govulncheck@v1.11.0`
    scans clean (DB `2026-12-16 21:59:06 +0000 UTC`).
  - Phase G evidence consolidation and authorized local
    candidate freeze completed.
  - Phase H independent corrective delta review issued
    **ACCEPT WITH DOCUMENTED LIMITATIONS - READY FOR
    INTEGRATION CONSIDERATION** (`qualification/EXP-007/H`).

### Phase H follow-up items and observations (recorded in Foundation Integration Phase A)

- **H-01 (Low, nonblocking):** Pre-existing invalid UTF-8
  hostname representation defect in System Probe and Session
  Health system section (silently replaced with `U+FFFD`);
  registered as a documented limitation and future corrective
  assignment.
- **H-02 (Low, doc):** Outdated Phase E/F status wording
  reconciled in Foundation Integration Phase A on branch
  `prep/agenttoolkit-foundation-integration`.
- **H-03 (Low, evidence):** Remote workspace cleanup was
  reported rather than independently evidenced by a retained
  command receipt; raw native CLI/C-03 outputs and scanner
  command/exit receipts were not retained; 42 Phase F/G files
  (including raw regression logs) were unmanifested (current
  hashes recorded in `EXP-007/H/receipts/unmanifested-FG-files.json`).
- **H-OBS-01 (Fingerprint correction):** Independently
  established SHA-256 of `EXP-007\G\freeze\SHA256SUMS` is
  `9e4461b2e70597d2004c4475bb175074dfb3c4ccff5c86815a686c0838bb0545`
  (preserving earlier erroneous references as historical
  records).
- **H-OBS-02 (Binary distribution restriction):** Phase F
  binaries are qualification artifacts only (built without
  `-trimpath`) and are not approved for distribution. Future
  distributable binaries must be rebuilt from accepted
  integration source with `-trimpath` and verified.
- **H-OBS-03 (Linux process-name truncation):** Linux limits
  `/proc/<pid>/comm` to 15 bytes; long valid UTF-8 process
  names may be truncated mid-character by the kernel and
  reported as `representation_loss` under the accepted policy.

Canonical integration and merge remain on HOLD.
