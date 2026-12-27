# Reasoning selection

**ADOPTED GUIDANCE**

Use this when a model offers a choice of reasoning levels. **Choose the lowest level adequate for the objective, not simply the lowest available.** Adequate means it can reasonably be expected to produce the agreed result and support the required checks.

These are recommendations. `AgentDoctrine/AGENT-SCOPE-001.md`, section “7. Model and Reasoning Selection”, sets the obligations. Nothing here permits an agent to change its own settings beyond what the assignment allows.

## Choose a starting level

These approved starting points are **experimental hypotheses**, not comparative findings:

| Reasoning level | Hypothesized application |
| --- | --- |
| Low | Routine administration and established procedures |
| Medium | Ordinary implementation and focused debugging |
| High | Complex architecture and difficult root-cause investigation |
| Extra High | Exceptional unresolved problems where supported and justified |

Choose by the difficulty of the thinking, not the size or name of the task. A long list of routine edits may suit Low. A one-line change to a permission check may deserve more. Straightforward corrections and document reviews can fall in different rows depending on their complexity, risk and evidence needs.

Consider a higher starting level when:

- several causes or designs are plausible and the evidence conflicts;
- many constraints must hold at once;
- a subtle mistake would be costly or hard to detect.

A lower level may be enough when the steps are known, the result is easy to check and mistakes are easy to undo.

If nothing points elsewhere, Medium is a reasonable first choice for ordinary development. That is also a hypothesis.

## Find the real problem before changing level

More reasoning cannot supply a missing file or permission. After a poor result, check the cause:

| What you see | Look first at |
| --- | --- |
| Commands fail, or files are missing or out of date | Environment, workspace or access |
| The result answers a different question | The objective, scope or conflicting instructions |
| Important facts are absent or invented | The supplied context and sources |
| Earlier decisions are forgotten | Context size and the current checkpoint |
| The facts are right, but the analysis misses interactions or contradicts itself | Reasoning level or model suitability |

Fix the first four at their source. Only the last clearly suggests that more reasoning might help, and even then the model itself may be the limit.

## Move up or down

**Consider moving up** when the inputs and environment are sound, a specific analytical gap remains and closing it matters to the result. Say what the higher level is expected to resolve.

**Consider moving down** when the difficult decision has been made and the remaining work is well defined and easy to check. For example, a design might need High while the edits that follow need only Medium. Avoid changing levels for small steps if doing so costs more than it saves.

Before another attempt, identify what will be different: new evidence, a revised hypothesis, a corrected instruction or a justified change of level. If nothing has changed, stop and reassess using `AgentProtocol/PROTOCOL.md`, section “Reassess the effort”. Raising the level repeatedly is still repetition.

## Change level safely

1. Check whether the assignment permits the change. If not, recommend it to the person who can decide, with the reason and likely cost.
2. Preserve the current candidate, evidence, failed attempts and open questions.
3. Confirm whether the change keeps the same session and context. If not, follow `AgentProtocol/PROTOCOL.md`, section “Checkpoint and recover”.
4. Record the old and new requested levels, then continue from the verified state. Do not repeat sound work only because the level changed.

An assignment can allow this in advance:

> Start at Medium. You may use High for the root-cause analysis if Medium leaves competing explanations. Return to Medium for the fix.

## Read labels carefully

Providers use different names, scales and defaults. “High” from one is not known to equal “High” from another, and some models offer no setting. Map the task to the options available and note any uncertainty.

Record the **requested** level separately from the **effective** level. A setting on screen shows what was requested. If the host or provider does not report what was applied, the effective level is unknown.

## What the level does not change

Higher reasoning is not evidence that an answer is correct, and it does not replace required tests or independent review. Lower reasoning does not justify a smaller deliverable, fewer required checks or weaker reporting. If the authorized level proves inadequate, report the gap instead of lowering the standard.

Personal defaults and tested combinations belong in an optional profile such as AgentZero. This standard works without one.
