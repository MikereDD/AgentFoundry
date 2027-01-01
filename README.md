# AgentFoundry

<p align="center">
  <img src="assets/agentfoundry-emblem.png" alt="AgentFoundry emblem" width="400">
</p>

**Human-directed. Agent-executed. Evidence-verified.**

AgentFoundry is a documentation-first framework for directing AI-assisted software development. It gives people and agents a shared way to describe work, limit its scope, check the result and leave enough information for someone else to continue.

**M01, M02 (AF-M02-004/D40), M03 (AF-M03-007-E/D71) and M04 are closed at document level. AgentProtocol is effective under AF-M03-005/D59. The Project Owner has adopted AgentCodex as practical guidance, AgentOrchestrator as a document-level coordination architecture and AgentZero as an optional customization foundation. AgentZero remains inactive. M05 practical validation began and is suspended; completion of M05 is not required for the initial documentation release, while the rest of M06 still depends on M05 evidence. The framework has not completed operational qualification. Initial documentation release candidate prepared; public publication requires explicit owner authorization.**

The project is defining its methodology. It is not a language model, an agent runtime or a released automation product.

## Why use a framework?

A request like “fix the import” leaves important questions open. Which inputs fail? May the agent change the file format? Did it test the fix, or just suggest one? If the session ends, who knows what remains undone?

A small assignment can answer those questions in a few lines:

> **Goal:** Make the importer accept a quoted comma in a field.
>
> **Scope:** Change the parser and its tests only. Keep the exported format unchanged.
>
> **Evidence:** Show the failing example before the fix, its result afterward and the existing test results. Identify any checks you could not run.
>
> **Stop:** Return the changes for review. Do not publish.

This is an example, not a required template. It works as a starting point for a beginner using one language model, including in conversational “vibe coding.” A team can give the same example and the changed files to a separate reviewer without forwarding an entire chat.

## Who decides?

The human owner sets the goal, authorizes the work and makes final decisions. Agents can question assumptions, propose a smaller fix or challenge a conclusion with evidence. A good recommendation is not permission to act.

Development produces a change. Verification checks specific claims about it. Qualification asks whether the evidence meets the agreed standard for a particular use. Publication is a separate, explicitly authorized decision. A passing test answers only the question it tested.

## Four core components, one framework

AgentFoundry connects four areas of responsibility across the development lifecycle:

| Component | Question | Responsibility |
| --- | --- | --- |
| AgentDoctrine | What is allowed? | Human authority, mandatory policies, safety and accountability. |
| AgentProtocol | How does work proceed? | Assignments, checkpoints, verification, handoffs, review and release procedures. |
| AgentCodex | What can help with the task? | Standards, templates, technical guidance, examples and lessons learned. |
| AgentOrchestrator | Who is doing what? | Coordination of assignments, shared state and review across people and agents. It is used by hand; no orchestration software exists. |
| AgentToolKit | What are the observed facts? | Native deterministic read-only diagnostics, versioned reporting and explicit failure handling. Independent of AgentZero; holds no governance, authorization or orchestration authority. |

All four have adopted document-level foundations. That is not operational qualification: practical validation began under M05 and is suspended, and the framework has not completed operational qualification. Adopting AgentCodex did not make its recommendations mandatory or its templates compulsory, and coordinating work through AgentOrchestrator gives no one extra authority.

**One agent or several.** Working with a single agent and working with a team of agents are both fully supported. Neither needs a particular provider, extra subscriptions, orchestration software or an active profile. Changing from one to the other keeps the same authorization, responsibilities, evidence and required checks. An agent checking its own work is not independent review, however many agents are involved.

The framework is designed to work without a particular model, provider or tool. For example, if an agent cannot run a test, it can describe the missing check for a person or another authorized agent instead of claiming a pass.

## Optional customization: AgentZero

**AgentFoundry defines how anyone can direct LLMs. AgentZero defines how we prefer to direct them.**

Start with the universal framework. You need neither a profile nor orchestration software to use the assignment example above. A profile can change how an agent reports a test failure, for instance, but cannot turn that failure into a pass or authorize publication.

AgentZero is the Project Owner’s optional customization and experimentation profile, not a fifth core component. The owner has adopted it as the intended customization foundation for their own workflow. Adoption did not activate it: the profile applies only when it is explicitly selected for specific authorized work. Its shareable conventions are kept here as an example others can adapt. Any public distribution defaults to no active profile. Other users can leave AgentZero off, omit it, remove it, customize it or use their own profile instead.

See `ARCHITECTURE.md`, section "Optional customization profiles". The profile’s documents are in `AgentZero/`, starting with `AgentZero/README.md`. They are inactive, and no software loads or activates them.

## Where to start

Repository paths start at the repository root, even in nested documents. Use forward slashes and exact capitalization. When referring to a section, give its heading by name. Mark future paths as proposed.

- **New here?** Start with `AgentCodex/GETTING-STARTED.md`. It is a short guide with an instruction you can copy, a five-step workflow and guidance on adopting the framework externally (section "Using AgentFoundry in your own project").
- Read `ARCHITECTURE.md` for responsibility boundaries and a proposed handoff model.
- See `ROADMAP.md` for milestone decisions and acceptance criteria. `BACKLOG.md` records future design objectives, not authorized work.
- Read `AgentDoctrine/README.md` for the binding doctrine and standalone policies. Start with `AgentProtocol/README.md` for the adopted manual workflow.
- See `AgentCodex/README.md` for practical guidance on development methods, model and reasoning selection, resource use and continuous improvement, along with optional templates and examples.
- Coordinating several assignments, people or agents? See `AgentOrchestrator/README.md`. For one agent and one task, you can skip it.
- Need deterministic read-only diagnostics or reporting? See `AgentToolKit/README.md` and `AgentToolKit/INTEGRATION.md`. AgentToolKit is a native foundation component independent of AgentZero.
- Working on AgentFoundry itself? Read `AGENTS.md` and the mandatory Git attribution policy `GIT-ATTRIBUTION-POLICY.md` in full before Git operations. These requirements carry forward to delegated work.

AgentFoundry applies the same approach to its own development: narrow assignments, inspectable changes, explicit limitations and a human decision before proceeding.

## License

To the extent applicable rights are held by the project, AgentFoundry’s distributed documentation and any future software included in a public distribution are licensed under the Apache License, Version 2.0. See `LICENSE`.

Private evidence, personal configurations and other material not intended for distribution are excluded. Third-party material remains under its own license, and embedded provenance or content credentials on distributed assets are preserved where present. Choosing a license does not authorize publication: public publication requires explicit owner authorization.
