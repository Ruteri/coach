package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"time"
)

func cmdOnPrompt() error {
	// Safety: always exit 0, log errors, never write to stdout
	defer func() {
		if r := recover(); r != nil {
			logError("panic in on-prompt: %v", r)
		}
	}()

	if err := onPrompt(); err != nil {
		logError("on-prompt: %v", err)
	}
	return nil // always succeed
}

func onPrompt() error {
	if err := ensureDirs(); err != nil {
		return err
	}

	// Read hook input from stdin
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}

	var input HookInput
	if err := json.Unmarshal(data, &input); err != nil {
		return err
	}

	if input.Prompt == "" {
		return nil
	}

	cfg := loadConfig()
	initClient(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()

	// Load existing recommendations for context
	existingRecs, _ := readJSONL[Recommendation](recommendationsPath())

	// Classify with Haiku
	classification, err := classify(ctx, cfg, input.Prompt, existingRecs)
	if err != nil {
		// Log the prompt anyway, just without classification
		entry := PromptEntry{
			Timestamp:      time.Now(),
			SessionID:      input.SessionID,
			Prompt:         input.Prompt,
			TranscriptPath: input.TranscriptPath,
			Cwd:            input.Cwd,
			Category:       "error",
		}
		_ = appendJSONL(promptsPath(), entry)
		return err
	}

	// Log the classified prompt
	entry := PromptEntry{
		Timestamp:      time.Now(),
		SessionID:      input.SessionID,
		Prompt:         input.Prompt,
		TranscriptPath: input.TranscriptPath,
		Cwd:            input.Cwd,
		Category:       classification.Category,
		Confidence:     classification.Confidence,
		Flagged:        classification.Flagged,
		Signal:         classification.Signal,
		Processed:      false,
	}

	if !classification.Flagged {
		entry.Processed = true // nothing to process
	}

	if err := appendJSONL(promptsPath(), entry); err != nil {
		return err
	}

	if !classification.Flagged {
		return nil
	}

	// Decide whether to run Opus now based on mode
	shouldRunNow := false
	switch cfg.Mode {
	case ModeImmediate:
		shouldRunNow = true
	case ModeFrustrationImmediate:
		shouldRunNow = classification.Category == "frustration"
	case ModeBatch:
		shouldRunNow = false
	}

	if !shouldRunNow {
		return nil // queued for batch
	}

	// Run Opus recommendation (for CLAUDE.md)
	rec, err := recommend(ctx, cfg, []PromptEntry{entry}, input.TranscriptPath, existingRecs)
	if err != nil {
		return err
	}

	if err := appendJSONL(recommendationsPath(), rec); err != nil {
		return err
	}

	if err := updateRules(); err != nil {
		logError("update rules: %v", err)
	}

	// Run Opus coaching (for the human)
	coaching, err := coachHuman(ctx, cfg, []PromptEntry{entry}, input.TranscriptPath)
	if err != nil {
		logError("coach human: %v", err) // non-fatal
	} else if coaching != nil {
		if err := appendJSONL(coachingPath(), coaching); err != nil {
			logError("save coaching: %v", err)
		}
	}

	// Mark prompt as processed
	markProcessed(entry)

	return nil
}

// markProcessed marks a prompt entry as processed by rewriting prompts.jsonl.
func markProcessed(target PromptEntry) {
	prompts, err := readJSONL[PromptEntry](promptsPath())
	if err != nil {
		return
	}
	for i := range prompts {
		if prompts[i].Timestamp.Equal(target.Timestamp) && prompts[i].Prompt == target.Prompt {
			prompts[i].Processed = true
			break
		}
	}
	_ = rewriteJSONL(promptsPath(), prompts)
}
