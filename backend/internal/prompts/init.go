package prompts

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// InitPrompts initializes the prompt templates
func InitPrompts(templatesPath string) error {
	manager := GetManager()

	// Check if templates file exists
	if _, err := os.Stat(templatesPath); os.IsNotExist(err) {
		// Create directory if it doesn't exist
		dir := filepath.Dir(templatesPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create templates directory: %w", err)
		}

		// Save default templates
		templates := DefaultTemplates()

		data, err := json.MarshalIndent(templates, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal default templates: %w", err)
		}

		if err := os.WriteFile(templatesPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write default templates: %w", err)
		}

		// Load the saved templates
		if err := manager.LoadTemplates(templatesPath); err != nil {
			return fmt.Errorf("failed to load default templates: %w", err)
		}
	} else {
		// Load existing templates
		if err := manager.LoadTemplates(templatesPath); err != nil {
			return fmt.Errorf("failed to load templates: %w", err)
		}
	}

	return nil
}
