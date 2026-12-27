# Resource management

**ADOPTED GUIDANCE**

Use this to plan the effort for an assignment, notice when it is getting out of hand and stop without losing work. Resources include allowance, money, time, context and human attention.

These are recommendations. `AgentDoctrine/AGENT-SCOPE-001.md` sets the obligations, and `AgentProtocol/PROTOCOL.md` controls reassessment, checkpoints and recovery. A resource shortage does not authorize a smaller deliverable, a skipped required check or a different provider.

## Before starting

Look at the information readily available:

1. **Is there enough to reach a useful stopping point?** Include checking and reporting, not just producing the work.
2. **Which limits apply to this route?** Allowance shown elsewhere may not apply to the provider, account or host being used.
3. **When do they reset?** A reset during the work may help. One days away may affect when to start.
4. **What if the amount is unknown?** Say so. For small, low-risk work, continuing may be reasonable if the assignment allows it. If the assignment requires confirmed allowance, stop and ask.

Allowances take different forms and are not interchangeable:

| Type | Watch for |
| --- | --- |
| Rolling or session window | It may run out during one long task, then recover soon. |
| Weekly or billing-period allowance | A nearly full session can hide a nearly empty week. |
| Model-specific limit | One model may be unavailable while others still work. |
| API credit or paid extra usage | Continuing may spend money. Confirm that spending is authorized. |
| Route availability | A subscription may have allowance that a particular host cannot use. |

## Set a proportionate budget

For small work, “one pass, then return” may be enough. For larger or uncertain work, agree on:

- a useful result that can be finished and checked in one stretch;
- a point at which to reassess, such as two failed attempts or a share of the allowance;
- any firm ceiling, clearly distinguished from a reassessment point;
- a reserve for verification, evidence and a handoff.

Protect the reserve. If it is about to be used for more implementation, pause while there is still room to preserve the work. Estimates can be rough, but label them as estimates.

## While working

**Watch the context.** Long sessions may resend earlier material with each request, so a short reply can still involve a large input. Caching can reduce the cost or allowance used, depending on the provider, but cached material still occupies context. Read what the task needs, refer to stable files instead of pasting them again and keep large logs outside the conversation. Do not trim mandatory instructions to save space.

**Separate work from waiting.** Active execution time and total elapsed time answer different questions. Note major delays from approvals, builds, outages or a wrong workspace so they are not mistaken for slow work by the model.

**Count the whole path.** Retries, recovery, handoffs, duplicate checks and human intervention can cost more than the original task.

**Avoid unnecessary switching.** A new provider or host needs context, access checks and time to establish the current state. Where practical, finish a discrete result and preserve its evidence before transferring responsibility. Switch when there is a clear benefit and authority to do so, not simply because another allowance looks fuller.

## When to stop

Pause when further effort is unlikely to change a decision, supporting work is displacing the deliverable, a boundary has been reached or continuing would use the reserve. Then compare the options:

- a simpler authorized method that still delivers the agreed result and evidence;
- a checkpoint now and continuation after a reset;
- an authorized transfer;
- a decision to provide more resources or change the objective.

The last two need a decision from whoever has that authority. If required verification cannot be completed, report it as incomplete. Do not replace it with a weaker check and call it a pass.

If interruption looks likely, save the candidate, evidence, incomplete work, uncertain operations and next safe action before resources run out. Use `AgentProtocol/PROTOCOL.md`, section “Checkpoint and recover”.

## Reading measurements

- **Unknown is not zero.** If token use or allowance is not reported, record it as unknown.
- **Keep token types separate.** Input, output and cached tokens may be priced or limited differently. Hosts may also count them differently, so check whether cached tokens are already included in the input total.
- **Note the source and time.** A cached display may be out of date.
- **Be careful with differences.** Allowance before and after includes any other use of the same account, and rounding can hide small tasks.
- **Do not chase precision.** Use readings that are easily available. Measurement is not a project of its own.

## Judge the result, not the activity

Compare resources with the **accepted deliverable**: its quality, evidence, defects, rework and recovery. A cheap attempt that has to be repeated may cost more than a careful one. Tokens generated, lines of code, elapsed time and apparent allowance use do not show productivity by themselves.

Compare setups only when the tasks, conditions and acceptance criteria are similar. Otherwise, record what happened without declaring a winner. `AgentCodex/Templates/EXECUTION-OBSERVATION.md` offers a short format.

Personal thresholds and provider-specific optimizations belong in an optional profile such as AgentZero. This standard works without one.
