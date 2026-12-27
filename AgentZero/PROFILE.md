# AgentZero profile

**ADOPTED — OPTIONAL PROFILE, INACTIVE UNLESS SELECTED**

This document describes what the AgentZero profile is, when it applies and where it stops. It is written for people and agents to read. It is not a configuration file, and no software loads it.

## Identity and purpose

| Property | Value |
| --- | --- |
| Name | AgentZero |
| Directory | `AgentZero/` |
| Owner | Project Owner |
| Purpose | Personal workflow preferences, experiments and execution observations |
| Default state | Inactive |

The profile adapts choices that AgentFoundry leaves open. `ARCHITECTURE.md`, section “Optional customization profiles”, defines the shared design for all profiles.

## Selecting the profile

AgentZero applies only when someone with authority over the assignment selects it explicitly, where participants can see it. One line is enough:

> Active profile: AgentZero.

None of these selects it: the presence of its files, reading them, use in an earlier session, or a particular model, provider or host.

One profile may be active, or none. Profiles are not combined. Selection covers the assignment or context it names and does not carry over to later work by itself. Confirm it again at a handoff, as described in `AgentProtocol/PROTOCOL.md`, section “Confirm the working context”.

If the profile is requested but unavailable, report that and pause only the choices that depend on it.

## What selection changes

| Material | Effect when selected |
| --- | --- |
| `AgentZero/Preferences/` | Guides choices left open by the shared framework and the assignment |
| `AgentZero/Experiments/` | None by itself. Trying an experiment needs an authorized assignment. |
| `AgentZero/Observations/` | None by itself. It is background, not instruction. |

Selection does not grant permission to act, widen an assignment, lift a hold or change a required model, provider or reasoning level. It does not reduce required verification.

## When something conflicts

| Conflict | What to do |
| --- | --- |
| A preference and an adopted requirement | Follow the adopted requirement. |
| A preference and an explicit, authorized assignment decision | Follow the assignment. Report the conflict if it matters to the result. |
| A preference and a hypothesis or observation | Keep the preference until the owner changes it. |
| Two adopted requirements | This profile cannot settle it. Use `AgentDoctrine/DOCTRINE.md`, section “Which instruction governs?”. |

## Turning it off or removing it

State “Active profile: none” or select a different profile. From then on, stop applying preferences that came only from AgentZero, and recheck unfinished decisions that relied on them. Completed work and its evidence remain valid on their own terms.

Restrictions with their own authority, such as a publication hold, continue whether or not the profile is active.

Removing `AgentZero/` removes the preferences, experiments and observations stored there. The shared framework does not depend on them.

## Privacy and distribution

An inactive file can still be read by anyone who receives it. Keep the following out of this directory:

- credentials, account identifiers and authentication details;
- private machine paths, host settings and network details;
- private conversations and unrelated personal information.

Refer to evidence by assignment identifier, not by local path. Removing something later does not remove it from shared history, so check before it is recorded. Review the directory before any distribution, which needs its own authorization.

## Current status

The preferences record starter workflow choices, and the experiments are open questions with no recorded results. Private execution observations are excluded from the public foundation candidate. The owner has adopted the profile as an optional foundation. Adoption did not select or activate it, M05 practical validation is suspended, and the profile has not completed operational qualification.
