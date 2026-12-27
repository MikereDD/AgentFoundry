# Getting started

**ADOPTED GUIDANCE**

AgentFoundry helps you direct LLMs so that you get the result you asked for and can tell whether it works. You decide what should happen. The agent does the work. Evidence shows what was achieved.

You can start with one model, one task and a few sentences.

## Try it now

Pick something small and tell your agent:

```text
Objective: Fix the error that appears when the application starts.
Scope: Startup code only.
Constraints: Keep existing features working. Ask before adding dependencies.
Verification: Reproduce the error, fix it, then run the relevant tests.
Deliverable: The corrected code and a short summary, including anything you could not check.
```

The labels are optional. An ordinary paragraph with the same information works just as well.

## The basic workflow

| Step | What you do | Ask yourself |
| --- | --- | --- |
| 1. Define | Decide what you want to accomplish | How will I recognize a good result? |
| 2. Direct | Tell the agent the objective, limits and expected result | What could it misunderstand? |
| 3. Execute | Let it work within those limits | Does it need a decision from me? |
| 4. Verify | Look at the result and the evidence | What was checked, and what was not? |
| 5. Decide | Accept, correct, continue or stop | Is this good enough for its purpose? |

If the result is not right, say what is wrong and go round again. For a small task, all five steps can fit in one short conversation.

## Three habits that help most

- **Say what must not change.** Agents often try to be helpful by doing more. A clear limit prevents surprises.
- **Ask for evidence, not reassurance.** “It works” is a claim. A test result, a before-and-after example or a screenshot is something you can judge.
- **Ask what was not checked.** A gap you know about is easier to handle than one you discover later.

An agent’s recommendation is not a decision, and finishing one task does not give it permission to start the next. Actions such as deleting data, spending money or publishing need your clear approval.

## Add structure when you need it

| When the work is... | Consider adding |
| --- | --- |
| Small and easy to undo | Nothing more |
| Spread across several files or sessions | A clearer scope and a checkpoint: `AgentCodex/Templates/CHECKPOINT.md` |
| Uncertain | A first assignment to investigate and report, before any changes |
| Risky or hard to undo | Protected items, recovery steps, stop conditions and stronger checks |
| Important enough to need a second opinion | An independent review: `AgentCodex/Templates/REVIEW.md` |
| Shared between people or agents | Named responsibilities and handoffs: `AgentCodex/Examples/TEAM-WORKFLOW.md` |
| Hard to keep track of across several assignments or participants | Light coordination: `AgentOrchestrator/README.md` |

Add only what helps with the problem in front of you. If the process takes more effort than it saves, simplify the process, not the result you need.

Starting small does not switch off rules that already apply. Your project, workplace, tools and AgentFoundry’s adopted governance may all set requirements, even for a short task.

## How the parts fit together

| Component | Question it answers | Available now |
| --- | --- | --- |
| AgentDoctrine | Who decides, and what is required? | Adopted governance |
| AgentProtocol | How does work move from assignment to decision? | Adopted execution requirements, used manually |
| AgentCodex | What methods, templates and examples can help? | Adopted practical guidance, including this guide |
| AgentOrchestrator | Who is doing what, and what happens next? | Adopted coordination architecture, used by hand when needed; no software exists |
| AgentZero (optional, not a core component) | How does the Project Owner prefer to work? | Adopted optional customization foundation; inactive unless explicitly selected |

AgentZero is the Project Owner’s optional profile for personal preferences and experiments. You do not need it, and nothing in this guide depends on it.

## Using AgentFoundry in your own project

You are the Project Owner. AgentFoundry's methodology becomes applicable to your project through your adoption of it. Existing adoption statements and decision identifiers describe AgentFoundry's own development. The repository's `AGENTS.md` and Git attribution policy (`GIT-ATTRIBUTION-POLICY.md`) govern contributions to AgentFoundry; they are not automatically imposed on unrelated projects.

Adopting AgentFoundry does not waive your project's existing instructions, workplace policies or mandatory legal obligations.

## Where to go next

Read what helps with your next task:

1. **See a complete small example:** `AgentCodex/Examples/SOLO-WORKFLOW.md`
2. **Write a clearer assignment:** `AgentCodex/Templates/ASSIGNMENT.md`
3. **Follow the adopted workflow:** `AgentProtocol/README.md`, then `AgentProtocol/PROTOCOL.md`
4. **Understand authority and required policies:** `AgentDoctrine/README.md`
5. **Choose a model or reasoning level:** `AgentCodex/Standards/MODEL-SELECTION.md` and `AgentCodex/Standards/REASONING-SELECTION.md`
6. **Keep effort under control:** `AgentCodex/Standards/RESOURCE-MANAGEMENT.md`
7. **Coordinate several assignments or agents:** `AgentOrchestrator/README.md`. With one agent and one task, you can skip it.

You can begin before reading all of these. Read the third and fourth before consequential work, before handing work to someone else or whenever you are unsure who may decide.

If you are contributing to AgentFoundry itself, read `AGENTS.md` first.
