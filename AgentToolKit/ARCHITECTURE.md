# AgentToolKit Architecture

## 1. Architectural purpose

AgentToolKit supplies deterministic operational capabilities
to the AgentFoundry ecosystem.

It must remain provider-independent and must not require
a particular LLM, agent host, or customization profile.

## 2. Authority boundaries

AgentFoundry components retain their distinct responsibilities:

- AgentDoctrine: governing authority and principles.
- AgentProtocol: procedures and operational rules.
- AgentOrchestrator: execution and coordination.
- AgentCodex: engineering rigor and verification.
- AgentZero: optional customization profile.
- AgentToolKit: deterministic operational capabilities.

AgentToolKit does not establish governing authority,
override approvals, or independently authorize actions.

## 3. Implementation layers

    CLI and invocation interfaces
                |
    Reporting and command handlers
                |
    Portable observation contracts
                |
    Platform-specific collectors
                |
    Native operating system interfaces

Provider and agent-host adapters form separate telemetry
integration layers alongside native platform collectors.

## 4. Current source structure

    cmd/atk/
    internal/platform/
    internal/report/
    internal/session/
    internal/telemetry/
    internal/telemetry/codex/
    schemas/
    docs/
    tests/
    evidence/

Some directories are reserved for future implementation.

## 5. Portable observation contracts

Collectors return factual observations and explicit errors.

Unavailable observations must remain distinguishable from:

- Confirmed absence.
- Confirmed presence.
- Legitimate zero values.
- Successful collection.

Process existence must not be inferred solely from
an unsuccessful or access-denied query.

## 6. Reporting contract

Reporting schema version: 1.0.

The reporting envelope contains:

- Schema version.
- Tool identity.
- Tool version.
- UTC observation timestamp.
- Collection status.
- Observation data.
- Structured issues.

Defined collection statuses:

- ok: requested observations successfully collected.
- partial: some requested observations unavailable.
- error: collection did not produce a usable result.

Collection status is not a health assessment.

Partial-result handling is implemented in the integrated
Process Probe and Session Health command handlers.

Formal machine-readable schema validation remains
outstanding.

The Session Health envelope timestamp identifies report
generation. Nested observations retain their individual
collection timestamps.

## 7. Windows process observation

The experimental Windows collector uses:

- Restricted process handles.
- Toolhelp process snapshots.
- Native process creation timestamps.
- Nonblocking process-state checks.
- Retained handles during combined observation.

The native operations abstraction enables deterministic
failure injection without requiring modification of
external processes.

A process observation does not guarantee continued
liveness after collection.

## 8. Safety boundaries

Read-only diagnostic operations must not:

- Interrupt or terminate target processes.
- Restart or duplicate agent sessions.
- Redirect ongoing execution.
- Modify target configuration.
- Change provider or reasoning settings.
- Bypass approval requirements.
- Modify collected evidence.

Future consequential operational capabilities require
separate authorization and explicit safety contracts.

## 9. Planned capability families

- Health and session observation.
- Preflight verification.
- Evidence verification.
- Checkpoint management.
- Execution integrity.
- Shell interoperability diagnostics.
- System diagnostics.

These capabilities are planned, not currently implemented
unless explicitly identified in the development history.

## 10. External integrations

LLM-GKeys may invoke qualified AgentToolKit capabilities
through an appropriate interface.

LLM-GKeys remains an independent project.

Neither project should duplicate the other's core logic
or require the other for standalone operation.

## 11. Portability

Initial target platforms:

- Windows AMD64.
- Linux ARM64.
- Linux AMD64.

Native Linux AMD64 qualification is deferred until
dedicated hardware becomes available.

Cross-build success must not be represented as native
runtime qualification.


## 12. Session observation architecture

The internal/session package implements portable session
observation, activity collection, pure comparison and
aggregation contracts.

Observation provenance distinguishes:

- observed: directly collected information.
- derived: information calculated from observations.
- unavailable: information not established.

System, process and activity observations retain their
individual timestamps. An aggregate observation does
not imply simultaneous collection.

Activity collection uses read-only file metadata queries.
It does not read log or evidence contents.

Symbolic links are followed by the native metadata query.
Path equality does not establish continuous file identity.

## 13. Temporal comparison

Comparison is a pure operation over supplied observations.

Process comparison considers requested PID, existence,
creation timestamps and observation ordering.

Activity comparison considers exact paths, existence,
size changes and modification timestamp changes.

Unavailable inputs remain distinguishable from unchanged
metadata and legitimate zero differences.

Aggregate comparison requires a common execution-context
assertion and compatible observed system metadata.

This is not independent authentication of host, process
namespace or filesystem identity.

## 14. Session Health invocation

The session-health command supports a single observation
or exactly two observations separated by a bounded delay.

Collection, waiting, reporting and clock dependencies
are injectable for deterministic qualification.

Exit codes:

- 0: requested observations and comparisons obtained.
- 1: incomplete observation, comparison or reporting failure.
- 2: invalid command syntax.

Confirmed absence and observed identity changes are valid
observations, not automatic collection failures.

No health score or productivity verdict is generated.

No background monitoring, agent intervention, automatic
checkpointing or provider configuration changes occur.

Provider and agent-host observation adapters remain
separate from native Session Health observations.

## 15. Portable telemetry architecture

The internal/telemetry package defines provider-independent
measurement, observation and adapter contracts.

Measurement provenance distinguishes:

- observed: directly collected source information.
- derived: calculated from source information.
- estimated: explicitly identified estimates.
- unavailable: information not established.

Preserve source identity, measurement timestamps and
derivation basis where applicable.

Observed provider reports are not independently
authenticated facts.

Context occupancy, context capacity, cumulative token
consumption and quota measurements remain distinct.

Host identity, provider identity and model identity
must not be treated as interchangeable.

Requested and effective reasoning configuration
remain separate observations.

Adapter descriptors declare supported, unsupported
or unknown capability categories.

Adapter selection and source selection are explicit.
Capability declarations do not authenticate a source.

## 16. Historical Codex reference adapter

The internal/telemetry/codex package implements the
initial historical reference adapter.

It reads explicitly selected JSONL or Zstandard-compressed
JSONL files and reports the latest token-count observation.

The parser and compression boundary remain separate.

Collection uses bounded input processing, cooperative
cancellation and read-only source access.

The adapter rejects final-component symbolic links
and checks source identity and metadata consistency.

These checks do not establish a hardened filesystem
sandbox or cryptographic source immutability.

The telemetry command uses reporting envelope schema 1.0.
The envelope timestamp identifies report generation;
nested timestamps identify historical observations.

No automatic source discovery, live monitoring,
provider switching or agent intervention is implemented.

The maintained Zstandard dependency is
github.com/klauspost/compress v1.21.0.

Qualified EXP-005 builds use Go 1.27.5.

See evidence/EXP-005-Final/QUALIFICATION.md for
qualification details and outstanding limitations.
