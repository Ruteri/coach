package main

import (
	"context"
	"fmt"
	"time"
)

func cmdBatch() error {
	cfg := loadConfig()
	initClient(cfg)

	prompts, err := readJSONL[PromptEntry](promptsPath())
	if err != nil {
		return fmt.Errorf("read prompts: %w", err)
	}

	// Find flagged, unprocessed prompts
	var pending []PromptEntry
	for _, p := range prompts {
		if p.Flagged && !p.Processed {
			pending = append(pending, p)
		}
	}

	if len(pending) == 0 {
		fmt.Println("No pending prompts to process.")
		return nil
	}

	fmt.Printf("Processing %d flagged prompts...\n", len(pending))

	existingRecs, _ := readJSONL[Recommendation](recommendationsPath())

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Use the transcript path from the most recent prompt
	transcriptPath := ""
	for i := len(pending) - 1; i >= 0; i-- {
		if pending[i].TranscriptPath != "" {
			transcriptPath = pending[i].TranscriptPath
			break
		}
	}

	rec, err := recommend(ctx, cfg, pending, transcriptPath, existingRecs)
	if err != nil {
		return fmt.Errorf("recommend: %w", err)
	}

	if err := appendJSONL(recommendationsPath(), rec); err != nil {
		return fmt.Errorf("save recommendation: %w", err)
	}

	if err := updateRules(); err != nil {
		return fmt.Errorf("update rules: %w", err)
	}

	// Coach the human
	coaching, err := coachHuman(ctx, cfg, pending, transcriptPath)
	if err != nil {
		logError("coach human (batch): %v", err) // non-fatal
	} else if coaching != nil {
		if err := appendJSONL(coachingPath(), coaching); err != nil {
			logError("save coaching: %v", err)
		}
		fmt.Printf("Coaching note: %s\n", coaching.Observation)
	}

	// Mark all pending as processed
	allPrompts, _ := readJSONL[PromptEntry](promptsPath())
	pendingSet := make(map[string]bool)
	for _, p := range pending {
		key := p.Timestamp.Format(time.RFC3339Nano) + "|" + p.Prompt
		pendingSet[key] = true
	}
	for i := range allPrompts {
		key := allPrompts[i].Timestamp.Format(time.RFC3339Nano) + "|" + allPrompts[i].Prompt
		if pendingSet[key] {
			allPrompts[i].Processed = true
		}
	}
	if err := rewriteJSONL(promptsPath(), allPrompts); err != nil {
		return fmt.Errorf("update prompts: %w", err)
	}

	fmt.Printf("Generated recommendation: [%s] %s\n", rec.Category, rec.Summary)
	fmt.Println("Run 'coach review' to see all recommendations.")
	return nil
}
