package main

import (
	"fmt"
	"strings"
)

func cmdReview() error {
	recs, err := readJSONL[Recommendation](recommendationsPath())
	if err != nil {
		return fmt.Errorf("read recommendations: %w", err)
	}

	coaching, err := readJSONL[Coaching](coachingPath())
	if err != nil {
		return fmt.Errorf("read coaching: %w", err)
	}

	if len(recs) == 0 && len(coaching) == 0 {
		fmt.Println("No recommendations yet.")
		fmt.Println("Use Claude Code normally — coach will analyze your prompts automatically.")
		return nil
	}

	// Print AI recommendations
	if len(recs) > 0 {
		fmt.Println("============================================================")
		fmt.Printf(" FOR YOUR AI (%d recommendations)\n", len(recs))
		fmt.Println("============================================================")
		fmt.Println()

		for _, rec := range recs {
			icon := confidenceIcon(rec.Confidence)
			fmt.Printf("%s [%s] %s\n", icon, rec.Category, rec.Summary)
			fmt.Printf("  CLAUDE.md: %s\n", wrapIndent(rec.Recommendation, 12, 70))
			if rec.Evidence != "" {
				fmt.Printf("  Evidence: %s\n", wrapIndent(rec.Evidence, 12, 70))
			}
			fmt.Printf("  (%s)\n", rec.Timestamp.Format("2006-01-02"))
			fmt.Println()
		}

		fmt.Println("============================================================")
		fmt.Println(" SUGGESTED CLAUDE.md ADDITIONS")
		fmt.Println("============================================================")
		fmt.Println()

		for _, rec := range recs {
			fmt.Printf("- %s\n", rec.Recommendation)
		}
		fmt.Println()
	}

	// Print human coaching
	if len(coaching) > 0 {
		fmt.Println("============================================================")
		fmt.Printf(" FOR YOU (%d notes)\n", len(coaching))
		fmt.Println("============================================================")
		fmt.Println()

		for _, c := range coaching {
			icon := toneIcon(c.Tone)
			fmt.Printf("%s %s\n", icon, wrapIndent(c.Observation, 2, 70))
			fmt.Printf("  Insight: %s\n", wrapIndent(c.Insight, 10, 70))
			fmt.Printf("  Try: %s\n", wrapIndent(c.Suggestion, 7, 70))
			fmt.Printf("  (%s)\n", c.Timestamp.Format("2006-01-02"))
			fmt.Println()
		}
	}

	return nil
}

func toneIcon(tone string) string {
	switch tone {
	case "encouraging":
		return "\u2728" // ✨
	case "gentle-nudge":
		return "\u261e" // ☞
	case "reality-check":
		return "\u25c6" // ◆
	case "empathetic":
		return "\u2661" // ♡
	default:
		return "\u2014" // —
	}
}

func confidenceIcon(confidence string) string {
	switch confidence {
	case "high":
		return "\u25cf" // ●
	case "medium":
		return "\u25d0" // ◐
	default:
		return "\u25cb" // ○
	}
}

func wrapIndent(text string, indent, width int) string {
	if len(text) <= width-indent {
		return text
	}

	words := strings.Fields(text)
	var lines []string
	var current strings.Builder
	lineLen := 0
	maxLen := width - indent

	for _, word := range words {
		if lineLen > 0 && lineLen+1+len(word) > maxLen {
			lines = append(lines, current.String())
			current.Reset()
			lineLen = 0
		}
		if lineLen > 0 {
			current.WriteByte(' ')
			lineLen++
		}
		current.WriteString(word)
		lineLen += len(word)
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}

	if len(lines) <= 1 {
		return text
	}

	prefix := strings.Repeat(" ", indent)
	result := lines[0]
	for _, line := range lines[1:] {
		result += "\n" + prefix + line
	}
	return result
}
