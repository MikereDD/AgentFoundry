# AgentFoundry roadmap

**M01, M02 (AF-M02-004/D40), M03 (AF-M03-007-E/D71) and M04 are closed at document level. AgentProtocol is effective under AF-M03-005/D59. The Project Owner has adopted AgentCodex as practical guidance, AgentOrchestrator as a document-level coordination architecture and AgentZero as an optional customization foundation. AgentZero remains inactive. M05 practical validation began and is suspended; completion of M05 is not required for the initial documentation release, while the rest of M06 still depends on M05 evidence. The framework has not completed operational qualification. Initial documentation release candidate prepared; public publication requires explicit owner authorization.**

This roadmap describes the framework in `README.md`. It is not a schedule or authorization to begin later work. See `ARCHITECTURE.md`, section "Component contracts", for responsibility boundaries.

The owner authorized early preservation of a governance lesson in `AgentCodex/CaseStudies/AGENT-SCOPE-001-CADENCE-V1.9.0.md` and future objectives in `BACKLOG.md`. Neither starts or completes general M04 work. Verified integration on December 25, 2026 satisfied D21. The standalone policy in `AgentDoctrine/AGENT-SCOPE-001.md` is adopted and mandatory. It remains independent of the adopted consolidated doctrine.

Each completion gate concerns evidence submitted for review. Each approval gate concerns a human decision. The Chief Director reviews submissions and recommends a disposition to the Project Owner. The proposed checks below are not adopted policy. A hold, failed check or deferred decision remains visible rather than counting as a pass.

**AgentZero placement:** Define the limits in M02 and the handoff in M03. Develop the optional AgentZero reference profile in M04 alongside reusable examples, not as a dependency of AgentCodex. Validate it in M05 before considering automation. No separate milestone is proposed.

**AgentToolKit foundation integration:** The independently accepted AgentToolKit laboratory foundation (EXP-007 commit `155023b4`, preparation commit `eb859fc`) has been integrated into `AgentToolKit/` as a native foundation component independent of AgentZero, preserving its documented limitations (including deferred native Linux AMD64 execution and non-distributable laboratory binaries). This integration does not alter M05–M08 milestone status or public publication holds.

## M01 — AgentFoundry foundation

M01 was accepted under its original criteria. The reference check below applies to subsequent corrections under D22, not retroactively to the accepted candidate.

- **Objective:** Explain the framework and establish a common vocabulary.
- **Scope:** Project identity, authority, component boundaries and milestone planning. No runtime or directory creation.
- **Deliverables:** `README.md`, `ARCHITECTURE.md` and `ROADMAP.md` at the repository root.
- **Dependencies:** Approved project brief, verified baseline and existing mandatory instructions.
- **Acceptance criteria:** All three documents exist; explicit repository-root-relative paths match existing files with exact capitalization and forward slashes, named sections exist and future paths are labeled; both original policy files are unchanged. All four core responsibilities are distinct. The design separates optional profiles from authority, rigor and confidentiality. All eight milestones have explicit checks and decisions. Proposed capabilities are labeled.
- **Completion gate:** Submit the documents, verification evidence, open questions and exact working-tree status.
- **Approval gate:** Owner accepts or returns the foundation and separately decides whether to authorize M02.

## M02 — AgentDoctrine governance and policies

- **Objective:** Make authority and scope decisions consistent across agents.
- **Scope:** Human control, delegation, safety, accountability, exceptions, conflicts and transparent failure reporting.
- **Deliverables:** Owner-approved governance text, customization boundaries, policy index, authority matrix and decision examples.
- **Dependencies:** Accepted M01 boundaries and owner direction on policy precedence.
- **Acceptance criteria:** Identify one authoritative source, scope and decision-maker per rule. Classify a mandatory rule, a customizable default, guidance, a profile preference and an authorized exception. Show that a profile cannot waive a hold. Walkthroughs cover a permitted action, a prohibited action, an ambiguous request and an exception. Each reaches a documented outcome or escalation path without weakening existing policy.
- **Completion gate:** Submit the matrix, walkthrough results and unresolved conflicts for review.
- **Approval gate:** Satisfied. The Project Owner approved the governance scope under AF-M02-002/D31. Verified integration established effectiveness. The owner accepted the evidence under AF-M02-004/D39 and closed M02 under AF-M02-004/D40. See `ARCHITECTURE.md`, section "Owner decisions and authorization", for G01–G05.

## M03 — AgentProtocol operational workflows

- **Status:** Implementation (AF-M03-001), independent review (AF-M03-002), remediation (AF-M03-003) and focused independent verification (AF-M03-004) are complete. R01–R04 are resolved. The owner accepted the documentation and conceptual evidence under AF-M03-005/D61; operational validation remains for later milestones. The owner accepted the final candidate under AF-M03-006/D65, accepted verification under AF-M03-007-E/D70 and closed M03 under AF-M03-007-E/D71.
- **Objective:** Make an assignment repeatable and recoverable.
- **Scope:** Intake, execution, checkpoints, interruption, handoff, verification, review, qualification and release authorization.
- **Deliverables:** Lifecycle description, transition table, evidence fields and recovery procedures.
- **Dependencies:** Adopted M02 authority and exception rules.
- **Acceptance criteria:** Every transition identifies an actor, inputs, result and stop condition. Walk through successful work, a failed check, an interrupted operation with unknown outcome and a publication hold. Transfer the profile selection and candidate-specific evidence between agents. Show how a missing profile or changed candidate affects continuation. A replacement agent can identify the next safe step in each case.
- **Completion gate:** Submit transition coverage and walkthrough records, including any ambiguous outcomes.
- **Approval gate:** Satisfied. The owner approved the workflow and evidence requirements under AF-M03-005/D59–D61. Verified integration established effectiveness. This approval precedes treating templates as aligned with the workflow.

## M04 — AgentCodex standards and templates

- **Status:** Closed at document level. The owner approved the phases below and closed development and document-level independent review for M04-A (D106), M04-B (D132), M04-C (D173), M04-D (D195) and M04-A2 (D222). All of the acceptance criteria below are satisfied at document level, as independently verified in AF-M04-017. The owner accepted the completion submission, selected the starter materials and adopted AgentCodex and AgentZero. The adoption updates were independently verified and privately integrated, and the integrated baseline was independently verified. Closure at document level is not operational qualification.
- **Objective:** Give beginners and experienced teams practical ways to use the workflow.
- **Scope:** Project initialization, development guidance, reusable Markdown, examples and optional provider notes.
- **Deliverables:** Starter guide, assignment, checkpoint and review templates, completed solo and team examples, and a separately maintained AgentZero draft containing only shareable conventions.
- **Dependencies:** M02 rules and accepted M03 procedures.
- **Acceptance criteria:** Map each required protocol field to a template entry. Complete both examples without provider-specific features or AgentZero files. Repeat one with AgentZero and identify the changed preferences and unchanged approval gates. Inspect the profile for private data. Verify explicit repository-root-relative file references, exact capitalization, forward slashes and named sections. Distinguish future paths from existing files. Identify the source of every binding instruction.
- **Completion gate:** Submit the field mapping, completed examples and usability findings. Submitted, and accepted by the owner at document level.
- **Approval gate:** Owner selects the starter materials and authorizes specific validation projects and data boundaries. The owner’s decisions are recorded below. They make projects eligible for validation but do not authorize any validation work.

| Phase | Purpose | Status |
| --- | --- | --- |
| M04-A | AgentCodex foundation | Development and document-level independent review complete |
| M04-B | Intelligence and resource management | Development and document-level independent review complete |
| M04-C | AgentZero foundation | Development and document-level independent review complete |
| M04-D | Continuous improvement | Development and document-level independent review complete |
| M04-A2 | Practical guides and templates | Development and document-level independent review complete |
| M04-E | Final reconciliation, review, adoption and integration | Complete at document level |

The phases are listed in the order they were carried out. Administrative reconciliation (AF-M04-005) took place between M04-B and M04-C and was not a separate phase.

M04-E has four approved steps (D228):

| Step | Purpose | Status |
| --- | --- | --- |
| M04-E1 | Final reconciliation | Complete |
| M04-E2 | Integrated independent review | Complete at document level |
| M04-E3 | Adoption decision | Complete; the owner adopted the foundation |
| M04-E4 | Repository integration | Complete; privately integrated and independently verified |

Each step required its own authorization. A favorable review did not adopt the candidate, and adoption did not authorize integration or publication.

### Selected starter materials

The owner selected this collection:

- `AgentCodex/GETTING-STARTED.md`
- `AgentCodex/Templates/ASSIGNMENT.md`
- `AgentCodex/Templates/CHECKPOINT.md`
- `AgentCodex/Templates/REVIEW.md`
- `AgentCodex/Templates/EXECUTION-OBSERVATION.md`
- `AgentCodex/Examples/SOLO-WORKFLOW.md`
- `AgentCodex/Examples/TEAM-WORKFLOW.md`
- `AgentZero/Examples/SOLO-WORKFLOW-COMPARISON.md`

The templates are optional, but obligations from other sources still apply. The examples are illustrative and have not been operationally qualified. The guide, templates and shared examples work without AgentZero or a particular provider.

### Eligible validation projects

These projects may be considered for M05. Eligibility does not by itself authorize a validation assignment, project access or repository changes. M05 practical validation began under separately authorized assignments and is currently suspended.

| Project | Areas to validate |
| --- | --- |
| AgentFoundry | Documentation, governance, assignment continuity, evidence management and cross-provider collaboration |
| Cadence Studio | Application engineering, feature development, regression verification, independent review, UI acceptance and release discipline |
| MediaForge Studio | Diagnostic engineering, failure investigation, bounded corrective implementation, media-processing verification and application workflows |
| Parallax Disc Engine | Systems engineering, architecture, provider boundaries, policy enforcement, hardware-dependent investigation and verification matrices |

### Validation data boundaries

These limits apply to any validation assignment that is later authorized. They give no standing permission to access a project or its data.

| Treatment | Material or action |
| --- | --- |
| Permitted within an individually authorized assignment | Relevant project source and documentation; synthetic fixtures and test data; relevant sanitized diagnostic logs; execution and resource observations with their provenance |
| Excluded | Credentials, authentication tokens, session cookies, personal communications and unrelated files |
| Excluded by default | Private media and personal data |
| Needs separate authorization | Transfer of private material between providers |
| Needs assignment-specific authorization | Repository changes |
| Needs separate owner authorization | Public disclosure and publication |

## M05 — Validation on real projects

- **Status:** Practical validation began and is suspended. Completion of M05 is not required for the initial documentation release. The framework has not completed operational qualification. Eligible projects and data boundaries are recorded under M04.
- **Objective:** Discover where the method fails or adds unnecessary work in practice.
- **Scope:** Authorized real development tasks covering single-agent work and a multi-agent handoff, including recovery from interruption.
- **Deliverables:** Project-specific criteria, sanitized evidence records, friction log and proposed revisions. Include context use, tokens where measurable, repeated investigation, duplicate work, handoff and recovery effort, verification gaps and human interventions. Mark unavailable measurements explicitly.
- **Dependencies:** Accepted M04 materials, project permissions and agreed evidence handling.
- **Acceptance criteria:** Document at least one real task per execution model. Trace every task criterion to a result or explicit gap. Have a successor resume from a checkpoint and compare the resumed work with the recorded state. Repeat a common task under all four conditions below. Record the effective selection and verify that mandatory governance constraints remain identical across all four. Compare results and effort with the project’s usual process.
  - **AgentZero enabled:** Authorized personalized preferences apply.
  - **AgentZero disabled but present:** The universal framework operates without AgentZero preferences.
  - **AgentZero entirely absent:** The universal framework remains usable without missing dependencies.
  - **Alternative profile selected:** Alternative preferences apply without AgentZero carryover.
- **Completion gate:** Submit results, failed cases and revision proposals without treating a project's success as proof of general suitability.
- **Approval gate:** Owner reviews residual risks, selects revisions and decides which coordination problems warrant design work.

## M06 — AgentOrchestrator design and optional implementation

- **Status:** Architectural foundation adopted; the rest of the milestone is pending. The owner authorized the document-level foundation in `AgentOrchestrator/README.md` and `AgentOrchestrator/ORCHESTRATOR.md` before M05. It was independently reviewed and adopted, and is privately integrated. This does not complete M06. The dependencies, acceptance criteria and gates below still apply, including M05 evidence (where practical validation began and is suspended), the failure scenarios, the comparison across the four M05 conditions and the recommendation for or against implementation. No implementation is authorized.
- **Objective:** Define how agents coordinate without moving authority into automation.
- **Scope:** Work ownership, context transfer, review routing, resource use and approval tracking. Software implementation is optional and requires a separate grant.
- **Deliverables:** Coordination design, manual fallback, failure scenarios and a recommendation for or against implementation.
- **Dependencies:** M03 lifecycle and M05 evidence of coordination needs.
- **Acceptance criteria:** Trace simultaneous edits, a stale checkpoint, an unavailable reviewer and a withheld approval through the design. Identify the responsible actor and safe stopping point in each. Demonstrate a manual path without provider integration. Compare manual and proposed coordinated handoffs for all four M05 validation conditions; flag a mismatch without granting new authority.
- **Completion gate:** Submit the design review and scenario results. A design-only outcome is valid; any authorized implementation has its own checks.
- **Approval gate:** Owner decides whether to accept the design, defer automation or commission separately scoped implementation, and identifies the candidate for qualification.

## M07 — Independent cross-provider qualification

- **Status:** Pending.
- **Objective:** Assess whether the same framework works across providers without relying on its authors' judgment alone.
- **Scope:** Independent review of a fixed candidate against common tasks, including a cross-provider handoff.
- **Deliverables:** Candidate identifier, agreed test matrix, independent reports, discrepancy log and qualification recommendation.
- **Dependencies:** Reviewed M05 findings, M06 disposition, authorized provider access and predefined qualification criteria.
- **Acceptance criteria:** Independent reviewers exercise the same core cases across at least two providers. Include a profile-free run with AgentZero absent and a cross-provider transfer of an explicit selection. Record the environment, selection and evidence for each result. Reconcile differences or mark them unresolved. Missing coverage and open blocking findings preclude a positive recommendation.
- **Completion gate:** Submit a candidate-specific verdict, limitations and retest scope for any revisions.
- **Approval gate:** Owner accepts, rejects or defers qualification. Acceptance permits consideration of release, not publication.

## M08 — Public release consideration

- **Status:** Pending. This milestone concerns release of an operationally qualified candidate. An initial public distribution of the foundation documents is a separate, earlier decision and does not require completion of M05; it still requires explicit owner publication authorization and cannot be described as operationally qualified. Public publication remains separately authorized.
- **Objective:** Decide whether a specific candidate is suitable for public distribution.
- **Scope:** Readiness review, rights, attribution, privacy, support expectations and possible distribution channels. No publication is assumed.
- **Deliverables:** Release inventory, readiness checklist, outstanding decisions and a release-or-hold recommendation.
- **Dependencies:** M07 qualification decision for the candidate and owner direction on distribution and licensing.
- **Acceptance criteria:** Match the inventory to the reviewed candidate. Inspect the actual proposed export and any history to be shared for private data. Verify the universal workflow starts without an active profile, even if AgentZero is bundled. Record the disposition of every privacy, rights, attribution and documentation check. Identify any change requiring requalification. Unresolved release blockers result in a hold recommendation.
- **Completion gate:** Submit a decision record identifying the exact candidate, proposed destination, evidence and remaining risks.
- **Approval gate:** Owner may decline, defer or explicitly authorize a separate publication action for a named candidate and destination. No public repository or release is authorized by this roadmap.
