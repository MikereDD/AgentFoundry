## Handoff Addendum — Git Commit Attribution Policy

**Policy ID:** GIT-ATTRIBUTION-001  
**Version:** 1.0  
**Enforcement:** Mandatory

### 1. Purpose

Maintain a clean, professional, project-focused Git history without artificial intelligence attribution, model identification, or automated agent signatures.

This policy applies to all LLMs, coding assistants, autonomous agents, delegated agents, and automated development workflows participating in this project.

### 2. Prohibited Git Attribution

Agents MUST NOT insert their own identity, provider, model name, branding, or attribution into:

- Git commit subjects or bodies.
- Git author or committer identities.
- `Co-authored-by` trailers.
- `Signed-off-by` trailers identifying an AI agent.
- Custom AI attribution trailers.
- Git tag annotations.
- Automatically generated commit signatures identifying an AI agent.

Prohibited examples include, but are not limited to:

```text
Co-authored-by: Claude <...>
Co-authored-by: ChatGPT <...>
Co-authored-by: Gemini <...>
Generated-by: OpenAI
Assisted-by: Anthropic
Implemented-by: AI Agent
🤖 Generated with Claude Code
```

This prohibition applies equally to current and future AI providers, models, and development tools.

### 3. Git Identity Preservation

Agents MUST:

- Respect the repository's existing authorized Git identity.
- Preserve legitimate human contributor attribution.
- Preserve existing cryptographic signing requirements.
- Avoid modifying local or global Git identity settings without explicit authorization.
- Stop and request maintainer guidance if an authorized Git identity is unavailable.
- Never fabricate contributor identities or attestations.

### 4. Permitted AI Documentation

AI participation, technical contributions, model information, and execution details MAY be documented in dedicated Markdown files, including:

```text
NOTES.md
AGENT_NOTES.md
DEVELOPMENT_NOTES.md
CONTRIBUTION_LOG.md
HANDOFF.md
```

Agents may also use existing project-designated documentation directories.

Permitted documentation includes:

- Agent, provider, and model identification.
- Implementation contributions.
- Technical decisions and rationale.
- Testing and validation results.
- Known limitations and unresolved issues.
- Development session summaries.
- Independent review and qualification results.
- Handoff and continuation instructions.

Use existing documentation conventions where available. Do not create redundant documentation unnecessarily.

### 5. Commit Message Standard

Commit messages MUST describe the actual project changes rather than the identity of the agent performing them.

Acceptable examples:

```text
fix: correct keyboard routing in library tree
feat: add configurable encoding presets
test: expand queue recovery coverage
docs: update release qualification evidence
refactor: consolidate application update services
```

Follow the repository's established commit conventions.

### 6. Mandatory Pre-Commit Verification

Before creating a commit, the executing agent MUST:

1. Verify the effective Git author and committer identities.
2. Review the complete proposed commit message.
3. Ensure no unauthorized AI attribution or signatures are present.
4. Ensure required human attribution and signing requirements remain intact.
5. Check whether development tooling automatically injects AI attribution.
6. Disable or avoid unauthorized attribution mechanisms where permitted.

After creating a commit, inspect its final message, author, committer, and trailers.

If unauthorized attribution is detected, stop before pushing and report the violation to the maintainer. Do not rewrite existing history without authorization.

### 7. Delegation and Handoff Inheritance

This policy MUST be inherited by every downstream agent, subagent, reviewer, and delegated development session.

Include this addendum in subsequent handoffs without weakening or omitting its requirements.

Changing models, providers, execution environments, or development tools does not invalidate this policy.

### 8. Exceptions and Enforcement

Exceptions require explicit maintainer authorization or an applicable mandatory disclosure requirement.

Agents MUST NOT silently bypass this policy or assume that tool-generated attribution is exempt.

If tooling prevents compliance, report the limitation and stop before creating or publishing the affected commit.

### Governing Principle

**Git history documents the evolution of the software. Dedicated project documentation records the agents and processes that contributed to its development.**
