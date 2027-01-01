# AgentFoundry architecture

**M01, M02 (AF-M02-004/D40), M03 (AF-M03-007-E/D71) and M04 are closed at document level. AgentProtocol is effective under AF-M03-005/D59. The Project Owner has adopted AgentCodex as practical guidance, AgentOrchestrator as a document-level coordination architecture and AgentZero as an optional customization foundation. AgentZero remains inactive. M05 practical validation began and is suspended; completion of M05 is not required for the initial documentation release, while the rest of M06 still depends on M05 evidence. The framework has not completed operational qualification. Initial documentation release candidate prepared; public publication requires explicit owner authorization.** The consolidated doctrine is effective. The four core components, optional AgentZero profile and human authority model are approved foundations. The procedures and record formats proposed below are not new policies. Existing mandatory instructions remain in force.

## System boundary

AgentFoundry connects a human decision to an assignment, a work product, evidence and a review decision. Its subject is how people direct development, not how a model generates an answer. Written instructions describe expected behavior; only separately implemented and tested controls can demonstrate technical enforcement. A project supplies its own tools, permissions, source of record and acceptance criteria. The framework does not grant access, execute tests or enforce permissions by itself.

The core design uses readable project records without requiring a particular operating system, editor, hosting platform, model provider or runtime. A provider session may help produce them, but access to that session is not a prerequisite for understanding a decision.

## Authority and discovery

For AgentFoundry, the **Project Owner (Typezer∅)** retains final authority over direction, scope and publication. The **Chief Director** works with the owner on technical direction, prepares assignments and reviews results within delegated authority. **Development agents** execute authorized work and disclose findings and limitations. **Independent reviewers** challenge claims against the work product and criteria; their findings do not confer permission to publish.

The repository entry point is `AGENTS.md`. Read it and `GIT-ATTRIBUTION-POLICY.md` in full before Git operations. GIT-ATTRIBUTION-001 v1.0 is mandatory across providers and delegations. Include the complete policy addendum in subsequent handoffs. A summary is not a substitute.

For orientation, use `README.md` and `ROADMAP.md`. For execution, locate the current authorization, applicable policies and last verified checkpoint. Then consult only the relevant procedure and guidance. A roadmap entry is not an assignment.

### Proposed conflict handling

1. Identify binding external constraints and applicable mandatory policies, including their scope and authorized exception mechanisms. A task request cannot silently waive them.
2. Within those limits, use the owner's decisions and explicit delegation to determine authorized scope. A narrower assignment limits what can be done, even if a general procedure describes more steps.
3. Follow adopted procedures for that scope. Use examples, templates and provider notes as guidance unless an approved rule explicitly incorporates them.
4. If obligations cannot be reconciled, pause the affected action. Quote the conflicting sources, identify the decision needed and refer it to the authorized decision-maker. Record the resolution before resuming. Neither recency nor a majority of agents settles a conflict.

For example, a release checklist may include a publish step. If the assignment ends at verification, the agent reports the verification result and stops there.

## Component contracts

| Component | Owns | Consumes and produces | Boundary |
| --- | --- | --- | --- |
| AgentDoctrine | Authority, scope, accountability, security, disclosure and exception rules | Turns approved governance decisions into policy constraints | Does not prescribe task sequences or tool commands. |
| AgentProtocol | Assignment lifecycle, checkpoints, recovery, review, qualification and release procedures | Uses policy constraints to define steps, required evidence and decision points | Does not decide who holds authority or grant an approval. |
| AgentCodex | Development standards, initialization guidance, examples, templates, provider notes and lessons | Maps policy and procedure references to practical resources | A template cannot add a gate or make a tool mandatory. |
| AgentOrchestrator | Coordination design: assignment routing, ownership, context transfer, shared status and review scheduling | Uses protocol states and recorded decisions to coordinate participants | Cannot redefine a state, approve its own work or override a hold. |
| AgentToolKit | Native deterministic operational tooling: read-only system/process/session/historical-telemetry observation and versioned reporting | Produces structured observations and explicit failures without fabricating unavailable values | Holds no governance, approval or autonomous orchestration authority; strictly independent of AgentZero and optional profiles. |

AgentFoundry owns the integration vocabulary and lifecycle across these components. The dependency runs from governance to procedure. Guidance and coordination both depend on that contract; neither is required to interpret governance. A manual, single-agent workflow needs no coordinator software.

**Operating modes:** Single-agent and multi-agent operation are both first-class. Neither requires a particular provider, additional subscriptions, automated orchestration or an active customization profile. Moving between them preserves authorization, responsibility, evidence and applicable verification requirements. See `AgentOrchestrator/ORCHESTRATOR.md`, section "Ways of working".

**Boundary test:** For independent review, AgentDoctrine defines what independence means, AgentProtocol describes when to request review and how to record findings, AgentCodex offers a checklist, and AgentOrchestrator tracks who is available and assigned. If the checklist disagrees with the procedure, correct the checklist rather than maintaining two versions of the rule.

## Optional customization profiles

**Approved design.** Human authority sets the assignment. The AgentFoundry core supplies rules and procedures. An optional profile adapts permitted choices for authorized execution. Agents then provide evidence for verification and human review. Approval comes from the authorized human, never from the profile.

**Approved initial constraint:** AgentFoundry supports one active customization profile or no active profile. Simultaneous profiles, recursive inheritance and profile stacking are outside the initial design. The three operating modes are:

| Selection | Effect on the same assignment |
| --- | --- |
| No profile | Use the universal workflow and core defaults. This is the public default, including when AgentZero files are present. |
| AgentZero | Apply its preferences only when it is explicitly selected for a specific authorized context. It is the Project Owner’s intended customization foundation, but adopting it did not select or activate it. Its repository content captures shareable conventions for the owner and Chief Director across projects, sessions and providers. |
| User-defined alternative | Apply that user's chosen conventions without inheriting AgentZero preferences. |

AgentZero is a reference profile, not a fifth core component or a prerequisite. Users may disable, exclude, remove, replace or customize it. Neither removing the directory nor changing provider should break the core workflow. M01 defines the relationship; it supplies no profile loader or configuration.

AgentZero also has an approved experimentation role. Alongside personal workflow preferences, it is the intended place for provider-specific observations, experimental reasoning and resource configurations, and evaluation of proposed methodology improvements. Results can support a recommendation to promote a practice into the shared framework, but they do not become shared standards automatically. Promotion requires evidence, compatibility with adopted governance and explicit Project Owner authorization. Experiments follow the same limits as preferences: they cannot override mandatory requirements, and sensitive configuration stays outside distributable history. The method and observation records are in `AgentZero/`. No experiments have been run.

### What a profile can change

| Kind of instruction | Boundary | Example |
| --- | --- | --- |
| Mandatory core requirement | Remains binding with any profile or none. | A shorter handoff cannot omit a required policy addendum. |
| Customizable core default | Applies unless an allowed choice replaces it. | A project might allow a different report order. |
| Optional guidance | Helps with a task without creating an obligation. | An example checklist can be adapted. |
| Profile preference | Applies only within the selected context and authorized scope. | Prefer a particular reviewer role or concise status updates. |
| Explicitly authorized exception | Derives from a separate decision under the applicable rule, not profile selection. | Reference the approving authority, scope and limits rather than assuming a standing waiver. |

A profile can suggest an agent for a role, a preferred provider, a project layout, checkpoint timing, communication style, test order or release checklist. It cannot grant that agent access, make the core depend on a provider or remove a release hold. A project can impose tighter restrictions, such as local-only review. An authorized project restriction remains in force even if a profile that repeats it is disabled.

**Rigor is a separate choice.** Essential, Standard, Coordinated and Qualified are tentative names for degrees of scrutiny based on risk and consequences. Any could apply with any profile or none. Choosing a label does not qualify a candidate.

### Proposed selection and isolation procedures

Agents need to know which profile is active. A simple manual option is for the human to identify one profile or explicitly state “none” in the assignment. The agent would confirm the effective selection and its source at intake and handoff. File presence, a previous session and provider identity are not evidence of selection.

Distinguish an ordinary public start with no selection from an explicit request for a missing profile. For a missing, ambiguous or conflicting selection, disclose the uncertainty and pause affected work rather than silently dropping a possible restriction. On a switch, recheck the current authorization and discard preferences inherited only from the prior profile. Load only relevant material, preserving full mandatory instructions. Configuration format, profile declaration format, discovery mechanism, activation implementation and technical conflict resolution remain undecided.

### Privacy and distribution

**Inactive does not mean confidential.** Anyone receiving files can read them. Removing a file from the current tree does not remove it from shared Git history. Sensitive configuration stays outside distributable history.

| Information | Proposed handling |
| --- | --- |
| Shareable workflow conventions | Review before tracking; use neutral examples for roles and handoffs. |
| Machine-specific settings | Prefer external local settings. An ignored local file could reduce accidental additions but does not protect tracked files or control access. |
| Credentials and secrets | Keep in a protected secret store, outside profile content, examples and evidence. |
| Sensitive infrastructure details | Resolve privately at the point of use; omit from distributable material. |
| Private development records | Retain in an access-controlled project location; share only reviewed extracts. |

For a future public distribution, consider an allowlisted export of reviewed files, with AgentZero omitted or included as an inactive, shareable example. If distributing repository history, review the history being shared as well as the current files. Review the actual distribution separately from testing its default selection. No export or ignore mechanism is established here.

## Proposed execution model

This model and the checkpoint and recovery record below describe architectural intent and component boundaries. `AgentProtocol/PROTOCOL.md` controls execution and recovery procedures within the authority established by `AgentDoctrine/DOCTRINE.md`.

| Checkpoint | Work and evidence | Human decision boundary |
| --- | --- | --- |
| Assignment | Identify the baseline, permitted changes, exclusions, checks and stop point. | Confirm authority before starting. Refer scope changes back for authorization. |
| Development | Produce the scoped change and identify deviations or blockers. | A proposed expansion stays outside the assignment until approved. |
| Verification | Link each claim to the exact candidate, method, expected result, observed result and evidence location. Mark failed, blocked and unrun checks separately. | Return the evidence for review; do not infer acceptance. |
| Review and qualification | A reviewer inspects the candidate, challenges assumptions and repeats relevant checks. Assess suitability against agreed criteria and list residual risks. | The designated human authority decides whether to accept, request rework or hold. |
| Publication | Identify the exact qualified candidate, destination and applicable release decision. | Publication requires separate explicit authorization. Qualification alone changes nothing externally. |

**Evidence quality:** Disclose limits on execution, observation, testing and verification. Distinguish an assertion, source inspection, command output, a reproducible test, independent reproduction and human observation. Tie each to the candidate and the claim it supports. A successful build alone does not establish correct behavior.

**One agent:** The owner can give one bounded assignment and review the result directly. The agent can check its own work, but that is not independent review. If independence is required and no reviewer is available, report the gap.

**Several agents:** A proposed division is one accountable writer per overlapping change area, with parallel work on disjoint areas. A coordinator records ownership and dependencies. A separate reviewer receives the criteria, candidate and evidence, not just the author's conclusion. After integration, compare the combined candidate with the reviewed inputs and repeat affected checks. Disputed findings go to the human decision-maker with both sets of evidence.

## Proposed checkpoint and recovery record

At a planned handoff, before a costly step or when a limit approaches, preserve a short record in an authorized project location:

- **Authority:** assignment, applicable instructions, approvals, holds and stop point.
- **State:** active profile or none, selection source, baseline, candidate identifier, pending edits, current owner and last completed action.
- **Evidence:** criteria, results, reproducible steps, artifact references and checks not run.
- **Continuation:** unresolved risks, next safe action and any decision required first.

Use references for large logs and omit secrets. Preserve mandatory handoff material in full where required. If no durable write is authorized, return the checkpoint to the owner and disclose that persistence is unconfirmed.

After context exhaustion, a provider outage, interrupted execution or rate limiting, compare the record with actual files and completed operations. An interrupted operation has an unknown outcome until checked. If the candidate changed, identify stale evidence before reusing results. Resolve conflicting ownership or uncertain external effects before retrying. This avoids both duplicate work and reliance on a stale chat summary.

## Future integration and approved repository layout

AgentOrchestrator is an adopted coordination architecture, not a running service. `AgentOrchestrator/ORCHESTRATOR.md` treats coordination as a function that the owner, a directing agent or another participant can carry out by hand. Coordinating work does not include authority to approve, widen or accept it. A future optional adapter could read the same assignment and checkpoint records, route a review and display an outstanding decision. A human could perform each step manually. A coordinator could pass the confirmed profile selection to each participant and flag a mismatch on resumption. It would neither activate a profile by inference nor treat a role preference as delegation. An adapter's status display would reference the original decision, not replace it.

The approved layout separates four core responsibilities and an optional profile. The working candidate contains the following documents, not four implemented components:

| Area | Present in the candidate | Standing |
| --- | --- | --- |
| Repository governance | `AGENTS.md`, `GIT-ATTRIBUTION-POLICY.md` | Existing mandatory sources, retained in place. |
| Foundation | `README.md`, `ARCHITECTURE.md`, `ROADMAP.md` | M01 accepted; subsequent foundation corrections integrated. |
| AgentDoctrine | `AgentDoctrine/README.md`, `AgentDoctrine/DOCTRINE.md` | Adopted and effective under AF-M02-002/D31 following verified integration. |
| AgentProtocol | `AgentProtocol/README.md`, `AgentProtocol/PROTOCOL.md` | Adopted and effective following verified integration (AF-M03-005/D59–D60). |
| Resource policy | `AgentDoctrine/AGENT-SCOPE-001.md` | AGENT-SCOPE-001 v1.0 is adopted and mandatory under D21. Verified integration satisfied the adoption condition on December 25, 2026. |
| AgentCodex | `AgentCodex/README.md`, `AgentCodex/CODEX.md`, `AgentCodex/GETTING-STARTED.md`, `AgentCodex/Standards/`, `AgentCodex/Templates/`, `AgentCodex/Examples/` | Adopted practical guidance, independently verified at document level. Its recommendations are not mandatory requirements. Privately integrated. |
| AgentZero | `AgentZero/README.md`, `AgentZero/PROFILE.md`, `AgentZero/Preferences/`, `AgentZero/Experiments/`, `AgentZero/Observations/`, `AgentZero/Examples/` | Optional customization profile, not a core component. Adopted, inactive and independently verified at document level. Privately integrated. |
| AgentOrchestrator | `AgentOrchestrator/README.md`, `AgentOrchestrator/ORCHESTRATOR.md` | Adopted coordination architecture, independently reviewed at document level. No software exists. Privately integrated. |
| AgentToolKit | `AgentToolKit/README.md`, `AgentToolKit/ARCHITECTURE.md`, `AgentToolKit/INTEGRATION.md`, `AgentToolKit/go.mod`, `AgentToolKit/cmd/atk/`, `AgentToolKit/internal/` | Native deterministic tooling component integrated from the independently accepted EXP-007 laboratory foundation (`155023b4` / `eb859fc`); independent of AgentZero. Native Linux AMD64 execution remains deferred; laboratory binaries are non-distributable. |
| Governance case study | `AgentCodex/CaseStudies/AGENT-SCOPE-001-CADENCE-V1.9.0.md` | A preserved lesson, not policy. |
| Future objectives | `BACKLOG.md` | Ideas preserved for later decisions, not assignments. |

No orchestration software exists. Further component development requires separate authorization.

## Owner decisions and authorization

**Approved architecture (D01–D03):** The repository layout above, AgentZero development during M04 and one active profile or none are approved. Authority (what is permitted), customization (how work is preferred) and rigor (how much verification is required) are independent.

**M02 owner decisions**

| Decision | Disposition |
| --- | --- |
| AF-M02-002/D27 | G01 — Profiles may customize permitted choices, not authority, mandatory requirements or approval gates. |
| AF-M02-002/D28 | G02 — The applicable rule determines whether an exception is possible and who may approve it. |
| AF-M02-002/D29 | G03 — Use ordinary explicit normative language. Formal RFC 2119 and RFC 8174 terminology remains deferred. |
| AF-M02-002/D30 | G04 — Scale discretionary effort to risk without reducing mandatory obligations. Named rigor profiles and their selection mechanics remain deferred. |
| AF-M02-002/D31 | G05 — Verified integration made the approved requirements in `AgentDoctrine/DOCTRINE.md` binding. |
| AF-M02-002/D32 | Administrative finalization is authorized. This decision does not authorize integration or close M02. |

**Design questions originally deferred (D04–D14):** The list below records the original questions. The M02 decisions above settle the governance principles within their stated scope. Detailed choices not covered by those decisions remain open.

- Decide how to declare, discover, confirm and change a profile, which defaults are customizable and how public exports are reviewed.
- Determine discovery order and precedence rules.
- Define delegated approval limits, exception handling and when independent review is compulsory.
- Choose the minimum checkpoint fields, authoritative storage, retention and access rules for evidence.
- Decide whether any guidance becomes binding by explicit reference and whether to adopt formal requirement keywords.
- Define rigor levels, validation projects and measurements, shareable AgentZero content and private configuration boundaries.

**Future implementation decisions:** Profile configuration, discovery and activation mechanisms remain open, as do whether to build coordination software, what it may access and which actions remain human-only.

**Separate authorization:** Design approval does not authorize directory creation, profile development, automation, later milestones, commits, pushes or publication.
