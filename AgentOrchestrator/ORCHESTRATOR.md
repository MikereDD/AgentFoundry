# AgentOrchestrator — Architectural foundation

**ADOPTED ARCHITECTURE — NO SOFTWARE EXISTS**

This document describes how authorized work is coordinated across assignments and participants. It creates no obligations and gives no permission to act. Requirements mentioned here are binding because of the source named, not because this document repeats them.

It describes an architecture, not software. No coordination software exists.

## Purpose

Work can go wrong even when every participant does well. A review starts on the wrong version. Two agents edit the same file. A finished change waits because nobody asked for the decision it needs. Coordination exists to prevent that.

AgentOrchestrator keeps the authorized objective, the participants, the state of the work and the outstanding decisions connected. The objective belongs to the Project Owner, or to someone acting within delegated authority. Coordination serves it and does not redefine it.

## The coordinator’s role

A **coordinator** is whoever carries out this function. It can be the owner, a directing agent, one of the participants or, in the future, software. It is a function, not a required extra person.

| A coordinator can | A coordinator cannot, by virtue of coordinating |
| --- | --- |
| Prepare an assignment for approval | Authorize it, or widen it afterward |
| Suggest a participant, model or reasoning level | Substitute one outside the authorization |
| Track state, dependencies and evidence | Change a result or hide a failure or interruption |
| Arrange an independent review | Waive a required check, or accept a result for the owner |
| Recommend an exception or a change of scope | Grant either one |
| Pass on a confirmed profile selection | Activate a profile |
| Report that work is ready to integrate or publish | Authorize a repository change or public disclosure |

Someone who coordinates may also hold separate authority. An owner who coordinates can still approve work, but as the owner. When a coordinator uses delegated authority, name the delegation. `AgentDoctrine/DOCTRINE.md`, section “Authority and roles”, controls.

## How it fits with the other components

AgentOrchestrator applies the other three core components across participants and assignments:

| Component | What it supplies | What AgentOrchestrator does with it |
| --- | --- | --- |
| AgentDoctrine | Binding governance and limits on authority | Works within them and routes decisions to whoever holds them |
| AgentProtocol | Requirements for execution, verification, interruption and recovery | Tracks where each assignment stands and what it needs next |
| AgentCodex | Practical standards, guidance and templates | Uses them to prepare, match and record work |

Adopted governance and procedure control if this document differs from them. `ARCHITECTURE.md`, section “Component contracts”, defines the boundaries. The other components work without AgentOrchestrator.

**AgentZero is optional.** When a profile is explicitly selected, it can guide coordination choices left open, such as a preferred reviewer or how often to report. It cannot change anything in the right-hand column of the previous section’s table. Everything here works with no profile, with another profile or with AgentZero removed. See `ARCHITECTURE.md`, section “Optional customization profiles”.

## Coordination responsibilities

These are eight concerns, not eight steps, records or meetings. Small work may touch each one for only a moment.

### Assignment coordination

Keep three things distinct:

1. **Preparation:** drafting the objective, constraints, deliverable, acceptance criteria and responsible participant.
2. **Authorization:** a decision by someone entitled to make it.
3. **Execution:** the work itself, within what was authorized.

A complete, well-written assignment is still only prepared. Receiving one does not authorize it either. If preparation reveals a gap that would change the work, settle it before asking for authorization.

`AgentProtocol/PROTOCOL.md`, section “Agree on the assignment”, sets out what needs to be clear. `AgentCodex/Templates/ASSIGNMENT.md` is an optional starting point.

### Capability matching

Match the task to a suitable combination of model, provider, agent host, environment, access route and reasoning level. Start with what the task needs, as described in `AgentCodex/Standards/MODEL-SELECTION.md` and `AgentCodex/Standards/REASONING-SELECTION.md`.

Keep three reasoning values apart:

| Value | Meaning |
| --- | --- |
| Authorized | What the assignment permits |
| Configured | What the participant’s own session is set to request, which may differ from a general default |
| Effective | What was actually applied, often unknown |

- Treat a capability as established only when it has been shown in the relevant setup. Otherwise call it reported or unknown.
- Do not assume that two providers, or two settings with the same name, are equivalent.
- If the configured setup does not match the authorization, pause the affected work and report it. Correct the setup where that is permitted. Any other setup needs an authorized decision.

### Dependency management

For each piece of work, ask what must be true before it starts:

| Dependency | Satisfied when |
| --- | --- |
| Input | The exact version needed is identified and available |
| Decision | Someone with the authority has made it, and it still applies |
| Acceptance | The earlier result has been accepted for this use, if the work relies on that |
| Access or resources | They are available, or an unknown has been dealt with as the assignment requires |

Work can run in parallel when neither part needs the other’s result and they do not change the same material. Name one writer for each shared area, and decide who checks the combined result.

A completed result is not necessarily an accepted one. Do not start work that relies on a pending decision by assuming the answer. Preparing for a likely decision is fine if it is within an existing assignment and the assumption is stated.

When something blocks, name what is blocked, what would unblock it and who can act. Unaffected work can continue if it is still authorized.

### Execution state

This is a shared vocabulary for describing where an assignment stands. `AgentProtocol/PROTOCOL.md`, section “Follow the work”, controls how work moves and when it stops. If the two differ, use the protocol.

| State | Meaning | What usually comes next |
| --- | --- | --- |
| Prepared | Drafted, not authorized | An authorization decision |
| Authorized | Permission given; the starting point still needs confirming | Confirm the working context, then begin |
| In progress | Work is under way within scope | A candidate, a pause or an interruption |
| Paused | Stopped deliberately because of a hold, limit or needed decision | Resolve the reason, confirm authorization, then resume |
| Interrupted | Stopped unexpectedly; the last action may have an unknown outcome | Establish the actual state before anything else |
| In review | An identified candidate is being checked | Findings and a recommendation |
| In correction | An authorized remedy for named findings | A new candidate and the affected checks |
| Accepted | An authorized person accepted the result for a stated purpose | Closure, or separately authorized next work |
| Closed | An authorized person ended the assignment, with any open matters recorded | Nothing under this assignment |

Work can be paused or interrupted while it is active, including during review or correction. Note which phase it was in and who is responsible.

An interruption does not reopen a closed assignment or undo an acceptance. Reopening an assignment, or replacing or reconsidering an accepted result, needs a decision from someone with that authority, within the requirements of `AgentProtocol/PROTOCOL.md`.

Not every assignment passes through every state. A small task may go from authorized to accepted in one exchange. An assignment can also close without acceptance, for example when the owner cancels it.

A **checkpoint** is a record, not a state. It can be made whenever continuity matters.

Always report two things: **where the work stands** and **what is permitted next**. “Accepted; integration not authorized” is complete. “Accepted” alone invites someone to assume the rest.

### Handoff coordination

Prefer to hand over after a discrete result is finished and its evidence is saved. The recipient needs:

- the objective, constraints, holds and stopping point;
- the exact candidate and where its evidence is;
- what is unfinished, unverified or disputed;
- decisions made and decisions still needed;
- who is responsible now, and the next authorized action;
- the active profile, or none, and mandatory instructions in the form their source requires.

Confirm that the recipient can open what is referenced. Responsibility changes only through an authorized transfer, as described in `AgentProtocol/PROTOCOL.md`, section “Identify the recipient”.

If work was interrupted, do not pass it on as though it were a finished piece. Follow `AgentProtocol/PROTOCOL.md`, section “Checkpoint and recover”. Running out of allowance is a reason to checkpoint and ask. It is not permission to give the work to someone else.

Continuing with the same participant is often simplest when the context is still useful and the role has not changed. A new assignment does not by itself require a new session.

### Independent verification

Three judgments stay separate:

| Judgment | Made by | Result |
| --- | --- | --- |
| Self-verification | Whoever did the work | What they checked and found |
| Independent review | Someone who did not do the work and has no compromising conflict | Findings and a recommendation |
| Acceptance | The owner, or someone authorized to accept | A decision for a stated purpose |

To arrange a review, confirm that the reviewer is independent and can inspect the exact candidate and its evidence directly. A different model or provider does not establish independence. A coordinator who shaped the implementation should not be presented as its independent reviewer.

When a review finds a material defect:

1. Keep the finding attached to the candidate it describes.
2. Obtain a decision, then authorize a correction limited to the named findings.
3. Produce a new identifiable candidate. Do not overwrite the earlier evidence.
4. Have the correction and anything it could affect reviewed again.

The same reviewer can continue through several rounds, provided they do not make the corrections. `AgentProtocol/PROTOCOL.md`, section “Review and correct”, controls.

A coordinator may summarize a review and recommend acceptance. A coordinator cannot accept its own work on the owner’s behalf. If a required independent reviewer is unavailable, report the requirement as unmet.

### Resource awareness

Notice what the work is using, across all participants: allowance, context, reasoning settings, time, retries, automatic context compaction, use of auxiliary models and human attention. Record what is easy to see and helps a decision.

- Mark each value as measured, reported, estimated or unknown, with its time if it can change. Unknown is not zero.
- Some hosts do not show allowance or token use. If an assignment requires a value that is unknown, ask for a decision about that assignment. An earlier exception does not carry over.
- Automatic compaction can remove instructions from a session. Reread affected requirements before relying on them.
- Consider the total cost of an assignment, including reviews, handoffs and the coordination itself.

Scarcity can justify a simpler authorized method, a pause or a request. It does not quietly reduce the deliverable or skip a required check. See `AgentDoctrine/AGENT-SCOPE-001.md`, `AgentCodex/Standards/RESOURCE-MANAGEMENT.md` and `AgentCodex/Templates/EXECUTION-OBSERVATION.md`.

### Human intervention

Bring a decision to the person who can make it when:

- work needs authorization, or would go beyond what was granted;
- the objective, deliverable, acceptance criteria or a required check would change;
- instructions conflict, or an exception is needed;
- a provider, model, host or reasoning level would differ from what was authorized;
- a required value, reviewer or access is missing;
- a result needs acceptance, or a hold would need lifting;
- an effect is hard to reverse, leaves the agreed audience or changes shared history.

Do not ask again about ordinary steps that an assignment already covers. Repeated confirmations cost attention and make the important ones easier to miss. Combine related questions where practical.

A useful request says what is needed, why, what the options are, what each would affect and what is waiting. Use the approval mechanism the host provides when there is one. Do not work around a blocked permission.

Silence is not approval. Neither is being available, having approved something similar or having authorized an earlier assignment.

## Ways of working

The Project Owner adopted this principle for the framework:

> AgentFoundry shall support single-agent and multi-agent operation as first-class operating modes. Neither mode shall require a particular provider, additional subscriptions, automated orchestration or an active customization profile. Transitions between modes shall preserve authorization, responsibility, evidence and applicable verification requirements.

In practice, changing the team does not transfer authority, erase responsibility or evidence, or waive required independent review:

- **Adding a participant** does not move existing work to them. That needs an authorized transfer.
- **Returning to one agent** does not cancel open obligations. Keep the evidence, holds and any review still required.
- **In either mode**, an agent checking its own work is self-verification. If independent review is required and no independent reviewer is available, the requirement remains unmet.

| Arrangement | Who coordinates | What it looks like |
| --- | --- | --- |
| One person, one agent | The person | A short assignment, a result and a decision in one conversation |
| One person, several assignments | The person, or an agent asked to keep track | A short list of what is active, waiting and finished |
| Several participants | The owner or a named coordinator | Named roles, one writer per area and a separate reviewer where needed |

**Manual coordination is a complete way to use this architecture.** It needs no particular host, provider, server, database or tool. A conversation, a task list or project notes can hold the state.

For small work, a note like this may be all the coordination needed:

> Parser fix: candidate 2 ready, in review with Sam. Import screen: waiting for the parser fix to be accepted. Owner decision needed: may the import screen change the file format? Release: on hold.

The note shows where things stand. It does not replace a checkpoint, verification record or other evidence that adopted governance or procedure requires. For small work, one conversation can hold all of these, provided the information is there and can be found.

Add coordination only when it prevents a real problem. If tracking the work takes more effort than doing it, simplify.

## Lessons behind this design

These came from the document-level development of AgentFoundry. They are experience, not proof that the approach works elsewhere:

- Settings and starting state are worth checking before work begins, because reported and actual values can differ.
- Reviewers who kept their context could check a correction without starting over.
- Keeping failed findings and earlier candidates made later decisions easier to trace.
- Separate decisions for acceptance and integration kept a favorable review from becoming permission to change shared history.
- Checking the integrated result separately confirmed that what was accepted was what arrived.
- Some resource information was never available, so it had to be recorded as unknown.

## Architecture and future implementation

Everything above can be done by hand today. Software might later help by tracking state, showing pending decisions, suggesting participants or flagging a mismatch.

Any such tool would be one possible implementation. It would work within the same limits as a human coordinator and leave a manual alternative. It would display decisions, not make them.

This document does not choose or require a design, a storage format, a provider interface or a central service. `BACKLOG.md`, section “AgentOrchestrator — optional coordination design”, lists ideas for later consideration. They are not authorized work.

## Status and next decisions

- The Project Owner adopted this document-level architecture after independent review. Its documents are integrated in the private repository.
- The owner authorized this foundation before M05. M05 practical validation began and is suspended; completion of M05 is not required for the initial documentation release, while in `ROADMAP.md`, section “M06 — AgentOrchestrator design and optional implementation”, the dependency on M05 evidence still applies to the rest of M06.
- M06 is not complete. Its failure scenarios, comparison across the M05 conditions and recommendation on implementation remain to be done.
- The framework and this architecture have not completed operational qualification.
- AgentZero remains inactive.
- Building software would need its own authorization.
- Initial documentation release candidate prepared; public publication requires explicit owner authorization.
