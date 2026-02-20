package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Mode string

const (
	ModeImmediate            Mode = "immediate"
	ModeBatch                Mode = "batch"
	ModeFrustrationImmediate Mode = "frustration-immediate"
)

type Config struct {
	Mode                      Mode    `json:"mode"`
	APIKey                    string  `json:"api_key"`
	ClassifierModel           string  `json:"classifier_model"`
	AnalyzerModel             string  `json:"analyzer_model"`
	MaxTranscriptMessages     int     `json:"max_transcript_messages"`
	MaxRecommendationsContext int     `json:"max_recommendations_context"`
	MinConfidence             float64 `json:"min_confidence"`
}

func defaultConfig() Config {
	return Config{
		Mode:                      ModeFrustrationImmediate,
		ClassifierModel:           "claude-haiku-4-5",
		AnalyzerModel:             "claude-opus-4-6",
		MaxTranscriptMessages:     20,
		MaxRecommendationsContext: 50,
		MinConfidence:             0.7,
	}
}

func coachDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "coach")
}

func dataDir() string {
	return filepath.Join(coachDir(), "data")
}

func configPath() string {
	return filepath.Join(coachDir(), "config.json")
}

func promptsPath() string {
	return filepath.Join(dataDir(), "prompts.jsonl")
}

func recommendationsPath() string {
	return filepath.Join(dataDir(), "recommendations.jsonl")
}

func coachingPath() string {
	return filepath.Join(dataDir(), "coaching.jsonl")
}

func rulesPath() string {
	return filepath.Join(coachDir(), "rules.md")
}

func errorsPath() string {
	return filepath.Join(dataDir(), "errors.log")
}

func settingsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "settings.json")
}

func loadConfig() Config {
	cfg := defaultConfig()
	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	// Fill in zero values with defaults
	def := defaultConfig()
	if cfg.Mode == "" {
		cfg.Mode = def.Mode
	}
	if cfg.ClassifierModel == "" {
		cfg.ClassifierModel = def.ClassifierModel
	}
	if cfg.AnalyzerModel == "" {
		cfg.AnalyzerModel = def.AnalyzerModel
	}
	if cfg.MaxTranscriptMessages == 0 {
		cfg.MaxTranscriptMessages = def.MaxTranscriptMessages
	}
	if cfg.MaxRecommendationsContext == 0 {
		cfg.MaxRecommendationsContext = def.MaxRecommendationsContext
	}
	if cfg.MinConfidence == 0 {
		cfg.MinConfidence = def.MinConfidence
	}
	return cfg
}

func saveConfig(cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0644)
}

func ensureDirs() error {
	if err := os.MkdirAll(dataDir(), 0755); err != nil {
		return err
	}
	return nil
}
