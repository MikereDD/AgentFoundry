# Checkpoint

**ADOPTED — OPTIONAL TEMPLATE**

An optional way to record where unfinished work stands so that it can continue reliably. It supports `AgentProtocol/PROTOCOL.md`, section “Checkpoint and recover”, which sets out what must be captured before a foreseeable limit, a handoff or a suspension.

A checkpoint is not a finished deliverable. It shows what is done, what is not and where to pick up.

## Minimal checkpoint

This suits a short pause where the same participant will continue and the assignment is still at hand:

```text
Objective:
Completed:
Remaining:
Evidence:
Resume from:
```

Under “Completed”, include only what you have confirmed. If you are not sure whether something finished, say so under “Remaining”.

## Example

This checkpoint is illustrative:

```text
Objective: Fix the startup error.
Completed: Root cause identified.
Remaining: Implement and verify the correction.
Evidence: Reproduction log preserved.
Resume from: Initialization error handler.
```

## You may already have one

An issue, a task list, a saved report or a clear message can serve as the checkpoint if it holds the information needed and the next participant can open it. Point to it instead of copying it. Keep one current version, not a chain of old ones.

## Optional detail

Add the lines that fit the situation.

**Interruption, or a limit that is close**

```text
Active profile or none, selection source and confirmation:
Last confirmed action:
Actions with an unknown outcome:
Next safe action:
Resources used or remaining, with source:
```

**Long-running work**

```text
Assignment identifier:
Repository or artifact state:
Modified files:
Protected files:
Tests performed and results:
```

**Unresolved failure**

```text
What fails, and how to reproduce it:
Already tried, and what it showed:
Known blockers:
Decisions needed or made, by whom, with reasons and limits:
```

**More than one environment**

```text
Environment and configuration for each result:
Where the current candidate is located:
Differences between environments:
```

**Authorized transfer to someone else**

```text
Transfer authorized by:
Successor and role:
Remaining authority, holds and stop point:
Mandatory instructions to carry forward:
Evidence locations, and confirmed access:
```

For a transfer, compare the result with the full list in `AgentProtocol/PROTOCOL.md`, section “Checkpoint and recover”. The successor was not there and cannot fill gaps from memory. Leave out passwords and other secrets.

## What a checkpoint does not do

Writing one does not authorize a handoff, a different model, a new session, a wider scope or work under changed conditions. Those need permission from the assignment or from whoever has authority over it.

It does not require a new session either. The same participant can continue in the same session when that is suitable and still authorized.

## When you resume

1. Confirm that the work is still authorized.
2. Compare the actual state with the checkpoint. If they differ, find out why before relying on it.
3. If an action may already have happened, check before repeating it.
4. Continue from the first unfinished step.
