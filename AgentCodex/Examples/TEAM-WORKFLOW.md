# Example: several agents, one owner

**ADOPTED — ILLUSTRATIVE EXAMPLE**

**This example is hypothetical.** The application, people, agents and results are invented, and nothing here was run. It shows one possible arrangement, not a required team structure.

## The situation

Daniel owns an application that stores customer appointments. A new version needs to convert saved appointments to a new format. A mistake could damage records that customers depend on, so he wants someone other than the implementer to check the work.

That risk is the reason for using more than one agent. A wording change on a settings page would not need this.

## Who does what

| Participant | Responsibility | Does not do |
| --- | --- | --- |
| Daniel, the owner | Sets the objective, authorizes work and makes the final decisions | |
| Planning agent | Drafts assignments and summarizes results for Daniel | Approve work |
| Implementing agent | Writes and checks the conversion | Review its own work as independent |
| Reviewing agent | Challenges the result using the evidence and the code | Change the code |

Daniel could write the assignments himself and leave out the planning agent. If he uses one, it has only the authority he gives it.

All coordination here is manual. Daniel passes the messages along, and no orchestration software is involved.

## 1. Direct the work

The planning agent drafts this assignment. Daniel changes one line, adding the backup condition, and approves it.

```text
Assignment: APPT-1, conversion of saved appointments
Authorized by: Daniel
Assigned to: Implementing agent
Objective: Existing appointments open correctly in the new version.
Scope: Conversion code and its tests. Use the sample data only.
Constraints: Never change the original file. Write to a new one, and keep a backup.
Acceptance criteria:
  1. Every sample appointment is present after conversion.
  2. Dates, times and notes are unchanged.
  3. If conversion fails, the original file is untouched.
Evidence: Test output and a before-and-after comparison.
Stop when: The candidate is ready for review. Do not merge or release.
```

This has more detail than a small fix would need. Each extra line deals with a real risk or tells the next participant something.

## 2. Implement and verify

The implementing agent confirms that it has the right version and sample data, then does the work. It checks each criterion, saves the evidence and finishes with a stable candidate before handing anything over.

## 3. Hand over a finished piece

```text
Assignment: APPT-1, ready for independent review
Candidate: Saved revision "appointments-conversion-1"
Completed: Conversion code and tests
Self-verification (illustrative): Criteria 1 and 2 passed on the sample data. Criterion 3 passed for a missing file and a full disk.
Not checked: Interruption partway through writing
Evidence: Test output and comparison, saved with the candidate
Known issues: None
Holds: No merge or release
Next: Independent review, authorized by Daniel. Review only; no code changes.
```

The reviewer gets the candidate, criteria and evidence without needing the whole conversation. If the project has mandatory policies, they are passed along in the form the project requires.

This is a completed piece of work moving to a different role. It is not an unfinished task changing hands. If work has to move partway through, the transfer needs authorization and a fuller checkpoint, as described in `AgentCodex/Templates/CHECKPOINT.md`.

## 4. Review independently

The reviewing agent is suitable because it did not write the code, had no part in the implementation decisions and can inspect the candidate directly. Using another model or provider might offer a different perspective, but would not make it independent. An agent that had helped write the conversion would not qualify under any model name.

It confirms that it has the right candidate, reads the code and checks the evidence against the criteria:

```text
Independent review of "appointments-conversion-1" (illustrative results)
Objective satisfied: Not yet.
Verification: Criteria 1 and 2 passed when the comparison was repeated. Criterion 3 failed.
Material finding: The original is renamed before the new file is complete. An interruption leaves no usable file under the expected name.
Nonblocking observation: One error message does not name the affected file.
Limitations: Only the sample data was used.
Recommendation: Correct criterion 3, then review the change again.
```

The implementer’s report said that interruption had not been checked. Being open about that gap told the reviewer where to look.

## 5. Decide on the findings

The reviewer does not fix the code, and the implementer does not start work just because a defect was reported. The planning agent summarizes the choices, and Daniel decides:

```text
Assignment: APPT-2, correction to APPT-1
Authorized by: Daniel
Assigned to: Implementing agent
Objective: An interruption never leaves the user without a usable original file.
Scope: The file replacement step and its tests. The error message may also be corrected. Use the sample data only.
Constraints, unchanged from APPT-1: Never change the original file. Write to a new one, and keep a backup.
Acceptance criteria, unchanged from APPT-1:
  1. Every sample appointment is present after conversion.
  2. Dates, times and notes are unchanged.
  3. If conversion fails, the original file is untouched.
Verification: Interrupt the conversion at each step. Repeat the checks this change could affect.
Holds: No merge or release.
Stop when: A new candidate is ready for review.
```

The implementing agent continues in its existing session. That is authorized, the context is still useful and nothing calls for a new one. In another situation, a new session might suit better.

## 6. Review the correction

The implementer produces “appointments-conversion-2”. The same reviewer can check it, because it still has not written any of the code. It concentrates on the correction and whatever that could affect. The date and note comparison is repeated because the writing step changed. The check of how dates are interpreted can stand because that code did not, and the reviewer records the reason.

It reports that all three criteria passed and that it found no material defects. It still lists the limitation that only sample data was used.

## 7. Accept, and keep other decisions separate

Daniel considers the result and the remaining limitation. He accepts the candidate and authorizes merging it. He does not authorize a release, because he first wants a trial on a copy of real data.

That trial would be a form of qualification: checking fitness for actual use against agreed criteria. It would need its own assignment and suitable protection for customer data. Until Daniel decides otherwise, the release stays on hold, whoever works on the project next.

## What made this work

- Each role existed for a reason, and the reviewer never became an implementer.
- Work changed hands after a complete, identifiable result.
- The failed check stayed visible until a new candidate passed it.
- One owner made the decisions, without an extra approval for every small step.

For work that does not need this, use `AgentCodex/Examples/SOLO-WORKFLOW.md`.
