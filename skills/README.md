# Skills

Agent skills for working with Vox. Each is named `vox-<area>-<action>`, or
`vox-<action>` when it covers all of Vox, and lives in its own folder
(ADR-0032).

- [vox-walkthrough](vox-walkthrough/SKILL.md) — learn Vox step by step, from
  setup to switching by voice, checking each step works.
- [vox-trigger-tune](vox-trigger-tune/SKILL.md) — help tune the trigger word:
  a phrase typed into dictated text, words trimmed by mistake, or a phrase
  Voice Control didn't run.

Claude Code finds skills in `.claude/skills/`. To use these, link each one
there from the repository's root:

```bash
mkdir -p .claude/skills
for s in vox-walkthrough vox-trigger-tune; do
  ln -s "../../skills/$s" ".claude/skills/$s"
done
```

## For maintainers

Skills for working on Vox itself, in `maintainer/`. They aren't for everyday
use, so link them only if you maintain Vox.

- [vox-test-run](maintainer/vox-test-run/SKILL.md) — test that everything
  still works after a new macOS, Superwhisper or Vox version, or before a
  release, and record the result.

```bash
ln -s ../../skills/maintainer/vox-test-run .claude/skills/vox-test-run
```
