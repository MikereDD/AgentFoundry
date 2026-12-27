# Example: the solo workflow with AgentZero selected

**ADOPTED — ILLUSTRATIVE EXAMPLE**

**This comparison is hypothetical.** Nothing here was run, and writing or reading it does not select AgentZero for any real work.

It repeats the task in `AgentCodex/Examples/SOLO-WORKFLOW.md` with one difference: Maya selects AgentZero. Read that example first. It is complete without this one.

## The task stays the same

Notes with a slash in the title, such as “Plans 3/4”, fail to export. Maya wants that fixed by the one coding agent she already uses.

Her objective, scope, constraints, verification and deliverable are word for word the same as in the original. Titles that already export must keep the same file names, and the agent must not commit.

## Maya selects the profile

Maya is responsible for this project, so she can choose a profile for it. She adds two lines to the original assignment:

```text
Active profile: AgentZero.
Reasoning: Medium.
```

The first line selects the profile for this assignment only. AgentZero has no preference about Maya’s export code. It affects only how the work is carried out where she has left a choice.

The second line is her own decision, made with the profile’s guidance. The original assignment did not mention a reasoning level.

## What changes

| Choice | Original example | With AgentZero | Source of the preference |
| --- | --- | --- | --- |
| Setup | Maya uses the agent she has. No reason is given. | She considers what the task needs, then keeps the same agent because it has the code and can run the tests. | `AgentZero/Preferences/EXECUTION.md`, section “Choosing a setup” |
| Reasoning level | Not mentioned | She chooses the lowest level she thinks is adequate. | `AgentZero/Preferences/EXECUTION.md`, section “Choosing a reasoning level” |
| Reporting the setup | Not mentioned | The agent reports the authorized, configured and effective levels separately. | `AgentZero/Preferences/EXECUTION.md`, section “Confirming what was used” |
| Second report | The agent “reports again”. The form is left open. | The agent gives the new results and refers to the first report for facts that have not changed. | `AgentZero/Preferences/WORKFLOW.md`, section “Evidence that answers the question” |

Choosing the lowest adequate level is an established preference. The idea that Medium suits ordinary implementation is only a hypothesis. This example does not test it, and a different level might have worked as well or better.

## How the work goes

**Starting.** The agent reproduces the failure, mentions the unfinished settings change and leaves it alone, as before. It adds:

> Active profile: AgentZero, selected in your assignment. Reasoning: Medium authorized, Medium configured for this session, effective level unknown.

Naming the profile and its source is not a preference. `AgentProtocol/PROTOCOL.md`, section “Confirm the working context”, asks for it with any profile or none.

**Making the change.** This is the same as before. The agent replaces the slash with a hyphen and saves the idea about very long titles for later. AgentZero also prefers saving ideas this way, but the original agent did it without a profile, so it is not a difference.

**First report.** The agent runs every check Maya asked for and reports the same result: the objective is partially satisfied, because “Plans 3/4” and “Plans 3-4” would now get the same file name. The profile gives it no reason to soften or leave out that problem.

**Maya’s decision.** She authorizes the same correction: add a number if the name is taken, within the same scope and limits, then test that case and repeat the earlier checks.

The agent keeps the same reasoning level. The cause of the problem is already known, so there is no reason to ask for more. Raising the level would have needed Maya’s approval.

**Second report.** The agent repeats all the earlier checks on the corrected version. Its report is shorter, but its testing is not:

```text
Self-verification by the implementing agent (illustrative results)
Objective satisfied: Yes. "Plans 3/4" exports, and a number is added when the name is taken.
Verification: Name-collision test passed. Repeated on this version: slash export, export tests and the same five ordinary titles, all passed.
Findings: The collision in the first report is corrected. No new findings.
Limitations: Unchanged from the first report.
Recommendation: Ready for your decision.
```

**Accepting.** Maya looks at the change, tries an export herself, accepts it and commits it. These are still her decisions and her actions.

## What does not change

| Requirement or gate | In both versions |
| --- | --- |
| Final authority | Maya decides. Neither the agent nor the profile can. |
| Scope | The export file-name code and its tests |
| Constraint | Existing file names stay the same |
| Unrelated work | The settings change is left alone |
| Verification | Every check Maya asked for, including the repeated ones |
| Disclosure | The name collision and the unexamined long titles are reported |
| Correction | Starts only after Maya authorizes it |
| Acceptance | Maya accepts the corrected version after her own check |
| Commit | Maya only. The agent has no permission to commit. |
| Release | Not authorized by the assignment, the profile or Maya’s acceptance |

These come from Maya’s assignment and the adopted sources, mainly `AgentDoctrine/DOCTRINE.md`, sections “Authority and roles” and “Scope and permission”, and `AgentProtocol/PROTOCOL.md`, section “Check permission for each effect”. A profile cannot change them, as `AgentZero/PROFILE.md`, section “What selection changes”, explains.

If a preference had conflicted with the assignment, the agent would have followed the assignment. For example, if Maya had asked for the second report in full, it would have written it in full.

## Without AgentZero

Remove the profile line, and the original example still works exactly as written. Maya could still choose a reasoning level or ask for short reports, because those choices do not belong to AgentZero. The shared example, templates and protocol do not refer to this document or need it.

## What this comparison does not show

- It does not show that AgentZero makes work faster, cheaper or better. No results were measured.
- It covers one small task with one agent. Handoffs, independent review and larger risks are not tested here.
- The differences are modest because the original already follows many of the same practices.
- Trying the profile on real work needs separate authorization.
