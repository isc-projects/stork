# Agent skills

Tool-agnostic runbooks for multi-step tasks that come up repeatedly in Stork development
(triaging an issue, cutting a release, running integration tests, doing a review, etc.). These
are plain markdown so any AI coding assistant can read them, independent of whatever
skill/rule mechanism a particular tool uses.

Add one whenever a non-trivial task gets done a second time, instead of leaving the steps to be
re-derived from memory or chat history.

## Format

Each skill gets its own directory, named after the skill, containing a `SKILL.md`:

```
.agents/
  triage-issue/
    SKILL.md
  cut-release/
    SKILL.md
    checklist.sh
```

A separate directory per skill (rather than one flat `<task>.md` file) leaves room for a skill to
bring its own helper scripts or other auxiliary files alongside `SKILL.md`, the way BIND 9 does it.

Keep `SKILL.md` itself short:

- What the task is and when to use it
- The concrete steps, including exact commands
- Links back to the relevant source (CONTRIBUTING.md section, a GitLab issue, a wiki page) instead
  of re-explaining things that live there already

Tool-specific skill mechanisms (e.g. Claude Code's `.claude/skills/`) should point into this
directory rather than duplicating its content.
