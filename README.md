# coach

Is your AI frustrating you? Say no more. Your AI should know better. This tool will monitor your frustration and coach your AI into the most productive assistant you could wish for.  
Beware though! Sometimes it is you human who is at fault and you will be coached instead. And your AI will know all about it.  
Everything apart from this paragraph is AI-generated.  

## How it works

1. Hooks into Claude Code's `UserPromptSubmit` (async) and `SessionStart` (sync) events
2. Haiku classifies each prompt (frustration, correction, preference, neutral)
3. Flagged prompts get sent to Opus with conversation transcript context
4. Opus generates two things:
   - **For your AI** — rules written to `~/.claude/coach/rules.md`, automatically injected into Claude's context at session start
   - **For you** — personal coaching notes when the human is the one who could improve
5. Rules are applied automatically — no manual editing of CLAUDE.md needed

## Install

```bash
make install
```

This:
1. Builds the binary
2. Copies it to `~/.local/bin/`
3. Adds two hooks to `~/.claude/settings.json`:
   - `UserPromptSubmit` (async) — classifies and analyzes prompts in the background
   - `SessionStart` (sync) — injects learned rules into Claude's context
4. Creates `~/.claude/coach/` data directories

## Uninstall

```bash
make uninstall
```

## Usage

After installation, everything is automatic. Coach runs in the background on every prompt and injects learned rules when Claude starts a new session.

### Check status

```bash
coach status
```

```
coach status
------------
Mode:              frustration-immediate
Prompts logged:    142
Flagged:           23
Pending (batch):   5
Recommendations:   12
Coaching notes:    4
Categories:
  frustration:     8
  correction:      11
  preference:      4
```

### Review recommendations and coaching notes

```bash
coach review
```

Shows two sections:
- **For your AI** — rules that are automatically injected at session start, with evidence
- **For you** — personal coaching notes on patterns in your own behavior

### Process batch queue

```bash
coach batch
```

Processes all flagged-but-unprocessed prompts through Opus (only needed in `batch` or `frustration-immediate` modes).

### Reprocess failed prompts

```bash
coach reprocess
```

Re-classifies prompts that failed earlier (e.g. due to missing API key) and runs the full pipeline on any that get flagged.

## Configuration

Edit `~/.claude/coach/config.json`:

```json
{
  "api_key": "sk-ant-...",
  "mode": "frustration-immediate",
  "classifier_model": "claude-haiku-4-5",
  "analyzer_model": "claude-opus-4-6",
  "max_transcript_messages": 20,
  "max_recommendations_context": 50,
  "min_confidence": 0.7
}
```

### Modes

| Mode | Behavior |
|---|---|
| `immediate` | Opus runs on every flagged prompt immediately |
| `batch` | All flagged prompts queued, processed via `coach batch` |
| `frustration-immediate` | Opus runs immediately on frustration only; corrections/preferences queued for batch |

`frustration-immediate` is the default — frustrations are high-signal and time-sensitive, while corrections and preferences benefit from batching.

## Requirements

- Go 1.24+
- Anthropic API key — set `api_key` in `~/.claude/coach/config.json` (or export `ANTHROPIC_API_KEY`)

Coach runs as a hook subprocess which doesn't inherit Claude Code's OAuth session, so it needs its own API key. Create one at [console.anthropic.com/settings/keys](https://console.anthropic.com/settings/keys).

## Data

```
~/.claude/coach/
  config.json              # mode, model overrides, thresholds
  rules.md                 # auto-generated, injected at session start
  data/
    prompts.jsonl          # every prompt logged
    recommendations.jsonl  # Opus recommendations (for the AI)
    coaching.jsonl         # Opus coaching notes (for the human)
    errors.log             # errors (never shown to user)
```
