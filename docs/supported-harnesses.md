# Supported skill roots

`skill-pruner` recursively scans configured roots for directories containing a
recognized skill marker. Once a skill marker is found, nested files remain part
of that skill. Missing roots are ignored.

## Officially documented global roots

| Harness | Default root | Documentation |
|---|---|---|
| Codex | `~/.agents/skills` | [Codex customization](https://developers.openai.com/codex/concepts/customization) documents `$HOME/.agents/skills` for global skills. |
| Claude Code | `~/.claude/skills` | [Claude Code skills](https://code.claude.com/docs/en/skills) documents `~/.claude/skills/<skill-name>/SKILL.md`. |
| OpenCode | `~/.config/opencode/skills` | [OpenCode skills](https://dev.opencode.ai/docs/skills) documents this root and compatibility with `~/.claude/skills` and `~/.agents/skills`. |
| Grok | `~/.grok/skills` | [Grok skills](https://docs.x.ai/build/features/skills-plugins-marketplaces) documents this root and compatibility with `~/.agents/skills`. |
| Gemini CLI | `~/.gemini/skills` | [Gemini CLI skills](https://geminicli.com/docs/cli/creating-skills/) documents this root and the `~/.agents/skills` alias. |
| GitHub Copilot CLI | `~/.copilot/skills` | [Copilot CLI skills](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference) documents this root and the `~/.agents/skills` alternative. |
| Shared standard | `~/.agents/skills` | Supported by Codex, OpenCode, Grok, Gemini CLI, and Copilot CLI. |

## Compatibility roots

`~/.hermes/skills`, `~/.config/hermes/skills`, and `~/.aider/skills` remain in
the defaults for existing users of the original tool. They are not represented
as current vendor-documented paths in the table above. Configure any other
layout explicitly with `--root harness:path` or JSON config.
