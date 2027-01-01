# AgentToolKit Architectural Decisions

These records document accepted development directions
and their rationale.

Pre-Git decisions are retrospective records.

## ADR-001 - Native AgentFoundry component

Status: Accepted

AgentToolKit belongs within AgentFoundry.

Its operational capabilities must remain independent
of individual model providers and optional profiles.

## ADR-002 - Isolated experimental development

Status: Accepted

Develop the initial implementation outside canonical
AgentFoundry to avoid disturbing active development.

Promote qualified source through a separately reviewed
and authorized integration procedure.

## ADR-003 - Go implementation

Status: Accepted

Use Go for portable native executables and cross-platform
development.

Avoid external dependencies unless a demonstrated
requirement justifies their introduction.

## ADR-004 - Observation and interpretation separation

Status: Accepted

Deterministic collectors report facts.

Agents interpret those facts.

Humans authorize consequential actions.

Unknown information must not be converted into
unsupported conclusions.

## ADR-005 - Versioned reporting

Status: Accepted

Provide a shared versioned reporting envelope and
human-readable and JSON output.

Keep collection status separate from health assessment.

## ADR-006 - Nullable process observations

Status: Accepted

Represent unavailable process observations explicitly.

Distinguish unknown values from confirmed absence
and legitimate zero values.

## ADR-007 - Restricted native process access

Status: Accepted

Use read-only native process interfaces and the
minimum access required for supported observations.

Retain process handles during combined Windows
observations to reduce identity ambiguity.

## ADR-008 - Nonblocking termination checks

Status: Accepted

Use nonblocking Windows process-object wait checks
instead of relying on STILL_ACTIVE exit-code semantics.

The earlier standalone timing helper remains subject
to further review.

## ADR-009 - Injectable native operations

Status: Accepted

Use internal function-based dependency injection
for deterministic failure testing.

Do not introduce mutable global test configuration
or an external mocking framework.

## ADR-010 - Evidence integrity

Status: Accepted

Preserve source snapshots, qualification results,
checkpoints, and evidence manifests where applicable.

Verify inventory completeness as well as file hashes.

Local hashes are integrity baselines, not independent
authentication or immutable provenance.

## ADR-011 - Deferred native Linux AMD64 qualification

Status: Accepted

Continue development using the primary Windows AMD64 and secondary Linux ARM64 qualification hosts.

Maintain Linux AMD64 cross-build qualification.

Defer native Linux AMD64 qualification until dedicated
Linux x86-64 hardware is available.

This deferral does not block laboratory development.

## ADR-012 - Development history

Status: Accepted

Maintain permanent chronological development records
alongside genuine local Git history.

Do not fabricate historical commits.

Preserve documented failures, corrections, and limitations.

## ADR-013 - Independent hardware invocation

Status: Accepted

LLM-GKeys remains independent of AgentFoundry.

It may invoke AgentToolKit capabilities without
duplicating their deterministic implementation.

## ADR-014 - Component visual identity

Status: Accepted

Each named AgentFoundry architectural component
will have its own avatar in its README.

Preserve the existing AgentZero avatar.

New artwork remains to be created for:

- AgentDoctrine.
- AgentProtocol.
- AgentOrchestrator.
- AgentCodex.
- AgentToolKit.

Ordinary utility directories do not require avatars.

The final artwork and asset conventions remain pending.


## ADR-015 - Explicit session observation provenance

Status: Accepted

Distinguish directly observed, derived and unavailable
information in session observation contracts.

Preserve individual source timestamps and nullable
metadata without inferring unavailable values.

## ADR-016 - Pure temporal comparison

Status: Accepted

Compare supplied observations without performing
additional collection or modifying target state.

Distinguish appearance, disappearance, identity change,
unchanged metadata and indeterminate observations.

Do not translate these states into productivity,
task completion or health verdicts.

## ADR-017 - Explicit comparison context

Status: Accepted

Aggregate comparison requires compatible observed
system metadata and a caller assertion of common
execution context.

The assertion is not independent authentication.

A two-observation CLI invocation provides a practical
common-context basis without establishing externally
authenticated host or namespace identity.

## ADR-018 - Bounded observation invocation

Status: Accepted

Session Health performs one observation by default.

An optional whole-second interval from 1s through 60s
requests exactly two observations and one comparison.

The delay does not bound total collection duration.

Continuous monitoring and automatic intervention
remain outside this implementation.

## ADR-019 - Provider adapter separation

Status: Accepted

Keep provider and agent-host telemetry collection
separate from portable native session observations.

Do not invent model identity, quota, token consumption,
reasoning configuration or interruption information.

Provider-specific adapters remain EXP-005 scope.

## ADR-020 - Portable telemetry observation contracts

Status: ADOPTED

Provider and agent-host telemetry uses a portable
observation contract separate from native Session Health.

Measurements preserve provenance, source identity,
historical timestamps and derivation basis.

Observed, derived, estimated and unavailable measurements
must remain distinguishable.

Provider-reported observations are not independently
authenticated facts.

Context occupancy, context capacity, cumulative token
consumption and quota percentages are distinct quantities.

Host, provider and model identities remain separate.

Requested and effective reasoning configuration remain
separate observations.

## ADR-021 - Explicit adapter and source selection

Status: ADOPTED

Adapters expose descriptors and collection contracts.

Capability declarations distinguish supported,
unsupported and unknown capabilities.

Adapter and source selection are explicit.

The initial Codex adapter collects historical observations
from explicitly selected JSONL or Zstandard-compressed
JSONL artifacts.

The adapter does not implement automatic discovery,
live monitoring, provider switching or agent intervention.

Read-only collection and metadata consistency checks
do not establish a hardened filesystem sandbox.

## ADR-022 - Maintained Zstandard dependency

Status: ADOPTED

Approve github.com/klauspost/compress v1.21.0 for
historical Codex Zstandard decompression.

A maintained dependency is preferable to implementing
a custom Zstandard decoder or requiring an external
decompression executable at runtime.

Preserve module checksums and upstream licensing material.

The standard-library preference remains applicable.
Additional dependencies require independent justification.

## ADR-023 - Qualified toolchain security

Status: ADOPTED

EXP-005 qualification identified reachable standard-library
vulnerability GO-2026-7038 in Go 1.27.0.

Go 1.27.5 was selected for patched qualification.

Qualified executable builds and vulnerability analysis
must identify the effective toolchain version.

The module minimum Go version does not establish
the security qualification of a particular executable.

Earlier vulnerable builds must not be represented as
patched release candidates.

Future release builds require explicit patched
toolchain enforcement.
