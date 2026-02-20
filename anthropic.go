package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

var (
	clientOnce sync.Once
	client     *anthropic.Client
)

func initClient(cfg Config) {
	clientOnce.Do(func() {
		var c anthropic.Client
		if cfg.APIKey != "" {
			c = anthropic.NewClient(option.WithAPIKey(cfg.APIKey))
		} else {
			c = anthropic.NewClient()
		}
		client = &c
	})
}

func getClient() *anthropic.Client {
	return client
}

func callModel(ctx context.Context, model string, system string, user string, maxTokens int64) (string, error) {
	resp, err := getClient().Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
		System: []anthropic.TextBlockParam{
			{Text: system},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(user)),
		},
	})
	if err != nil {
		return "", fmt.Errorf("anthropic API: %w", err)
	}

	for _, block := range resp.Content {
		if block.Type == "text" {
			return block.Text, nil
		}
	}
	return "", fmt.Errorf("no text in response")
}

func callHaiku(ctx context.Context, cfg Config, system, user string) (string, error) {
	return callModel(ctx, cfg.ClassifierModel, system, user, 512)
}

func callOpus(ctx context.Context, cfg Config, system, user string) (string, error) {
	return callModel(ctx, cfg.AnalyzerModel, system, user, 2048)
}

// parseJSON extracts a JSON object from a model response that may contain markdown fences.
func parseJSON[T any](raw string) (T, error) {
	var result T

	// Try direct parse first
	if err := json.Unmarshal([]byte(raw), &result); err == nil {
		return result, nil
	}

	// Try extracting from markdown code fence
	start := -1
	for i := 0; i < len(raw)-1; i++ {
		if raw[i] == '{' {
			start = i
			break
		}
	}
	end := -1
	for i := len(raw) - 1; i >= 0; i-- {
		if raw[i] == '}' {
			end = i + 1
			break
		}
	}
	if start >= 0 && end > start {
		if err := json.Unmarshal([]byte(raw[start:end]), &result); err == nil {
			return result, nil
		}
	}

	return result, fmt.Errorf("could not parse JSON from response: %.200s", raw)
}
