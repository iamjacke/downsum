package prompts

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// PromptTemplate represents a single prompt template
type PromptTemplate struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Template    string `json:"template"`
}

// PromptManager handles prompt template operations
type PromptManager struct {
	templates map[string]PromptTemplate
	mu        sync.RWMutex
}

var (
	defaultManager *PromptManager
	once           sync.Once
)

// GetManager returns the singleton instance of PromptManager
func GetManager() *PromptManager {
	once.Do(func() {
		defaultManager = &PromptManager{
			templates: make(map[string]PromptTemplate),
		}
	})

	return defaultManager
}

// LoadTemplates loads prompt templates from a JSON file
func (pm *PromptManager) LoadTemplates(path string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read templates file: %w", err)
	}

	var templates []PromptTemplate
	if err := json.Unmarshal(data, &templates); err != nil {
		return fmt.Errorf("failed to unmarshal templates: %w", err)
	}

	for _, t := range templates {
		pm.templates[t.ID] = t
	}

	return nil
}

// GetTemplate returns a prompt template by ID
func (pm *PromptManager) GetTemplate(id string) (PromptTemplate, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	template, ok := pm.templates[id]
	if !ok {
		return PromptTemplate{}, fmt.Errorf("template not found: %s", id)
	}

	return template, nil
}

// ListTemplates returns all available prompt templates
func (pm *PromptManager) ListTemplates() []PromptTemplate {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	templates := make([]PromptTemplate, 0, len(pm.templates))
	for _, t := range pm.templates {
		templates = append(templates, t)
	}

	return templates
}

// SaveTemplates saves prompt templates to a JSON file
func (pm *PromptManager) SaveTemplates(path string) error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	templates := make([]PromptTemplate, 0, len(pm.templates))
	for _, t := range pm.templates {
		templates = append(templates, t)
	}

	data, err := json.MarshalIndent(templates, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal templates: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write templates file: %w", err)
	}

	return nil
}
