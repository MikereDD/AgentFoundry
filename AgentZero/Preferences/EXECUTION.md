# Execution preferences

**ADOPTED — OPTIONAL PROFILE, INACTIVE UNLESS SELECTED**

This document covers how we prefer to choose models, hosts and reasoning levels, and how we use limited resources. It applies only when AgentZero is selected.

It contains two kinds of statement:

- **Established preference:** a way of working the owner has chosen.
- **Hypothesis:** an idea about performance that has not been shown to be true.

An assignment that names a model, provider, host or reasoning level takes priority over everything here.

## Choosing a setup

**Established preference.** Choose for the assignment, not by habit. Consider its objective, required capabilities, context, tools, environment, access, available resources and any need for reviewer independence. `AgentCodex/Standards/MODEL-SELECTION.md` explains how.

We do not assign a model permanently to a role. Having done a job before is a reason to consider a setup, not to reserve the job for it.

## Choosing a reasoning level

**Established preference.** Use the lowest level adequate for the objective. Find out what is actually wrong before raising it.

**Hypothesis.** These starting points come from `AgentCodex/Standards/REASONING-SELECTION.md` and are unproven:

| Reasoning | Starting hypothesis |
| --- | --- |
| Low | Routine administration and established procedures |
| Medium | Ordinary implementation and focused debugging |
| High | Complex architecture and difficult root-cause investigation |
| Extra High | Exceptional unresolved problems where supported |

Medium is an experimental first choice for ordinary development, not a mandatory default.

## Confirming what was used

**Established preference.** Keep three facts separate:

| Term | Meaning | Typical source |
| --- | --- | --- |
| Authorized | The level the assignment permits | Assignment |
| Configured | The level set for the session that did the work | Session settings |
| Effective | The level the provider actually applied | Provider or host report, if one exists |

A general default does not show what a session used if the session can override it. Confirm the session’s own setting where practical. If the effective level is not reported, record it as unknown. Do not estimate it from speed, cost or quality.

If a session’s configured setting is not confirmed while work is under way, the deliverable may still be evaluated on its merits, but the run cannot count as a verified observation of the requested reasoning level.

## Using limited resources

**Established preference.** Save allowance for valuable development, architectural decisions, review and worthwhile conversation with people. Spend less on repeated reports, unnecessary tooling and investigation that will not change a decision.

Required verification and evidence are part of the work, not a place to save. `AgentCodex/Standards/RESOURCE-MANAGEMENT.md` covers planning and stopping.

## Models and hosts to evaluate

A profile owner can use this section to record the model families and agent hosts they want to evaluate for different kinds of work. Listing a model family or host here does not mean it is available, recommended, ranked or authorized for an assignment.

An agent host is a separate choice from the model and provider. A host affects tools, permissions, workspace access and what can be measured, so record it separately from the model. An allowance with a provider does not show that every host can use it.

`AgentZero/Experiments/README.md` lists the open questions that future evaluations are intended to answer.
