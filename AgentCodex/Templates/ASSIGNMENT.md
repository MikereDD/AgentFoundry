# Assignment

**ADOPTED — OPTIONAL TEMPLATE**

An optional starting point for telling an agent, or a person, what you want done. It supports `AgentProtocol/PROTOCOL.md`, section “Agree on the assignment”.

Filling in a template does not grant authority. The permission comes from the person giving the assignment and cannot exceed what they are allowed to approve.

## Minimal assignment

```text
Objective:
Scope:
Constraints:
Verification:
Deliverable:
```

| Field | What to write |
| --- | --- |
| Objective | The result you want, not just the activity |
| Scope | What may be changed or examined |
| Constraints | What must stay the same, and anything that needs your approval first |
| Verification | What would show that it worked |
| Deliverable | What you want back, and where the work should stop |

This is enough for most routine work. A clear sentence or two can replace it.

## Example

This assignment is illustrative:

```text
Objective: Fix the application startup error.
Scope: Startup initialization.
Constraints: Preserve existing functionality.
Verification: Reproduce the error, correct it, and run relevant tests.
Deliverable: Working correction and concise report.
```

## Optional detail

Copy only the lines that answer a real question about this work, and delete the rest. You do not need to write “not applicable”.

**When several people, agents or assignments are involved**

```text
Assignment identifier:
Issued by, and authority for the work:
Assigned to, and role:
Completion and handoff expectations:
```

**When the starting point matters**

```text
Execution environment:
Existing baseline (version, files or known changes):
Protected files or behavior:
```

**When mistakes would be costly**

```text
Authorized effects (for example edit, commit, deploy):
Explicit exclusions:
Stop conditions:
Recovery steps:
```

**When the result needs closer checking**

```text
Acceptance criteria:
Evidence to return, and where to keep it:
Independent review needed, and by whom:
```

**When resources or setup matter**

```text
Model, provider or host:
Reasoning level:
Resource limit, and what to do when it is reached:
```

## Before you send it

- Could the recipient tell when the work is finished?
- Is anything off limits that you have not mentioned?
- Does any requirement from the project or an earlier decision need to be included?

If a missing answer would change the work, add it. Otherwise, send the short version.
