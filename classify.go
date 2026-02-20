package main

import (
	"context"
	"fmt"
	"strings"
)

const classifySystemPrompt = `You are a prompt classifier for a coding assistant. Your job is to classify user prompts into one of these categories:

- frustration: The user is expressing frustration, annoyance, or anger at the AI's behavior. Indicators: exclamation marks, words like "stop", "don't", "I told you", "again", "why do you keep", profanity, ALL CAPS.
- correction: The user is correcting a specific behavior pattern of the AI. Indicators: "don't do X", "when I say Y, do Z", "you should have", "that's wrong".
- preference: The user is stating a preference for how the AI should behave. Indicators: "I prefer", "always do X", "use Y instead of Z", "from now on".
- neutral: Normal prompt with no frustration, correction, or preference signal.

Respond with ONLY a JSON object, no other text:
{"category": "...", "confidence": 0.0-1.0, "flagged": true/false, "signal": "brief description of what was detected"}

Flag the prompt (flagged: true) if the category is frustration, correction, or preference AND confidence >= 0.7.
Do NOT flag neutral prompts.`

func buildClassifyUserPrompt(prompt string, recentRecs []Recommendation) string {
	var sb strings.Builder
	sb.WriteString("Classify this user prompt:\n\n")
	sb.WriteString("---\n")
	sb.WriteString(prompt)
	sb.WriteString("\n---\n")

	if len(recentRecs) > 0 {
		sb.WriteString("\nExisting recommendations (avoid duplicates):\n")
		for _, rec := range recentRecs {
			sb.WriteString(fmt.Sprintf("- [%s] %s\n", rec.Category, rec.Summary))
		}
	}

	return sb.String()
}

func classify(ctx context.Context, cfg Config, prompt string, recentRecs []Recommendation) (Classification, error) {
	userMsg := buildClassifyUserPrompt(prompt, recentRecs)
	raw, err := callHaiku(ctx, cfg, classifySystemPrompt, userMsg)
	if err != nil {
		return Classification{}, fmt.Errorf("classify: %w", err)
	}

	result, err := parseJSON[Classification](raw)
	if err != nil {
		return Classification{}, fmt.Errorf("classify parse: %w", err)
	}

	return result, nil
}
