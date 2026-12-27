# Review

**ADOPTED — OPTIONAL TEMPLATE**

An optional way to record whether work meets its objective. Use it to check your own work, to review someone else’s or to decide what to do with a result. It supports `AgentProtocol/PROTOCOL.md`, sections “Connect evidence to claims” and “Review and correct”.

## Say what kind of review it is

| Kind | Who does it | What it tells you |
| --- | --- | --- |
| Self-verification | The person or agent that did the work | What the implementer checked and found |
| Independent review | Someone who did not implement the work, has no compromising conflict and can inspect it directly | Whether the claims stand up to a separate look |
| Operational qualification | An assigned participant, using agreed criteria | Whether the result is fit for a stated use and conditions |
| Owner acceptance | The Project Owner, or someone authorized to decide | That the result is accepted for a stated purpose |

One does not replace another. A different model, provider or session does not make a review independent by itself.

Most routine work needs only self-verification and a decision. Use the others when the assignment, the risk or an existing requirement calls for them.

## Minimal review

```text
Objective satisfied:
Verification and evidence:
Findings:
Limitations:
Recommendation:
```

## Example

This review and its results are illustrative. No tests were run for it.

```text
Objective satisfied: Yes.
Verification: Relevant tests passed.
Findings: No material defects identified.
Limitations: Other platforms not tested.
Recommendation: Accept.
```

## Describe results accurately

These terms come from `AgentProtocol/PROTOCOL.md`, section “Connect evidence to claims”:

| Result | Meaning |
| --- | --- |
| Passed | The expected result was demonstrated |
| Failed | A mismatch was observed |
| Incomplete | Only part was covered |
| Inconclusive | The evidence does not settle the question |
| Blocked | A specific obstacle prevented the check |
| Unperformed | The check was not attempted |

Report a missing check as missing, never as passed.

## Optional detail

Use the parts that help someone understand or act on the review.

**Identity and scope**

```text
Assignment:
Candidate reviewed (version, saved copy or digest):
Reviewer, and relationship to the implementation:
Authorized review scope:
```

**Checks**

```text
Baseline confirmed:
Evidence examined:
Unverified claims:
Protected items unchanged:
```

| Acceptance criterion | Result | Evidence |
| --- | --- | --- |
| | | |

**Findings**

| Finding | Location | Evidence and consequence | Material or nonblocking | Suggested correction |
| --- | --- | --- | --- | --- |
| | | | | |

A **material** defect prevents the work from meeting its objective, criteria or requirements. A **nonblocking** observation is worth knowing but does not prevent acceptance. Finding nothing material is a valid result, so do not invent findings to fill the table.

**Outcome**

```text
Review outcome:
Recommended disposition (accept, correct, hold or reject):
Decision needed from:
Decision or disposition, by whom, rationale and conditions:
```

## After the review

A review ends with a recommendation. The person with authority decides what happens.

- A favorable review does not authorize adoption, integration or publication.
- A finding does not authorize a fix. The correction needs to fall within an existing assignment or a new one.
- An independent reviewer who is assigned to make the correction can no longer review it independently.
- After a correction, repeat the checks it could affect. Others can stand if the reason they still apply is recorded.
