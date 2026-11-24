# AGENTS.md

This file is for AI coding assistants (Claude, Cursor, ChatGPT, or anything else) working in this
repository. It is a short, agent-focused companion to the human-facing docs below — read those for
anything not covered here, rather than guessing:

- [`CONTRIBUTING.md`](CONTRIBUTING.md) — patch, merge request, and review process
- [`SECURITY.md`](SECURITY.md) — how to report security issues (never as a public GitLab issue)
- [`README.md`](README.md) — what Stork is and how it's laid out

## Project at a glance

Stork is an ISC monitoring platform for Kea DHCP, BIND 9, and PowerDNS. The backend (server + agent) is
Go, the UI is Angular/TypeScript, storage is PostgreSQL, and the whole build is orchestrated by
`rake` (`Rakefile` + `rakelib/`). See `README.md` for the full picture.

The project contains some auto-generated files. They include a "DO NOT EDIT" comment on their first line. Never modify them.  

## Issue and MR shorthand

In commit messages and comments, Stork developers refer to GitLab issues and merge
requests with these short forms:

- `#1234` — Stork issue (work item) 1234:
  `https://gitlab.isc.org/isc-projects/stork/-/work_items/1234`
- `!1234` — Stork merge request 1234:
  `https://gitlab.isc.org/isc-projects/stork/-/merge_requests/1234`

Both are on the `isc-projects/stork` project at `gitlab.isc.org`. Use the `glab` CLI or the
GitLab API against that project to fetch details.

If you push commits, your commit message must start with [#<item-id>], have up to 50 characters, and cannot end with a dot.

## Build & test quick reference

Run `rake -T` for the full task list. The ones you'll need most often:

- `rake build` - build all components
- `rake build:server` - build the server only
- `rake build:agent` - build the agent only
- `rake build:tool` - build the tool only
- `rake unittest:backend` — Go backend unit + coverage tests
- `rake unittest:ui` — Angular UI unit tests
- `rake unittest:storybook` - Storybook for UI changes
- `rake lint:backend` — backend lint
- `rake lint:ui` — frontend lint

Every non-trivial change needs tests (backend Go tests and/or UI tests, depending on scope) —
see "Running Unit-Tests" in `CONTRIBUTING.md` for why Stork treats this as a hard rule, not a
suggestion.

## Before filing a bug report

Stork gets a growing number of bug reports generated or drafted by LLMs, and a disproportionate
number turn out to be duplicates of existing issues. Before opening a new one:

1. Please follow `SECURITY.md` for reporting security issues.
2. Search both open and closed issues at
   `https://gitlab.isc.org/isc-projects/stork/-/issues/?sort=created_date&state=all&search=<keywords>`
   using the error message, affected component, or symptom as keywords.
3. Check [`ChangeLog.md`](ChangeLog.md) — the bug may already be fixed in a newer release than the
   one being used.
4. If you are an agent filing a report on a user's behalf, actually run the search yourself first
   and list in the report which existing issue numbers you checked and ruled out, not just that you
   "checked for duplicates."

Use the existing GitLab issue template fields; don't skip the "Environment" section.

## Before opening a merge request

Follow the MR workflow in `CONTRIBUTING.md` ("Submitting a Merge Request"). A few things worth
restating for AI-assisted contributions in particular:

- For anything beyond a trivial fix, it's best to discuss the approach in an issue or on the
  stork-dev mailing list before writing code — it avoids large surprise diffs that are costly to
  review and easy to get wrong in ways that are hard to unwind.
- Please keep MRs small and scoped to one issue or fix. A large, multi-concern diff is much harder
  to review than several focused ones, even if it took less of your time to produce.
- If an AI tool generated a substantial part of the diff, say so in the MR description. This isn't
  about discouraging AI-assisted work — it's about giving reviewers the right context to calibrate
  their review.
- You, the human submitter, should be able to explain and have tested every part of what you
  submit. An agent can draft a patch, but it shouldn't be the one deciding the patch is ready and
  submitting it unsupervised.

## Changelog

Add an entry for **bug fixes** and **user-visible changes**. Create a new Markdown file in `changelog_unreleased/` named after the current branch (e.g. `1234-fix-login.md`). Validate it with `rake lint:changelog`.

Format:
  - **Line 1**: `[<category>] ! <author>`
    - Category: `bug`, `func`, `ui`, `doc`, `sec`, `build`, or `perf`.
    - `!` marks a breaking change; omit it otherwise.
    - Author: local part of `git config user.email` (before `@`).
  - **Line 2**: blank.
  - **Lines 3+**: short, comprehensive description, indented 4 spaces, **wrapped at 72 characters**.
  - **Last line**: `    (Gitlab #<ticket>)`, ticket number from the branch name.

## Growing internal skills

Repeated multi-step tasks (triaging an issue, cutting a release, running integration tests, doing
a review) are worth writing down once instead of re-deriving them in every session. Shared,
tool-agnostic skills for these live in [`.agents/`](.agents/) at the repo root, one directory per
skill with a `SKILL.md` inside (see its `README.md` for the format). Tool-specific mechanisms
(e.g. Claude Code's `.claude/skills/`) can point into that shared directory rather than
duplicating it.

If you (human or agent) find yourself doing the same non-trivial task a second time, consider
adding a skill for it instead of just completing the task.

## Keeping this file useful

This file is deliberately short. If backend- or frontend-specific agent guidance accumulates,
prefer a nested `AGENTS.md` in that subdirectory over growing this one indefinitely.
