# AgentCodex — Foundation

**ADOPTED GUIDANCE**

This document describes how AgentFoundry collects and improves practical development methods. It covers what belongs in AgentCodex, how much weight each kind of material carries and how new practices earn a place. It creates no obligations and gives no permission to act.

## Purpose and boundaries

AgentCodex helps people and agents direct, carry out and check development work. It is for anyone using the framework, from one person working with a single model to a team with separate implementers and reviewers.

| Question | Where to look |
| --- | --- |
| Who may decide, and what limits apply? | `AgentDoctrine/DOCTRINE.md` |
| Is the effort proportionate? | `AgentDoctrine/AGENT-SCOPE-001.md` |
| How does work proceed, stop, recover and change hands? | `AgentProtocol/PROTOCOL.md` |
| What is a good way to do this kind of task? | AgentCodex |
| Who is doing what, and what happens next? | `AgentOrchestrator/ORCHESTRATOR.md`, an adopted architecture used by hand |

If AgentCodex disagrees with adopted governance or procedure, the adopted source controls and AgentCodex needs correcting. Refer to a rule at its source instead of restating it here, so that there is only one version to maintain.

## What carries weight

Every practice in AgentCodex belongs to one of four kinds:

| Kind | Effect | Example |
| --- | --- | --- |
| Inherited obligation | Binding because of its source, not because AgentCodex mentions it. Name the source. | `GIT-ATTRIBUTION-POLICY.md` requires its complete addendum in handoffs. |
| Recommended practice | A sensible default. Depart from it when the work calls for something else. | Reproduce a defect before fixing it. |
| Optional method or template | One way to do something. Ignoring it needs no explanation. | A checklist for reviewing a parser change. |
| Experimental practice | Not yet validated. Label it, and do not rely on it as established. | The reasoning-level hypotheses below. |

Calling something a “standard” does not make it binding. An authorized assignment can require an identified AgentCodex practice for a defined scope. The requirement then comes from that decision, as described in `AgentDoctrine/DOCTRINE.md`, section “Which instruction governs?”.

## Organizing the material

| Path | Contents | Status |
| --- | --- | --- |
| `AgentCodex/README.md` | Entry point and current status | Adopted |
| `AgentCodex/CODEX.md` | This foundation | Adopted |
| `AgentCodex/CaseStudies/` | Lessons from real work, with their evidence limits | One case study present |
| `AgentCodex/Standards/` | Recommended practices for a recurring kind of work | Four present, adopted as recommendations |
| `AgentCodex/Templates/` | Optional starting points for records | Four present, adopted and optional |
| `AgentCodex/GETTING-STARTED.md` | Starter guide | Adopted |
| `AgentCodex/Examples/` | Completed hypothetical examples | Two present, adopted as illustrations |

Create a directory when its first authorized document is ready, not before.

Add a document only when it answers a recurring question that existing material does not. A useful standard says when it applies, what it recommends and why, what evidence supports it and when to do something else. A case study keeps reported events separate from the lesson drawn from them. It does not become policy.

Give paths from the repository root with exact capitalization and forward slashes, and name sections by their headings. Do not use internal Markdown hyperlinks.

## Using templates

A template saves someone from working out which information matters. It is not a form to complete for its own sake. `AgentProtocol/PROTOCOL.md` determines what a record needs to establish, and a template offers one way to write it down.

Start with the smallest record that lets the work proceed safely and lets someone check the result. For a small correction, this can be enough:

> Fix the date format in the export header only. Show the header before and after. Return the change for review; do not commit.

Add detail when there is a reason for it:

| Reason | Detail that may help |
| --- | --- |
| Complexity | Baseline, dependencies and the order of work |
| Risk | Recovery steps, required environments and limits on effects |
| Coordination | Ownership, handoff state and who checks the combined result |
| Evidence needs | Exact candidate, method, conditions and evidence location |

Templates should separate the few fields most assignments need from those that apply only sometimes. They should name the protocol section they support, and allow unused fields to be deleted instead of filled with “not applicable”. Omitting a template field never removes an obligation that applies from another source.

## Keeping engineering proportionate

> The objective determines the engineering. The engineering does not determine the objective.

`AgentDoctrine/AGENT-SCOPE-001.md` sets the obligations. AgentCodex offers practical ways to meet them:

1. **Start from the result.** State what will be delivered and what would show that it works.
2. **Choose the simplest adequate method.** Adequate means it supports the claims that need to be made, not merely that it is quick.
3. **Ask what the next check could change.** If no likely result would alter a decision, a further optional check probably adds cost without adding confidence.
4. **Keep support work in its place.** A test harness, script or environment exists to serve the deliverable. If it is becoming a project, stop and reassess.
5. **Change the method before the objective.** When a method becomes too expensive, look for a simpler authorized one. Changing the deliverable needs a decision from whoever has authority over it.

Rigor is effort that improves a decision: testing the case most likely to fail, or seeking independent challenge before an irreversible step. Overhead is effort that leaves the decision unchanged: repeating a check on unchanged inputs, or recording the same result in several places. High-risk work can justify extensive verification, and calling something overhead does not remove a required check.

`AgentCodex/CaseStudies/AGENT-SCOPE-001-CADENCE-V1.9.0.md` describes a reported case in which supporting work displaced the release it was meant to serve.

## Choosing models and managing resources

Guidance is available for each part:

- `AgentCodex/Standards/MODEL-SELECTION.md` covers choosing a model, provider, host and environment for a task.
- `AgentCodex/Standards/REASONING-SELECTION.md` covers starting levels and when to change them.
- `AgentCodex/Standards/RESOURCE-MANAGEMENT.md` covers budgets, allowances and stopping points.
- `AgentCodex/Templates/EXECUTION-OBSERVATION.md` offers an optional record of what happened.

When several assignments or participants are involved, `AgentOrchestrator/ORCHESTRATOR.md`, section “Coordination responsibilities”, describes how to coordinate these choices by hand. Software for monitoring or routing does not exist.

The guidance is intended to work with any provider. Describe a task by what it needs, such as analytical depth, tools, context or independence, before naming a product. Keep observations about a particular model or provider separate and dated, because they can go out of date.

These approved starting hypotheses are **experimental**. They are not requirements or comparative findings:

| Reasoning level | Hypothesized use |
| --- | --- |
| Low | Routine administration and established procedures |
| Medium | Ordinary implementation and focused debugging |
| High | Complex architecture and difficult root-cause investigation |
| Extra High | Exceptional unresolved problems, where supported and justified |

Level names may not mean the same thing across providers. Any later evaluation needs to distinguish the model, provider, agent host, requested reasoning, available tools and resource constraints. Without those distinctions, a difference in results cannot be credited to the reasoning level.

A hypothesis does not authorize a switch. Model, provider and reasoning choices stay within the assignment, as `AgentDoctrine/AGENT-SCOPE-001.md`, section “7. Model and Reasoning Selection”, requires.

## AgentZero and personal preferences

AgentZero is the Project Owner’s optional profile for customization and experimentation. Its identifier is `AgentZero`, its directory is `AgentZero/` and its personal display name is AgentZer∅. Its documents are adopted, but the profile is inactive unless explicitly selected. `AgentZero/README.md` is the entry point.

AgentCodex does not depend on it. Every shared practice should make sense with AgentZero absent, disabled or replaced by another profile. A practice that works only with one person’s preferences belongs in that person’s profile.

A profile can choose among permitted options. It cannot override mandatory governance, lift a hold, reduce required evidence or grant authority. See `ARCHITECTURE.md`, section “Optional customization profiles”.

## Improving through experience

AgentZero gives the Project Owner a place to try development practices on real, authorized projects before proposing them to everyone. Experiments follow the same governance as other work.

| Outcome | When it fits | Result |
| --- | --- | --- |
| Reject | The practice is ineffective | Do not adopt it. Keep the lesson if it is useful. |
| Retain personally (for example, in AgentZero) | It helps personally, but general value is not shown | It remains a preference. |
| Propose for promotion | Evidence supports wider use | Submit it for an owner decision. |

If the evidence settles nothing, the practice remains experimental.

Promotion into the shared framework needs all three of these:

- **Evidence** that the practice helps beyond one person’s preferences, including its costs, failures and the conditions tested.
- **Compatibility** with adopted governance and procedure, without relying on AgentZero.
- **Explicit Project Owner authorization** for the specific change.

Nothing is promoted automatically. Repeated use, one successful project or agreement among agents is not enough. A promoted practice normally becomes a recommendation. Making it mandatory is a separate governance decision.

Shared practices can also be revised or withdrawn when experience shows that they do not help. `AgentCodex/Standards/CONTINUOUS-IMPROVEMENT.md` describes the full cycle, including inconclusive and harmful outcomes, and works without a profile.
