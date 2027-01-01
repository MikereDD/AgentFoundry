# AgentToolKit Engineering Findings

## Record policy

Preserve observed facts, unresolved causes, corrections,
and potential operational improvements separately.

A proposed capability is not an implemented capability.

## F-001 - Interactive exit-code integrity

Origin: EXP-001

Observation:

Separate PowerShell prompt evaluations produced
exit-code values inconsistent with successful command output.

Correction:

Capture LASTEXITCODE immediately within the same
execution block.

Unresolved:

The precise source of the overwritten exit code
was not independently established.

Potential capability:

Execution Integrity.

## F-002 - PowerShell and Bash interoperability

Origin: EXP-002

Observation:

Individual remote native checks succeeded, but the
initial Bash wrapper returned a syntax error.

Correction:

Normalized script termination and filtered carriage
returns during remote script transport.

The corrected script passed syntax and execution checks.

Unresolved:

The exact cause was not isolated because multiple
transport corrections were applied together.

Potential capability:

Shell Interoperability Diagnostics.

## F-003 - Evidence inventory completeness

Origin: EXP-002

Observation:

An incomplete evidence manifest omitted the experiment
checkpoint.

The initial reported verification outcome was inconsistent
with its expected-count condition.

Correction:

Preserved the incomplete manifest, created the missing
checkpoint, regenerated the manifest, and verified exact
inventory membership and hashes.

Unresolved:

The initial contradictory verification output was not
fully explained.

Potential capability:

Evidence Verification.

## F-004 - Incorrect working directory

Origin: EXP-003-B5b

Observation:

A source creation attempt was executed from an
unintended repository.

Qualification failed.

Subsequent inspection reported no corresponding
source files or Git status changes in that repository.

Correction:

Verify directory, module identity, required files,
and destination boundaries before source creation.

Potential capability:

Preflight Verification.

## F-005 - Formatting-sensitive source transformation

Origin: EXP-003-B5c.3

Observation:

An exact multiline replacement failed to match
the formatted Go source.

The replacement guard prevented a source write.

Correction:

Use a narrowly scoped whitespace-tolerant declaration
pattern while retaining exact source fingerprints and
expected replacement occurrence counts.

Unresolved:

The precise cause of the apparent indentation difference
was not independently established.

Potential capability:

Guarded Source Transformation.

## F-006 - Process presence versus progress

Origin: Original AgentToolKit motivating use case

A running process does not establish useful progress.

An absence of recent output does not establish a stall.

Session health must distinguish process presence,
observed activity, evidence progression, provider
interruptions, and unavailable information.

Potential capability:

Session Health.

## F-007 - Process timing and identity limitations

Origin: EXP-003

Elapsed process age is not CPU execution time.

PID alone is insufficient to establish stable process
identity across separate observations.

Creation timestamps and retained handles reduce
identity ambiguity but require qualification.

The standalone Windows timing helper requires
further termination-state review.

Potential capability:

Process Probe.

## F-008 - Cross-build versus native qualification

Origin: EXP-001 and EXP-002

Successful compilation for a target platform does not
establish successful native execution on that platform.

Maintain separate qualification records for build,
native execution, automated testing, and evidence integrity.

## F-009 - Race testing environment limitation

Origin: EXP-001

The Go race test invocation was blocked because
the environment had CGO disabled.

This is an outstanding qualification limitation,
not a successful race test or an observed race defect.

## F-010 - Markdown-to-shell command transport integrity

Origin: DOC-001-C

Observation:

An assistant-generated PowerShell script contained nested
Markdown code fences within document here-strings.

The copied script ended prematurely inside the README
usage section.

PowerShell remained at its continuation prompt.

The operator cancelled the incomplete command using Ctrl+C.

No document writes were observed.

Cause assessment:

The nested Markdown fences conflicted with the enclosing
response code block. This is a command presentation and
transport issue, not an established PowerShell defect.

Correction:

Replace nested fenced examples with indented Markdown
code examples inside the generated PowerShell script.

Retain directory, module, source fingerprint, and
destination existence checks.

Qualification:

Corrected script execution pending at time of drafting.

Potential capabilities:

- Command Transport Integrity.
- Pre-execution Syntax Validation.
- Execution Integrity.

Do not treat an incomplete or cancelled command as
successful execution.


## F-010 - Resolution update

The corrected documentation creation script completed
successfully after nested Markdown fences were replaced
with indented examples.

All four intended documentation files were created
and fingerprinted.

Disposition: PASS for the corrected execution.

The broader command transport integrity capability
remains a future engineering candidate.

## F-011 - Fail-closed governance checks

Origin: DOC-001-E3.1

The initial commit-message hook used conditional grep
checks that did not distinguish a negative match from
a grep execution failure.

The hook was hardened to distinguish:

- Exit 0: prohibited pattern matched.
- Exit 1: no prohibited pattern matched.
- Other exits: inspection failure; reject operation.

Qualification:

- Hardened direct hook tests: 23/23.
- Deterministic failure-injection tests: 5/5.
- Git-managed invocation tests: 6/6.

Engineering implication:

Verification tools must distinguish confirmed negative
results from failures to perform verification.

This principle applies to future AgentToolKit evidence,
preflight, process observation, and execution checks.

Limitations:

Pattern matching cannot establish complete attribution
policy compliance or independently authenticate identity.

The full commit lifecycle remains subject to qualification.

## F-012 - Evidence preservation under version control

Origin: DOC-001-F2

Git tracking qualification confirmed:

- Thirty historical evidence files remain eligible
  for tracking.
- Evidence text conversion is disabled.
- Seven generated binary paths are ignored.
- Executable hook text uses LF attributes.

Engineering implication:

Evidence integrity must be verified across the transition
from working-tree files to staged Git objects.

Tracking eligibility and attributes alone do not prove
that staged object bytes match the original evidence.

Staged-byte verification remains outstanding.


## F-012 - Resolution update

Origin: DOC-001-G3

The initial staged whitespace inspection incorrectly
classified preserved CRLF line endings as trailing
whitespace.

A temporary cr-at-eol rule resolved the line-ending
compatibility issue.

Two intentional Markdown hard breaks remained in the
inherited attribution policy.

The maintainer accepted a narrowly scoped exception
for that fingerprint-verified document.

Final qualification:

- Remaining staged files: 60/60 whitespace PASS.
- Inherited policy fingerprint: MATCH.
- Staged-byte verification: 61/61.
- Historical evidence normalization: none.
- Persistent whitespace configuration changes: none.

Verification rules must respect evidence preservation
requirements and explicitly report accepted exceptions.


## F-013 - PowerShell and .NET working-directory divergence

Status: OBSERVED AND RECOVERED

During EXP-003 evidence consolidation, PowerShell reported
the correct repository location on drive G while the .NET
process working directory remained in the user home
directory on drive C.

A relative path passed to Path.GetFullPath resolved against
the .NET working directory. The subsequent metadata write
failed.

Recovery confirmed:

- All 43 previously copied evidence artifacts remained intact.
- The unintended external destination was absent.
- Explicit absolute-path construction corrected the failure.
- Final evidence checksums verified 47/47.

Engineering implication:

Filesystem operations crossing shell and native API
boundaries must use explicitly resolved absolute paths.
Validate destination boundaries before writing.

Relevant capabilities: Preflight, Execution Integrity,
Guarded Source Transformation and Shell Interoperability.

## F-014 - Repeated SSH transfer interruption

Status: OBSERVED; RECOVERY QUALIFIED; CAUSE UNVERIFIED

During integrated ARM64 deployment and evidence retrieval,
four successful file transfers preceded an SSH connection
failure on each occasion.

A single SSH connection streaming a TAR archive recovered
the complete 22-file evidence inventory.

Remote-to-local fingerprints verified 22/22.
The original partial retrieval verified 4/4.

No firewall changes or service restarts were performed.

The recovery establishes a successful transport method,
not a diagnosis of the underlying network condition.

Relevant capabilities: Execution Integrity, Verify and Doctor.


## F-015 - Native executable resolution across shells

Origin: EXP-004-B3.2

Status: OBSERVED AND RECOVERED

An ARM64 deployment attempted through cmd.exe failed
because SSH could not be resolved in that invocation.

Recovery used explicitly resolved native SSH and TAR
executables through PowerShell.

Remote artifact hashes verified the transferred contents.

The original deployment archive was preserved.
The recovery streamed newly packed existing artifacts.

The precise executable-resolution cause was not isolated.
The TAR producer exit code was not separately captured
during that recovery.

Relevant capabilities: Preflight, Doctor and
Execution Integrity.

## F-016 - Multiline verification expression transport

Origin: EXP-004-C5

Status: OBSERVED AND RECOVERED

A PowerShell multiline result-filter expression failed
after successful automated test execution.

Corrected verification established 404/404 passing
regression subtests and 42/42 targeted subtests.

The ninth protected fingerprint was established during
recovery rather than independently anchored beforehand.

This was a qualification harness issue, not an observed
production comparison defect.

Relevant capabilities: Execution Integrity and
Shell Interoperability.

## F-017 - Linux absolute process timing discrepancy

Origin: EXP-004-F3

Status: OBSERVED; CAUSE UNVERIFIED

Native ARM64 qualification exposed an approximately
327 ms difference between wall-clock-derived process
age and reported elapsed time.

Elapsed progression across the comparison interval
was 1000 ms.

Boot timestamp precision, uptime sampling, clock
adjustments and namespace behavior remain relevant
investigation areas, not established causes.

The observation does not establish an elapsed-time
progression defect or exact absolute timing accuracy.

Preserve the original evidence and investigate
independently when timing qualification resumes.

Relevant capabilities: Process Probe and Session Health.

## F-018 - Activity metadata is not semantic progress

Origin: EXP-004

Status: QUALIFIED CONTRACT; DOCUMENTED LIMITATIONS

Read-only metadata collection and deterministic
comparison establish observable file properties.

A size or modification timestamp change does not
establish useful agent activity.

Unchanged metadata does not establish a stalled agent.

Exact path equality does not establish continuous
filesystem identity.

Native symbolic-link and actual permission-denial
cases remain unqualified.

Fixture content, size and modification timestamps
were preserved during native CLI qualification.
Access-time preservation was not established.

Relevant capability: Session Health.

## EXP-005 - Historical telemetry and qualification findings

Date: 2026-12-29

### Historical source availability

Codex session reconnaissance identified 216 compressed
historical JSONL artifacts.

The newest discovered session artifact was approximately
14 days stale despite more recent Codex activity.

Historical artifact availability does not establish
live provider telemetry availability.

Only one actual historical artifact was qualified.

### Measurement semantics

The selected artifact contained 15 token-count records.

The latest observation reported:

- Context capacity: 475000 tokens.
- Cumulative input: 443767 tokens.
- Cumulative cached input: 403200 tokens.
- Cumulative output: 4031 tokens.
- Cumulative total: 447798 tokens.
- Last reported total: 36471 tokens.
- Primary quota remaining: 54 percent.
- Secondary quota remaining: 50 percent.

The cumulative cached-to-input ratio was approximately
90.86 percent.

This ratio does not independently establish the provider's
complete token accounting semantics.

Cumulative consumption can approach or exceed reported
context capacity without establishing context occupancy.

Historical quota changes cannot be attributed exclusively
to the selected session.

### Timestamp handling

Automatic PowerShell timestamp conversion introduced
a six-hour discrepancy and lost fractional precision.

Preserving the original timestamp strings and parsing
explicit offsets corrected the expected UTC values.

The adapter was correct.

Qualification harness failures must be distinguished
from production defects before remediation.

### Toolchain security

Dependency-only vulnerability review is insufficient.

The initial reachable vulnerability was located in the
Go standard library rather than the approved external
compression dependency.

The effective build toolchain is part of the executable's
security qualification.

All six patched source and binary vulnerability scans
reported no vulnerabilities found.

Scanner results do not establish exhaustive security.

### Structured inventory integrity

Native command output contaminated a PowerShell
structured inventory through the success output stream.

Separate diagnostic output from structured data collection.

Validate inventory membership, required fields and
fingerprints before consuming generated manifests.

Preserve malformed original artifacts when recovering
qualification failures.

### Resource and filesystem qualification

The adapter accepted the qualified 32 MiB decoder
window fixture and rejected the 36 MiB fixture.

Oversized source rejection and final-component symbolic-link
rejection passed on both native platforms.

Configured decoder limits do not establish a hard
process-wide memory ceiling.

Cooperative cancellation does not guarantee interruption
of blocked operating-system reads.

Metadata consistency checks do not establish
cryptographic immutability or complete path containment.

### Evidence provenance

Fourteen original qualification artifacts were preserved.

Eleven remote artifacts matched previously reported
fingerprints.

Three local artifacts were verified during consolidation
without independently anchored earlier file fingerprints.

Not every qualification execution produced a retained
standalone log.

Retrospective qualification summaries must not be
represented as original machine-generated execution logs.

See evidence/EXP-005-Final/QUALIFICATION.md for the
complete qualification disposition and limitations.
