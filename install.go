package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

func cmdInstall() error {
	// Ensure data directories exist
	if err := ensureDirs(); err != nil {
		return fmt.Errorf("create dirs: %w", err)
	}

	// Write default config if it doesn't exist
	if _, err := os.Stat(configPath()); os.IsNotExist(err) {
		if err := saveConfig(defaultConfig()); err != nil {
			return fmt.Errorf("write config: %w", err)
		}
		fmt.Println("Created config:", configPath())
	}

	// Get absolute path of this binary
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable path: %w", err)
	}

	// Read existing settings.json
	settings := make(map[string]any)
	settingsFile := settingsPath()
	data, err := os.ReadFile(settingsFile)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read settings: %w", err)
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("parse settings: %w", err)
		}
		// Backup existing settings
		backup := settingsFile + "." + time.Now().Format("20060102-150405") + ".bak"
		if err := os.WriteFile(backup, data, 0644); err != nil {
			return fmt.Errorf("backup settings: %w", err)
		}
		fmt.Println("Backed up settings to:", backup)
	}

	// Build hook entries
	onPromptHook := map[string]any{
		"type":    "command",
		"command": exe + " on-prompt",
		"async":   true,
		"timeout": 60,
	}
	onStartHook := map[string]any{
		"type":    "command",
		"command": "cat " + rulesPath() + " 2>/dev/null || true",
		"timeout": 5,
	}

	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = make(map[string]any)
	}

	changed := false
	changed = installHookEvent(hooks, "UserPromptSubmit", onPromptHook) || changed
	changed = installHookEvent(hooks, "SessionStart", onStartHook) || changed

	if changed {
		settings["hooks"] = hooks
		out, err := json.MarshalIndent(settings, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal settings: %w", err)
		}
		if err := os.WriteFile(settingsFile, out, 0644); err != nil {
			return fmt.Errorf("write settings: %w", err)
		}
		fmt.Println("Installed hooks in:", settingsFile)
	} else {
		fmt.Println("Hooks already installed in settings.json")
	}

	fmt.Println("Data directory:", dataDir())
	fmt.Println("coach installed successfully")
	return nil
}

// installHookEvent adds a hook to an event if no coach hook exists there yet.
// Returns true if a hook was added.
func installHookEvent(hooks map[string]any, event string, hookEntry map[string]any) bool {
	matchers, _ := hooks[event].([]any)
	for _, m := range matchers {
		matcher, ok := m.(map[string]any)
		if !ok {
			continue
		}
		innerHooks, _ := matcher["hooks"].([]any)
		for _, h := range innerHooks {
			hook, ok := h.(map[string]any)
			if !ok {
				continue
			}
			cmd, _ := hook["command"].(string)
			if strings.Contains(cmd, "coach") {
				return false
			}
		}
	}
	matcher := map[string]any{
		"hooks": []any{hookEntry},
	}
	hooks[event] = append(matchers, matcher)
	return true
}

// removeCoachHooks removes all coach hooks from an event. Returns the filtered matchers.
func removeCoachHooks(matchers []any) []any {
	var filtered []any
	for _, m := range matchers {
		matcher, ok := m.(map[string]any)
		if !ok {
			filtered = append(filtered, m)
			continue
		}
		innerHooks, _ := matcher["hooks"].([]any)
		var filteredInner []any
		for _, h := range innerHooks {
			hook, ok := h.(map[string]any)
			if !ok {
				filteredInner = append(filteredInner, h)
				continue
			}
			cmd, _ := hook["command"].(string)
			if strings.Contains(cmd, "coach") {
				continue
			}
			filteredInner = append(filteredInner, h)
		}
		if len(filteredInner) > 0 {
			matcher["hooks"] = filteredInner
			filtered = append(filtered, matcher)
		}
	}
	return filtered
}

func cmdUninstall() error {
	settingsFile := settingsPath()
	data, err := os.ReadFile(settingsFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No settings.json found, nothing to uninstall")
			return nil
		}
		return fmt.Errorf("read settings: %w", err)
	}

	// Backup
	backup := settingsFile + "." + time.Now().Format("20060102-150405") + ".bak"
	if err := os.WriteFile(backup, data, 0644); err != nil {
		return fmt.Errorf("backup settings: %w", err)
	}
	fmt.Println("Backed up settings to:", backup)

	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("parse settings: %w", err)
	}

	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		fmt.Println("No hooks found, nothing to uninstall")
		return nil
	}

	for _, event := range []string{"UserPromptSubmit", "SessionStart"} {
		matchers, _ := hooks[event].([]any)
		filtered := removeCoachHooks(matchers)
		if len(filtered) == 0 {
			delete(hooks, event)
		} else {
			hooks[event] = filtered
		}
	}
	if len(hooks) == 0 {
		delete(settings, "hooks")
	} else {
		settings["hooks"] = hooks
	}

	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}
	if err := os.WriteFile(settingsFile, out, 0644); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	fmt.Println("Removed coach hook from settings.json")
	fmt.Println("Data preserved in:", dataDir())
	fmt.Println("coach uninstalled successfully")
	return nil
}
