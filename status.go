package main

import (
	"fmt"
)

func cmdStatus() error {
	prompts, err := readJSONL[PromptEntry](promptsPath())
	if err != nil {
		return fmt.Errorf("read prompts: %w", err)
	}

	recs, err := readJSONL[Recommendation](recommendationsPath())
	if err != nil {
		return fmt.Errorf("read recommendations: %w", err)
	}

	coaching, err := readJSONL[Coaching](coachingPath())
	if err != nil {
		return fmt.Errorf("read coaching: %w", err)
	}

	flagged := 0
	pending := 0
	categories := make(map[string]int)

	for _, p := range prompts {
		if p.Flagged {
			flagged++
			if !p.Processed {
				pending++
			}
		}
		if p.Category != "" && p.Category != "neutral" && p.Category != "error" {
			categories[p.Category]++
		}
	}

	cfg := loadConfig()

	fmt.Println("coach status")
	fmt.Println("------------")
	fmt.Printf("Mode:              %s\n", cfg.Mode)
	fmt.Printf("Prompts logged:    %d\n", len(prompts))
	fmt.Printf("Flagged:           %d\n", flagged)
	fmt.Printf("Pending (batch):   %d\n", pending)
	fmt.Printf("Recommendations:   %d\n", len(recs))
	fmt.Printf("Coaching notes:    %d\n", len(coaching))

	if len(categories) > 0 {
		fmt.Println("Categories:")
		for cat, count := range categories {
			fmt.Printf("  %-18s %d\n", cat+":", count)
		}
	}

	return nil
}
