# Experiment method

**ADOPTED — OPTIONAL PROFILE, INACTIVE UNLESS SELECTED**

This is how we plan to try out an idea under AgentZero. It applies the shared cycle in `AgentCodex/Standards/CONTINUOUS-IMPROVEMENT.md` to personal experiments.

No experiment is authorized by this document. Practical experiments remain deferred while M05 practical validation is suspended. Each experiment also needs an assignment that permits it, and selecting the AgentZero profile is not enough.

## 1. Choose a question that matters

Start with something noticed in real work and connect it to one main category:

| Category | Example of a useful question |
| --- | --- |
| Reasoning efficiency | Is a lower level adequate for this kind of routine edit? |
| Context management | Does continuing a session help with closely related work? |
| Role suitability | Does this setup find real problems when reviewing documents? |
| Handoff efficiency | Which missing details cause a successor to stop and ask? |
| Resource efficiency | Which steps use effort without helping an accepted result? |
| Host reliability | Which access or workspace problems delay the work? |

Write down the expected benefit and what would count against it. If no answer would change a preference, a plain observation is enough.

## 2. Find real work that fits

Use work that is worth doing without the experiment. Avoid urgent, irreversible or high-risk work unless the assignment specifically accepts the added risk. Do not invent tasks to produce numbers.

## 3. Agree on the plan

A few lines in the assignment are usually enough:

```text
Question and category:
Expected benefit, and what would count against it:
Work it will be tried on:
What changes:
What stays the same (objective, deliverable, required checks):
What will be observed or compared:
Resource limit and stop conditions:
Authorized by:
```

If the plan calls for another model, provider, host or reasoning level, the authorization needs to name it.

## 4. Decide whether to compare

Some questions need a comparison and others do not. “What blocks this host?” can be answered by careful observation. “Is this level adequate?” may need only agreed acceptance criteria. “Is A better than B?” needs similar tasks, conditions and criteria for both.

Where a comparison is useful:

- change one main thing at a time where practical;
- set the acceptance criteria before seeing results;
- measure between the same start and end points;
- avoid doing real work twice unless the added cost is justified and authorized.

Repeating a task is not a clean comparison if the second attempt benefits from the first.

## 5. Record what could explain the result

Note only what matters to the question:

- task type, size, difficulty and risk;
- model, provider, host, environment and access route;
- authorized, configured and effective reasoning, as defined in `AgentZero/Preferences/EXECUTION.md`;
- fresh or continued session, and roughly how much context it held;
- tools, permissions, interruptions and waiting;
- who judged the result, and whether they were independent.

`AgentCodex/Templates/EXECUTION-OBSERVATION.md` can hold these. Leave out private information as described in `AgentZero/PROFILE.md`, section “Privacy and distribution”.

## 6. Protect the work

The authorized objective and required verification stay in place throughout. Stop the trial if quality drops, scope begins to drift, a limit is reached or the experiment starts to displace the work. Report the stop. An experiment that ends early can still teach something.

Return to the established method only if the original assignment still authorizes the work, enough resources remain, and no stop condition or hold prevents it. Otherwise, preserve the current state, record a checkpoint and report. A limit on the experiment is not the same as the limit on the whole assignment, and stopping the experiment does not extend either one.

## 7. Evaluate

Look at quality before resources:

1. **Was the deliverable accepted?** Include defects, rework and checks not run.
2. **What did it cost overall?** Include retries, recovery, handoffs and the owner’s attention.
3. **What else could explain it?** Consider the task, context, caching, host, learning from an earlier attempt and chance.
4. **How sure are we?** Name missing measurements and conditions that were not tested.

Token counts, speed and allowance percentages describe activity. They do not show that a result was good. Rounded or cached allowance readings may not change even when resources were used.

## 8. Ask for a decision

Summarize the question, what happened, the limits and a recommended outcome:

| Outcome | Recommendation under AgentZero |
| --- | --- |
| Generally beneficial | Propose promotion through `AgentCodex/Standards/CONTINUOUS-IMPROVEMENT.md`, section “Promote a practice” |
| Personally beneficial | Ask the owner to add or change a preference |
| Ineffective | Reject it and keep a brief note |
| Inconclusive | Keep it experimental and state what evidence is missing |
| Harmful to quality or governance | Discontinue it and report any effect on the work |

The owner decides. Until then, preferences and shared guidance stay as they are. Further trials need their own justification and authorization.

## Keep it small

One question, one piece of real work and a short record make a good experiment. If planning or measuring takes more effort than the answer is worth, stop and record the observation instead.
