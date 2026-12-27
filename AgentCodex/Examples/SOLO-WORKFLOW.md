# Example: one person, one agent

**ADOPTED — ILLUSTRATIVE EXAMPLE**

**This example is hypothetical.** The application, people and results are invented, and nothing here was run. It shows one way to work, not a required sequence.

## The situation

Maya maintains a small note-taking application. When she exports a note whose title contains a slash, such as “Plans 3/4”, the export fails. She wants it fixed and has one coding agent to help.

## 1. Maya decides what she wants

She wants the export to work for any title. She does not want existing file names to change, because other people’s scripts rely on them.

That second point would be easy to forget, and the agent could not have guessed it.

## 2. She gives the assignment

She uses the minimal form from `AgentCodex/Templates/ASSIGNMENT.md`:

```text
Objective: Notes with a slash in the title can be exported.
Scope: The export file-name code and its tests.
Constraints: Titles that already export must keep the same file names.
Verification: Show the failure, fix it, then run the export tests.
Deliverable: The changed code and a short summary. Do not commit.
```

## 3. The agent checks its starting point

The agent finds the export code and notices an unfinished change in an unrelated settings file. It replies:

> I can reproduce the failure with “Plans 3/4”. There is also an uncommitted change in the settings screen. I will leave that alone. I plan to replace the slash with a hyphen in the file name only. The note’s title will not change.

Maya has nothing to correct, so the agent continues. The assignment already covers this work, so it does not need another approval.

## 4. The agent makes the change

While working, it notices that very long titles might also cause trouble. That is outside the assignment, so it writes the idea down and does not fix it.

## 5. The agent checks the result

It exports “Plans 3/4” again, compares the file names of several ordinary titles before and after, and runs the export tests.

## 6. The agent reports

It uses the minimal form from `AgentCodex/Templates/REVIEW.md` and says whose check this is:

```text
Self-verification by the implementing agent (illustrative results)
Objective satisfied: Partially. "Plans 3/4" now exports as "Plans 3-4", but matching file names are not handled yet.
Verification: Failure reproduced before the change and gone after it. Export tests passed. Five ordinary titles kept their file names.
Findings: Two notes titled "Plans 3/4" and "Plans 3-4" would now get the same file name.
Limitations: Very long titles were not examined.
Recommendation: Decide how to handle matching names before accepting.
```

The agent could have reported a simple success. Mentioning the matching names gives Maya a real choice.

## 7. Maya decides

She does not want one note to overwrite another, so she replies:

> Good catch. If the file name is already taken, add a number to the end. Same scope and limits. Test that case and repeat the earlier checks.

The agent makes the correction and reports again. Maya looks at the change, tries an export herself and accepts it. She then commits it. The question about long titles goes on her list for another day.

## If the work is interrupted

Suppose the session had ended while the agent was adding the number. A short checkpoint, based on `AgentCodex/Templates/CHECKPOINT.md`, would be enough:

```text
Objective: Export notes with a slash in the title, without overwriting files.
Completed: Slash replaced; earlier checks passed on that version.
Remaining: Add a number when the name is taken; test it; repeat the earlier checks.
Evidence: Test output is in this conversation.
Resume from: The file-name function. The edit may be half finished, so inspect it first.
```

When work resumes, the agent looks at the actual file before continuing. It can use the same session if that is still available and suitable.

## Does this need a second reviewer?

Not here. The change is small, easy to undo and simple for Maya to check herself.

An independent review would make more sense if the change could destroy data, affect security or reach many users, or if a requirement called for one. The implementing agent could not fill that role, even in a new session. `AgentCodex/Examples/TEAM-WORKFLOW.md` shows how it can work.

## What made this work

- One sentence about existing file names prevented a likely mistake.
- The agent reported a problem it could have kept quiet about.
- Extra ideas were saved without expanding the task.
- Maya made the decisions, and the records stayed short.
