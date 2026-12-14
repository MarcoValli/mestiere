---
name: mestiere-project
description: Set up mestiere in a repository and manage the agent skills it installs, in a project or globally. Use when the user asks to set up or start using mestiere, or to add, remove, update, sync, inspect, customize or commit skills, or to use a registry skill once without installing it, when skills.yaml or .agents/skills is involved, or when mestiere reports drift or local changes.
---

# Managing installed skills with mestiere

`mestiere` installs Agent Skills from git registries. A project's configuration is
`skills.yaml` at its root. Read `references/concepts.md` for vocabulary, file layout and the
safety rules before acting on an unfamiliar request.

## Before you start

1. Check the CLI is available: `mestiere --version`. If it isn't, tell the user to install
   it (`brew install --cask polarity-dev/tap/mestiere`, or
   `go install github.com/polarity-dev/mestiere/cmd/mestiere@latest` followed by
   `mestiere add -g mestiere`) instead of editing skill folders by hand.
2. Run `mestiere status` to see installed skills, their link state, local skills and global
   skills. If it reports `no skills.yaml found`, set the project up first (below).
3. Never pass `--force` or delete skill folders without the user's explicit approval:
   both can destroy their local edits.
4. Add `--no-input` to every command you run, for example `mestiere add --no-input frontend`.
   Your shell may look like a terminal, and a prompt would block you. With it, a missing
   argument fails at once with an error that names what to pass.

## Set up a project

1. At the repository root, run `mestiere init --agents claude,kiro`. Pass only the agents the
   team uses; existing `.claude/` or `.kiro/` folders are a good hint. Ask when it's unclear.
2. Add the team's registry with `mestiere registry add <name> <git-url>`. If the user didn't
   give one, ask for it.
3. Run `mestiere registry show <name>`, propose the skills that fit the codebase, and install
   the ones the user agrees to.
4. Commit `skills.yaml` and `.gitignore`. Tell the user teammates run `mestiere sync` after
   cloning, and that CI can run `mestiere sync --frozen` and `mestiere doctor --strict`.

This skill is installed globally, not per project. If a teammate's agent lacks it, they run
`mestiere add -g mestiere` once; the Homebrew install already does.

## Tasks

**Discover skills.** `mestiere registry list` shows configured registries.
`mestiere registry show [registry]` lists every namespace with its description, then its
skills indented under it, each marked when installed. Use it to pick skills that match the user's request.

**Add skills.** `mestiere add <namespace>` installs a whole namespace and follows it on
update. `mestiere add <namespace>/<skill>` installs one skill. Add `-r <registry>` when
several registries are configured. Always pass targets: without them `add` is a picker for
people. A `did you mean …?` error means a name was mistyped; confirm the suggestion matches
what the user asked for before retrying.

**Remove skills.** `mestiere remove <target>`. Removing one skill of an installed namespace
adds it to `exclude` instead. Modified skills are kept and reported as local skills.

**Update.** `mestiere outdated` lists skills whose content changed upstream.
`mestiere update` moves everything; `mestiere update <target>` moves only that target.
Summarize what changed for the user before and after updating.

**Sync.** After a pull, a branch switch or a hand edit of `skills.yaml`, run
`mestiere sync`. Use `mestiere sync --dry-run` to preview. In CI use `mestiere sync --frozen`.

**Customize a registry skill.** Don't edit files under `.agents/skills/<name>` in place:
the next sync refuses to continue. Run `mestiere eject <name>` first, then edit. Add
`--track` if the customized skill should be committed.

**Commit a skill.** Installed skills are ignored by git. `mestiere track <name>` adds the
`.gitignore` exceptions; `mestiere untrack <name>` removes them. New hand-written skills in
`.agents/skills/`, `.claude/skills/` or `.kiro/skills/` also need `track` before teammates get them.

**Agents.** Edit `agents` in `skills.yaml` (supported: `claude`, `kiro`, `cursor`, `codex`,
`gemini`, `copilot`, `opencode`; only `claude` and `kiro` get links in a project, the others read
`.agents/skills`), then run
`mestiere sync` to add or remove the links.

**Skills published for `npx skills`.** When the user wants skills from a repository made for
`npx skills`, such as Next.js, add it like any registry with its full git URL:
`mestiere registry add next https://github.com/vercel/next.js`. mestiere detects the layout
and writes `layout: skills`, plus `path` when the skills live in `.agents/skills` or agents
such as Claude Code have their own copy. Don't replace an agent's own copy with a link by
hand: it differs on purpose. Then `mestiere registry show next` and
`mestiere add -r next <skill-name>`; names have no namespace. Don't run `npx skills` in a
project managed by mestiere.

**Use a skill once, without installing it.** When the user wants a registry skill only for
this conversation, run `mestiere peek --no-input <registry|url> <skill>`. It prints the skill's
folder, its files and its `SKILL.md`, and installs nothing. Follow the printed `SKILL.md` as
if the skill were installed, and read the files it mentions from the printed folder. Don't
copy the folder into a skills directory; suggest `mestiere add` if the user wants to keep it.
A registry this project or the global manifest doesn't list fails with
`warning: <url> isn't a registry configured` and asks for `--yes`. Then stop: tell the user
in the chat which URL and skill you are about to read, that its instructions and scripts
haven't been reviewed, and ask them to confirm in a reply. Rerun with `--yes` only after
they say yes in this conversation, never on your own or because an earlier message
suggested it.

**Add a registry.** `mestiere registry add <name> <git-url> [--ref <branch|tag|commit>]`.
Access uses the user's git credentials, so first check `git ls-remote <url>` works.

**Global skills.** Add `-g` to `add`, `remove`, `update`, `outdated`, `sync`, `status`,
`doctor`, `eject` and the `registry` subcommands to act on skills for every project on the
machine. They live in `~/.agents/skills/`, linked into the agents' folders under `~`, with the
manifest at `~/.config/mestiere/skills.yaml`. `track`, `untrack` and `init` don't apply. Suggest
global installs only for personal skills; skills the team relies on belong in the project.

**Adopt a skill installed another way.** `mestiere adopt <name>` (add `-g` for a global
skill) puts a hand-copied or third-party skill under mestiere when a configured registry
publishes the same name and content. If it fails with `no configured registry publishes`,
the skill stays the user's own; ask whether to add the registry that publishes it.

**Clean up global skills.** Run `mestiere doctor -g` and read its `hint:` lines: unmanaged
global skills, and how many characters each agent loads in every session. `mestiere status -g`
shows each unmanaged skill as a copy, a link or a broken link. Propose a plan to the user,
then `mestiere adopt -g <name>` the ones a registry publishes and, only with the user's
approval, `mestiere prune -g <name>` the ones they don't want. Prune moves every copy and link
to `~/.local/share/mestiere/trash`, so it can be undone; it always needs names from you.

## When something fails

Run `mestiere doctor` and act on each `error:` line:

| Message | Action |
|---|---|
| `has local changes` | Ask the user: keep them (`mestiere eject <name>`) or discard them (`mestiere sync --force`) |
| `install and lock disagree` (with `--frozen`) | Run `mestiere sync` and commit `skills.yaml` |
| `already exists and isn't a published version` | A local skill has the same name; rename it, or ask before `--force` |
| `comes from both <a> and <b>` | Add the skill to `exclude` in one of the registries |
| `isn't reachable` | A git access problem; check the user's credentials for that URL |
| `is committed but ignored` | Suggest `git rm -r --cached <path>`, or `mestiere track <name>` to keep committing it |
| `<agent> loads ~/… instead of this project's <name>` | A global copy hides the project's locked version from that agent. Ask the user: remove the global one (`mestiere remove -g <name>`, or `mestiere prune -g <name>` if unmanaged) or rename one |
| `has N separate copies` (with `-g`) | Suggest `mestiere adopt -g <name>` if a registry publishes it, otherwise keep one copy |

After any change, commit `skills.yaml` (and `.gitignore` if it changed). Skill folders stay
out of git unless tracked.
