package main

import (
	"context"
	"fmt"
	"time"
)

func cmdReprocess() error {
	cfg := loadConfig()
	initClient(cfg)

	prompts, err := readJSONL[PromptEntry](promptsPath())
	if err != nil {
		return fmt.Errorf("read prompts: %w", err)
	}

	// Find error or unprocessed prompts that need reclassification
	var toReprocess []int
	for i, p := range prompts {
		if p.Category == "error" || (!p.Processed && !p.Flagged && p.Category == "") {
			toReprocess = append(toReprocess, i)
		}
	}

	if len(toReprocess) == 0 {
		fmt.Println("No prompts to reprocess.")
		return nil
	}

	fmt.Printf("Reprocessing %d prompts...\n", len(toReprocess))

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	existingRecs, _ := readJSONL[Recommendation](recommendationsPath())

	// Reclassify each prompt
	var flagged []PromptEntry
	for _, idx := range toReprocess {
		p := &prompts[idx]
		classification, err := classify(ctx, cfg, p.Prompt, existingRecs)
		if err != nil {
			fmt.Printf("  error classifying %q: %v\n", truncate(p.Prompt, 60), err)
			continue
		}

		p.Category = classification.Category
		p.Confidence = classification.Confidence
		p.Flagged = classification.Flagged
		p.Signal = classification.Signal

		if classification.Flagged {
			p.Processed = false
			flagged = append(flagged, *p)
			fmt.Printf("  flagged [%s] %q\n", classification.Category, truncate(p.Prompt, 60))
		} else {
			p.Processed = true
			fmt.Printf("  neutral %q\n", truncate(p.Prompt, 60))
		}
	}

	// Save reclassified prompts
	if err := rewriteJSONL(promptsPath(), prompts); err != nil {
		return fmt.Errorf("save prompts: %w", err)
	}

	if len(flagged) == 0 {
		fmt.Println("No flagged prompts after reclassification.")
		return nil
	}

	// Run recommendations on flagged prompts
	fmt.Printf("Generating recommendation for %d flagged prompts...\n", len(flagged))

	transcriptPath := ""
	for i := len(flagged) - 1; i >= 0; i-- {
		if flagged[i].TranscriptPath != "" {
			transcriptPath = flagged[i].TranscriptPath
			break
		}
	}

	rec, err := recommend(ctx, cfg, flagged, transcriptPath, existingRecs)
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
	coaching, err := coachHuman(ctx, cfg, flagged, transcriptPath)
	if err != nil {
		logError("coach human (reprocess): %v", err)
	} else if coaching != nil {
		if err := appendJSONL(coachingPath(), coaching); err != nil {
			logError("save coaching: %v", err)
		}
		fmt.Printf("Coaching note: %s\n", coaching.Observation)
	}

	// Mark flagged as processed
	allPrompts, _ := readJSONL[PromptEntry](promptsPath())
	flaggedSet := make(map[string]bool)
	for _, p := range flagged {
		flaggedSet[p.Timestamp.Format(time.RFC3339Nano)+"|"+p.Prompt] = true
	}
	for i := range allPrompts {
		key := allPrompts[i].Timestamp.Format(time.RFC3339Nano) + "|" + allPrompts[i].Prompt
		if flaggedSet[key] {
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

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
