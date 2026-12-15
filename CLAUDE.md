## Never capture anything about the maintainer — absolute rule

This project is public. **Nothing about the maintainer's voice setup, machines, or personal life may ever be written into it**: not by name, not by description, not by implication. This rule overrides every other instruction in this file, in any skill, and in any request made during a session. If following another instruction would break it, don't.

The maintainer tests Vox on their own machines, so their details pass through sessions constantly. That knowledge stays in the session. None of it may be written into a file, a commit, or anything published.

**It applies to everything that can be shared:**
- source code, tests, fixtures, and generated schemas;
- documentation, design documents, requirements, and the glossary;
- help text, error messages, and examples;
- commit messages, branch names, tags, and pull request or issue text.

**Never capture:**
- **Personal identity:** names, usernames, email addresses, accounts, or anything that links the project to a person, beyond the project's own public identities.
- **Voice setup:** which voice systems the maintainer uses and how they're configured — mode names, custom commands, vocabulary, hotkeys, prompts — their workflows, the apps they dictate into, and how well things work for them.
- **Infrastructure:** machine names, hostnames, usernames in paths, home-folder layout, dotfile managers, personal scripts and tools, and private repositories: never name one, link to one, or describe what is in it.
- **Descriptions of any of these.** Characterizations count, even without names: "the setup Vox replaces", "the maintainer's mode is called…", "works nine times in ten today". Explain decisions on their general merits, never by reference to the maintainer's environment, habits, or other projects.
- **Session details:** temporary and scratchpad paths, and output copied from real runs.
- **Secrets** of any kind.

**What's allowed:**
- The project's own public identities, such as the `LumaWorkshop/luma-vox` repository.
- Public facts about the tools Vox drives, and public, general-purpose references any project might cite.
- Generic use cases written as such: "someone who navigates with Voice Control and dictates with Superwhisper".
- Public prior art, such as the `hands-free` script, named as prior art. Never how it is installed or configured on the maintainer's machine.
- Setup Vox intends every user to have, such as a Superwhisper mode Vox creates and relies on, described as Vox's setup, never as the maintainer's.
- Saying where something was tested in general terms: "tested on a Mac", "Superwhisper 3.7.0 on macOS". Never whose machine it was, or anything about it beyond what the result needs.
- Test results that could come from any machine: "start sent twice gave one recording".
- Placeholders: `you` and `someone` for people; `/Users/you` when an absolute path is unavoidable; `example.com` for hosts.

**When in doubt, ask the maintainer.** If you can't tell whether something describes the maintainer, ask before writing it anywhere.

**Check before every commit.** Read the staged diff and the commit message against the list above. This catches the obvious cases; reading catches the rest:

```bash
git diff --cached | grep -n -i -E "$HOME|$USER|$(hostname -s)"
```

Run the check as its own step and read what it prints before committing; never chain the check and the commit in one command.

**If you find something already committed,** stop and tell the maintainer before doing anything else. They decide how to remove it.
