# AgentOrchestrator

**ADOPTED ARCHITECTURE — NO SOFTWARE EXISTS**

AgentOrchestrator is the coordination component of AgentFoundry. It helps whoever is running the work answer one question: **who is doing what, and what has to happen next?**

It describes how to coordinate. It is not software, and nothing here runs, monitors or routes anything. A person with a list and a conversation can do all of it.

## What it does and does not do

AgentOrchestrator arranges work that someone has already authorized: matching it to participants, tracking dependencies and state, moving results between people or agents and bringing decisions to the right person.

It gives no permission. Coordinating a task does not include approving it, changing its objective or accepting its result.

| Question | Where to look |
| --- | --- |
| Who may decide, and what limits apply? | `AgentDoctrine/DOCTRINE.md` |
| How does work proceed, stop, recover and change hands? | `AgentProtocol/PROTOCOL.md` |
| What is a good way to do this kind of task? | `AgentCodex/README.md` |
| Who is doing what, and what is waiting on whom? | `AgentOrchestrator/ORCHESTRATOR.md` |

If this document differs from adopted governance or procedure, follow the adopted source.

## Do you need it?

Working with one agent and working with several are equally supported. Neither needs a particular provider, extra subscriptions, automated orchestration or an active profile.

- **One person, one agent, one task:** probably not. Use `AgentCodex/GETTING-STARTED.md`. You are already coordinating.
- **Several assignments, participants or review rounds:** read `AgentOrchestrator/ORCHESTRATOR.md`.

## Find what you need

All of these sections are in `AgentOrchestrator/ORCHESTRATOR.md`:

- **What may a coordinator do?** “The coordinator’s role”
- **How do the components fit together?** “How it fits with the other components”
- **Who should do this task?** “Capability matching”
- **What can start now?** “Dependency management” and “Execution state”
- **How does work change hands?** “Handoff coordination”
- **When should I ask the owner?** “Human intervention”
- **Can I do this by hand, or change from one agent to several?** “Ways of working”

## Current status

| Item | Status |
| --- | --- |
| Document-level architecture | Independently reviewed, and adopted by the Project Owner |
| Private repository integration | Complete |
| Operational qualification | Not completed (the framework has not completed operational qualification) |
| Coordination software | Does not exist and is not authorized |
| The rest of M06 | Pending. `ROADMAP.md` makes it depend on evidence from M05, where practical validation began and is suspended. Completion of M05 is not required for the initial documentation release. |
| Public distribution | Initial documentation release candidate prepared; public publication requires explicit owner authorization |

The Project Owner authorized this document-level foundation before M05. It draws on experience from building AgentFoundry itself. That experience is not operational qualification and does not replace the evidence M05 is meant to provide.

The optional AgentZero profile remains inactive and is not needed here.
