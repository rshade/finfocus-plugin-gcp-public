# Gemini Context for finfocus-plugin-gcp-public

Read [AGENTS.md](./AGENTS.md) first. It has the commands, the rules, and the pointers that apply to
every coding agent here. [CLAUDE.md](./CLAUDE.md) has the detail.

Only this differs for Gemini CLI:

- The OpenSpec commands are in `.gemini/commands/opsx/` and run as `/opsx:propose`, `/opsx:apply`,
  `/opsx:verify`, and `/opsx:archive`. The skills behind them are in `.gemini/skills/`.
- To work a roadmap issue, read and follow `.claude/commands/pick-issue.md`. There is no Gemini
  command for it.
- The FinFocus plugin skills are in `.agents/skills/finfocus-plugin-dev/` and
  `.agents/skills/finfocus-plugin-upgrade/`. Read `SKILL.md` there before you change pricing code
  or move to a newer `finfocus-spec`.
