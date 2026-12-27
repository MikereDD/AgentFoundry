# Model selection

**ADOPTED GUIDANCE**

Use this when deciding who or what should carry out a task. Start with what the task needs, then find a setup that provides it. It applies whether you have one model or several to choose from.

These are recommendations. `AgentDoctrine/AGENT-SCOPE-001.md`, section “7. Model and Reasoning Selection”, sets the obligations. Making a selection, or recommending one, does not authorize a switch.

## Know what you are choosing

“Which model?” is often several questions:

| Part | Meaning | What it does not tell you |
| --- | --- | --- |
| Model | The system producing the analysis or work | Whether it can reach your files or run a tool |
| Provider | The organization or service supplying the model | Which model or account handled a request |
| Agent host | The application that gives the model instructions, tools and permissions | Whether the model suits the task |
| Execution environment | The machine, workspace, network and installed software | Whether the host is allowed to use them |
| Access route | A subscription, API account or other way of reaching the provider | Whether another route works or has allowance left |
| Reasoning configuration | The requested reasoning level or setting | The level actually applied |

Consider the combination. A capable model is unsuitable for a build if its host cannot run the build. A host with every tool does not make its model good at difficult analysis.

## Choose from the task

1. **State the result.** Name the deliverable, the evidence needed and where work stops.
2. **List what is essential.** Leave out anything that is merely convenient.
3. **Rule out setups that cannot meet it.** Missing access or a required tool matters more than general reputation.
4. **Compare what remains.** Consider evidence from similar tasks, then the likely cost of the whole result, including checking and rework.
5. **Confirm authorization.** Use a permitted setup, or ask for a decision. Record the choice and any uncertainty that matters.

If only one setup is available, use the same questions to see whether it is adequate and what gaps to report.

| Need | Ask |
| --- | --- |
| Capability | Does the work call for careful analysis, code changes, visual inspection or something else? |
| Complexity and uncertainty | Is the path known, or must the participant work out what is wrong? |
| Context | How much material must be considered together? Would a focused selection be enough? |
| Tools and access | Which files, commands, applications or services are needed? Has access been demonstrated? |
| Host restrictions | Could sandboxing, workspace choice, approvals or time limits prevent the work? |
| Data handling | Is this provider and host permitted to receive the material? |
| Availability | Is there enough allowance on the route that will be used? |
| Independence | Must the participant be separate from whoever did the work? |

For a small task, a sentence is enough:

> Needs local file edits and the existing test suite. The current setup has run both, so use it.

## Consider the role

| Role | Usually matters most |
| --- | --- |
| Planning | Handling ambiguity, seeing dependencies and challenging assumptions |
| Implementation | Following scope, working with the project’s tools and checking the result |
| Debugging | Reproducing the problem, observing actual behavior and revising a hypothesis |
| Independent review | Direct access to the candidate, a separate viewpoint and willingness to disagree |

Independence comes from the participant’s relationship to the work, not from a brand name. A different model may bring a different perspective, but it is not independent if it helped make the change. A new session of the implementing model does not make an earlier implementer independent. See `AgentProtocol/PROTOCOL.md`, section “Review and correct”.

## Judge the evidence

Prefer verified results from similar work. Check the task, conditions, defects and rework behind them, and how recent they are. A vendor’s description or a general benchmark can suggest what to try, but neither shows that a setup fits your task.

One success shows that one setup completed one task. Different tasks, tools or acceptance criteria do not support a direct comparison. Without comparable evidence, call the choice a judgment and avoid ranking the alternatives. Selection does not have to wait for perfect data.

`AgentCodex/Templates/EXECUTION-OBSERVATION.md` can record results for later comparison.

## When the choice does not work

First find out which part failed. A wrong workspace, missing permission, exhausted route or unclear instruction may not be a model problem, and changing the model may not fix it.

- **Fixable within the assignment:** correct it and continue.
- **An authorized fallback exists:** preserve the current state, confirm the fallback meets the same needs and record the change.
- **No authorized fallback exists:** report the gap and the available options. Do not substitute silently.
- **An operation was interrupted:** establish its outcome before anyone retries.

For important work, agree on fallbacks at the start. Name what may change, such as the host or the provider, and what must stay fixed. Use `AgentProtocol/PROTOCOL.md`, sections “Identify the recipient” and “Checkpoint and recover”, for transfers and recovery.

## Keep personal choices separate

A preferred model, a tested personal combination or a provider-specific tip belongs in an optional profile such as AgentZero, not in this standard. These recommendations work without a profile.
