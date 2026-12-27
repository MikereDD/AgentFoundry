# Observations

**ADOPTED — OPTIONAL PROFILE, INACTIVE UNLESS SELECTED**

An observation records what happened during one piece of work: the setup, the outcome and any resource readings that were easy to obtain. Memory tends to keep the striking cases, so a short record gives later decisions a fairer starting point.

Execution observations are kept outside the public foundation distribution unless separately reviewed and included.

## What an observation is not

- **It is not a preference.** A setup that worked once does not become how we choose to work until the owner decides so.
- **It is not an experiment result.** It can suggest a question or hypothesis for `AgentZero/Experiments/README.md`, but it was not designed to answer one.
- **It is not proof.** One record describes one assignment under its own conditions.

## Recording one

Recording is optional. When it is useful, start with the minimal version in `AgentCodex/Templates/EXECUTION-OBSERVATION.md`.

The minimal version has one line for requested reasoning. That may not be enough when the authorized and configured levels differ, or when it matters that one of them is uncertain. In that case, record the authorized, configured and effective levels separately, as defined in `AgentZero/Preferences/EXECUTION.md`, section “Confirming what was used”. Leave any level you cannot confirm as unknown.

If a completion report already holds the details, give the assignment identifier and add only what helps a later reader. Do not copy reports or logs here.

## Showing where a value came from

Use the template’s four marks:

| Mark | Example |
| --- | --- |
| Measured | Output tokens read from a session log |
| Estimated | A duration judged from the length of a conversation |
| Reported | A result stated in someone else’s report and not checked |
| Unknown | An allowance the host did not show |

Unknown stays unknown. It does not mean zero, and it should not be filled in later from a guess. If better evidence appears, add it with its source and keep the original statement visible.

Say what each measurement covers. “Two minutes” means little without its start and end points. Older observations may have missing values, or may have been measured between different points.

## Comparing with care

Two assignments can differ in their task, size, role, host, context, reasoning and acceptance criteria. Any of these can explain a difference in time or tokens. An implementation and a review, for example, are different kinds of work, and their durations do not show which model is faster.

Before comparing, check that the tasks and conditions are similar and the measurements cover the same thing. Otherwise, describe each one separately.

## Seeing resource use more clearly

Current records have gaps because each host shows different information. These topics are saved for future investigation. They are not requirements, and nothing here authorizes research, new tools or automation.

- What different agent hosts reveal about resource use
- Existing tools for monitoring usage
- Interfaces that providers and agent hosts officially support
- Custom monitoring plugins, only where existing solutions are not enough
- Separate accounting for the main model and any auxiliary models the host uses
- Visibility of context growth, caching and compaction
- Ways to protect limited resources and keep a reserve
- Resource use compared with accepted deliverables

The preferred order is:

1. Find out what existing tools and supported interfaces show.
2. Identify the gaps that matter.
3. Decide whether existing solutions are good enough.
4. Consider a custom plugin only if they are not.
5. Compare what is learned with the quality and resource use of completed work.

## Protecting private information

Leave out credentials, account identifiers, private paths, private conversations and details of a personal machine that do not affect the result. Refer to evidence by assignment identifier. See `AgentZero/PROFILE.md`, section “Privacy and distribution”.
