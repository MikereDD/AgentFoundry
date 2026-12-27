# AgentFoundry design backlog

These are future design objectives, not assignments, milestones or implementation approvals. The headings identify the component responsible for each question, not software that must be built. See `ARCHITECTURE.md`, section "Component contracts".

Build continuity before automatic switching. Keep a practical manual workflow independent of orchestration software. Optimize verified engineering value rather than isolated token consumption. Agreement among agents does not establish correctness.

## AgentDoctrine — authority and decision limits

- **Human decision safeguards.** Identify where consequential operations need explicit human decisions. Preserve human authority over assignments, expenditure and the effects of execution.
- **Resource-bounded investigation.** Clarify how decision-makers distinguish hard ceilings from advisory thresholds and what remains unresolved at a limit.

## AgentProtocol — continuity and reassessment

- **Portable execution checkpoints.** Determine what another participant needs to resume safely without relying on the original session.
- **Cross-provider recovery and reassignment.** Define how to reconcile unknown outcomes, preserve restrictions and establish a successor’s authority before considering a provider change.
- **Diminishing-return detection and reassessment.** Identify when another attempt is unlikely to change a decision and when a different method warrants consideration.

## AgentCodex — guidance and comparative evidence

- **Task-aware model selection.** Compare capabilities against task requirements, evidence and authorized resource constraints rather than reputation alone.
- **Adaptive reasoning-level selection.** Relate reasoning depth to task difficulty, observed performance and permitted resources without assuming authority to switch.
- **Empirical comparison of model and reasoning-level performance.** Compare like tasks under comparable conditions, including defects, rework and verification effort.
- **Development and qualification environment suitability.** Determine when an existing environment supports the intended claim and when a different environment is justified.
- **Cost per accepted, verified deliverable.** Include unsuccessful attempts, review, qualification and human effort; distinguish missing measurements from zero cost.
- **Framework and coordination overhead.** Compare documentation, handoff, review and intervention effort with a practical manual baseline.
- **Value of additional agents.** Measure when improved coverage, faster completion or fewer defects justify marginal cost and coordination effort.

## AgentOrchestrator — optional coordination design

- **Multi-LLM collaboration patterns.** Compare division of work, challenge and reconciliation with a single-agent workflow.
- **Mixture of Agents (MoA).** Examine when combining proposals adds value and how to surface disagreement and shared errors for evidence-based review.
- **Provider quota and resource monitoring.** Distinguish actual provider telemetry from cached observations, estimates and unavailable measurements. Preserve source and freshness.
- **Predictive resource budgeting.** Assess likely remaining costs and uncertainty against authorized limits without treating forecasts as permission to spend.
- **Cumulative cross-agent resource monitoring.** Examine aggregate expenditure and duplicated work across directing, executing, reviewing, qualifying and coordinating roles.
