package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"syscall"
	"time"
)

// HookInput is the JSON received on stdin from Claude Code's UserPromptSubmit hook.
type HookInput struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Prompt         string `json:"prompt"`
	Cwd            string `json:"cwd"`
	HookEventName  string `json:"hook_event_name"`
}

// PromptEntry is stored in prompts.jsonl.
type PromptEntry struct {
	Timestamp      time.Time `json:"timestamp"`
	SessionID      string    `json:"session_id"`
	Prompt         string    `json:"prompt"`
	TranscriptPath string    `json:"transcript_path"`
	Cwd            string    `json:"cwd"`
	Category       string    `json:"category"`
	Confidence     float64   `json:"confidence"`
	Flagged        bool      `json:"flagged"`
	Signal         string    `json:"signal"`
	Processed      bool      `json:"processed"`
}

// Classification is the Haiku classification result.
type Classification struct {
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
	Flagged    bool    `json:"flagged"`
	Signal     string  `json:"signal"`
}

// Recommendation is stored in recommendations.jsonl.
type Recommendation struct {
	Timestamp      time.Time `json:"timestamp"`
	Summary        string    `json:"summary"`
	Category       string    `json:"category"`
	Recommendation string    `json:"recommendation"`
	Confidence     string    `json:"confidence"`
	Evidence       string    `json:"evidence"`
}

// Coaching is a personal note for the human, stored in coaching.jsonl.
type Coaching struct {
	Timestamp   time.Time `json:"timestamp"`
	Observation string    `json:"observation"`
	Insight     string    `json:"insight"`
	Suggestion  string    `json:"suggestion"`
	Tone        string    `json:"tone"`
}

// appendJSONL appends a single JSON object as a line to a JSONL file, with file locking.
func appendJSONL(path string, v any) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock %s: %w", path, err)
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	_, err = f.Write(append(data, '\n'))
	return err
}

// readJSONL reads all lines from a JSONL file into a slice of T.
func readJSONL[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var items []T
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var item T
		if err := json.Unmarshal(line, &item); err != nil {
			continue // skip corrupt lines
		}
		items = append(items, item)
	}
	return items, scanner.Err()
}

// rewriteJSONL rewrites an entire JSONL file with the given items.
func rewriteJSONL[T any](path string, items []T) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	w := bufio.NewWriter(f)
	for _, item := range items {
		data, err := json.Marshal(item)
		if err != nil {
			continue
		}
		w.Write(data)
		w.WriteByte('\n')
	}
	return w.Flush()
}

// logError appends an error message to the errors log.
func logError(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	entry := fmt.Sprintf("[%s] %s\n", time.Now().Format(time.RFC3339), msg)
	f, err := os.OpenFile(errorsPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(entry)
}
