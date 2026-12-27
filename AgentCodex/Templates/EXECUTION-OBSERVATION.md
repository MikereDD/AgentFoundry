# Execution observation

**ADOPTED — OPTIONAL TEMPLATE**

An optional record of how an assignment went. It does not replace the completion report or any evidence the assignment requires. If a report already contains these facts, refer to it instead of copying them.

It supports `AgentProtocol/PROTOCOL.md`, sections “Confirm the working context”, “Connect evidence to claims” and “Reassess the effort”. Those sections determine what an assignment needs; this template adds no requirements.

Use the minimal version for most work. Add only the optional rows that help explain the result or support a likely comparison, and delete the rest.

## Mark where information came from

| Mark | Meaning |
| --- | --- |
| Measured | Read directly from a tool, log or meter. Name it, and give the time if the value changes. |
| Estimated | Calculated or judged. Say how. |
| Reported | Stated by a person, agent or service and not checked. Say who. |
| Unknown | Not available. Do not enter zero or guess. |

A cached value is a measurement of an earlier moment, so include its time. Record a configured reasoning level as requested, not effective. Leave out credentials, account identifiers and private details.

## Minimal observation

Copy this for a simple assignment:

```text
Assignment and date:
Setup (provider, model, host):
Requested reasoning:
Task and deliverable:
Outcome and checks:
Resources worth noting, with source:
Limitations or evidence location:
```

Example with invented values:

```text
Assignment and date: EX-01, 2030-01-15
Setup (provider, model, host): Example Provider, Model A, desktop host
Requested reasoning: Medium
Task and deliverable: Fix the export date format; one-file patch
Outcome and checks: Complete; before and after output compared, passed
Resources worth noting, with source: about 5 minutes (estimated); tokens unknown
Limitations or evidence location: Only the default locale was checked; output is in the assignment conversation
```

## Optional detail

### Execution identity

| Field | Value | Source |
| --- | --- | --- |
| Execution environment | | |
| Access route, if relevant | | |
| Effective reasoning, if known | | |
| Active customization profile, or none | | |

### Assignment characteristics

| Field | Value |
| --- | --- |
| Task category, such as planning, implementation, debugging or review | |
| Objective | |
| Complexity, uncertainty and risk | |
| Required tools | |
| Required verification or evidence | |

### Resources

Use one allowance row for each window that matters.

| Allowance window | Before | After | Resets | Source and time |
| --- | --- | --- | --- | --- |
| | | | | |

| Field | Value | Source |
| --- | --- | --- |
| Input tokens, noting whether cached tokens are included | | |
| Output tokens | | |
| Cached tokens | | |
| Context size | | |
| Active execution time | | |
| Total elapsed time | | |
| Environmental delays | | |
| Retries and recovery | | |
| Handoff or rework | | |

### Outcome

| Field | Value |
| --- | --- |
| Status: complete, incomplete or blocked | |
| Deliverable quality, and who judged it | |
| Verification results, including checks not run | |
| Material defects | |
| Independent review result, if any | |
| Evidence location | |
| Limitations and unresolved issues | |

Label an implementer’s own check as such. It is not independent review.

## Before comparing observations

Check that the tasks, conditions, tools and acceptance criteria are similar. Note anything that differed. One observation describes one assignment. It does not rank a model, provider or host.
