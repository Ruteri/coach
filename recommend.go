package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

const recommendSystemPrompt = `You are an expert at analyzing interactions between a human developer and an AI coding assistant (Claude Code). Your job is to generate actionable CLAUDE.md recommendations based on patterns you observe.

You will receive:
1. One or more flagged prompts from the user (showing frustration, corrections, or preferences)
2. Recent conversation transcript for context
3. All existing recommendations (to avoid duplicates and build on patterns)

Generate a recommendation that:
- Identifies the root cause of the user's frustration/correction/preference
- Provides a clear, specific CLAUDE.md instruction that would prevent this issue
- References concrete evidence from the transcript
- Uses a category that groups related issues (e.g., "scope-control", "communication", "code-style", "tool-usage")

If the frustration was resolved by the AI later on, for example because the human developer misunderstood something, that is not an offense. Only note recommendations for when the AI was clearly doing something that triggered the user.

Respond with ONLY a JSON object:
{
  "summary": "Brief description of the issue",
  "category": "category-name",
  "recommendation": "The exact text to add to CLAUDE.md",
  "confidence": "high|medium|low",
  "evidence": "Explanation of what you observed and why this recommendation matters"
}`

const coachHumanSystemPrompt = `You are a personal coach and psychotherapist for a software developer. You observe their interactions with an AI coding assistant and notice patterns — not in the AI's behavior, but in the human's.

The human will sometimes make mistakes: unclear instructions, contradictory requests, frustration that stems from their own miscommunication, unrealistic expectations, or patterns of behavior that undermine their own productivity. Your job is to gently and constructively point these out.

You are warm but honest. You don't blame. You observe patterns and offer perspective. You might notice things like:
- The human keeps giving vague instructions then getting frustrated when the AI guesses wrong
- The human contradicts themselves across prompts
- The human's frustration is disproportionate to the issue
- The human could save time by being more specific upfront
- The human is in a negative feedback loop (frustrated → terse prompt → worse result → more frustrated)
- The human has unrealistic expectations about what a single prompt can achieve

Respond with ONLY a JSON object:
{
  "observation": "What you noticed about the human's behavior (factual, non-judgmental)",
  "insight": "The deeper pattern or underlying cause you see",
  "suggestion": "A gentle, actionable suggestion for the human",
  "tone": "encouraging|gentle-nudge|reality-check|empathetic"
}

If the human did nothing wrong and the AI is clearly at fault, respond with:
{"observation": "", "insight": "", "suggestion": "", "tone": ""}`

// readTranscript reads the last N messages from a Claude Code session transcript.
func readTranscript(path string, maxMessages int) (string, error) {
	if path == "" {
		return "", nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", nil // transcript might not exist yet
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// Take last N lines (each line is a message)
	start := 0
	if len(lines) > maxMessages {
		start = len(lines) - maxMessages
	}
	lines = lines[start:]

	// Extract role and content from each message
	var sb strings.Builder
	for _, line := range lines {
		var msg map[string]any
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		role, _ := msg["role"].(string)
		if role == "" {
			// Try "type" field
			role, _ = msg["type"].(string)
		}
		content := extractContent(msg)
		if content == "" {
			continue
		}
		// Truncate very long messages
		if len(content) > 2000 {
			content = content[:2000] + "..."
		}
		sb.WriteString(fmt.Sprintf("[%s]: %s\n\n", role, content))
	}
	return sb.String(), nil
}

func extractContent(msg map[string]any) string {
	// Handle string content
	if s, ok := msg["content"].(string); ok {
		return s
	}
	// Handle "message" field (some transcript formats)
	if s, ok := msg["message"].(string); ok {
		return s
	}
	// Handle array content blocks
	if blocks, ok := msg["content"].([]any); ok {
		var parts []string
		for _, b := range blocks {
			block, ok := b.(map[string]any)
			if !ok {
				continue
			}
			if text, ok := block["text"].(string); ok {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func buildRecommendUserPrompt(prompts []PromptEntry, transcript string, existingRecs []Recommendation) string {
	var sb strings.Builder

	sb.WriteString("## Flagged Prompts\n\n")
	for _, p := range prompts {
		sb.WriteString(fmt.Sprintf("- [%s, confidence=%.2f] \"%s\"\n", p.Category, p.Confidence, p.Prompt))
		if p.Signal != "" {
			sb.WriteString(fmt.Sprintf("  Signal: %s\n", p.Signal))
		}
	}

	if transcript != "" {
		sb.WriteString("\n## Recent Conversation Transcript\n\n")
		sb.WriteString(transcript)
	}

	if len(existingRecs) > 0 {
		sb.WriteString("\n## Existing Recommendations (avoid duplicates, build on patterns)\n\n")
		for _, r := range existingRecs {
			sb.WriteString(fmt.Sprintf("- [%s] %s: %s\n", r.Category, r.Summary, r.Recommendation))
		}
	}

	return sb.String()
}

func recommend(ctx context.Context, cfg Config, prompts []PromptEntry, transcriptPath string, existingRecs []Recommendation) (*Recommendation, error) {
	transcript, err := readTranscript(transcriptPath, cfg.MaxTranscriptMessages)
	if err != nil {
		transcript = "" // non-fatal
	}

	// Limit existing recs context
	if len(existingRecs) > cfg.MaxRecommendationsContext {
		existingRecs = existingRecs[len(existingRecs)-cfg.MaxRecommendationsContext:]
	}

	userMsg := buildRecommendUserPrompt(prompts, transcript, existingRecs)
	raw, err := callOpus(ctx, cfg, recommendSystemPrompt, userMsg)
	if err != nil {
		return nil, fmt.Errorf("recommend: %w", err)
	}

	rec, err := parseJSON[Recommendation](raw)
	if err != nil {
		return nil, fmt.Errorf("recommend parse: %w", err)
	}

	rec.Timestamp = time.Now()
	return &rec, nil
}

func buildCoachHumanUserPrompt(prompts []PromptEntry, transcript string, pastCoaching []Coaching) string {
	var sb strings.Builder

	sb.WriteString("## The human's recent prompts (flagged as frustration/correction/preference)\n\n")
	for _, p := range prompts {
		sb.WriteString(fmt.Sprintf("- [%s] \"%s\"\n", p.Category, p.Prompt))
		if p.Signal != "" {
			sb.WriteString(fmt.Sprintf("  Signal: %s\n", p.Signal))
		}
	}

	if transcript != "" {
		sb.WriteString("\n## Recent conversation (human + AI)\n\n")
		sb.WriteString(transcript)
	}

	if len(pastCoaching) > 0 {
		sb.WriteString("\n## Your past observations (avoid repeating yourself)\n\n")
		limit := len(pastCoaching)
		if limit > 10 {
			pastCoaching = pastCoaching[limit-10:]
		}
		for _, c := range pastCoaching {
			if c.Observation != "" {
				sb.WriteString(fmt.Sprintf("- %s → %s\n", c.Observation, c.Suggestion))
			}
		}
	}

	return sb.String()
}

func coachHuman(ctx context.Context, cfg Config, prompts []PromptEntry, transcriptPath string) (*Coaching, error) {
	transcript, _ := readTranscript(transcriptPath, cfg.MaxTranscriptMessages)

	pastCoaching, _ := readJSONL[Coaching](coachingPath())

	userMsg := buildCoachHumanUserPrompt(prompts, transcript, pastCoaching)
	raw, err := callOpus(ctx, cfg, coachHumanSystemPrompt, userMsg)
	if err != nil {
		return nil, fmt.Errorf("coach human: %w", err)
	}

	c, err := parseJSON[Coaching](raw)
	if err != nil {
		return nil, fmt.Errorf("coach human parse: %w", err)
	}

	// Empty observation means the AI was at fault, not the human
	if c.Observation == "" {
		return nil, nil
	}

	c.Timestamp = time.Now()
	return &c, nil
}
