package prompts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPromptManager(t *testing.T) {
	// Create temporary directory for test files
	tmpDir, err := os.MkdirTemp("", "prompts_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	defer func() { _ = os.RemoveAll(tmpDir) }()

	templatesPath := filepath.Join(tmpDir, "templates.json")
	manager := GetManager()

	// Test initialization with default templates
	if err := InitPrompts(templatesPath); err != nil {
		t.Fatalf("Failed to initialize prompts: %v", err)
	}

	// Test listing templates
	templates := manager.ListTemplates()
	if len(templates) == 0 {
		t.Error("Expected non-empty templates list")
	}

	// Test getting a specific template
	template, err := manager.GetTemplate("academic_session")
	if err != nil {
		t.Errorf("Failed to get template: %v", err)
	}

	if template.ID != "academic_session" {
		t.Errorf("Expected template ID 'academic_session', got '%s'", template.ID)
	}

	// Test getting non-existent template
	_, err = manager.GetTemplate("non_existent")
	if err == nil {
		t.Error("Expected error for non-existent template")
	}

	// Test saving templates
	if err := manager.SaveTemplates(templatesPath); err != nil {
		t.Errorf("Failed to save templates: %v", err)
	}

	// Test loading templates
	if err := manager.LoadTemplates(templatesPath); err != nil {
		t.Errorf("Failed to load templates: %v", err)
	}

	// Verify templates were loaded correctly
	templates = manager.ListTemplates()
	if len(templates) == 0 {
		t.Error("Expected non-empty templates list after loading")
	}
}

func TestDefaultTemplates(t *testing.T) {
	templates := DefaultTemplates()
	if len(templates) == 0 {
		t.Error("Expected non-empty default templates")
	}

	// Check for specific templates
	found := false

	for _, tmpl := range templates {
		if tmpl.ID == "academic_session" {
			found = true

			if tmpl.Name != "Academic Session" {
				t.Errorf("Expected name 'Academic Session', got '%s'", tmpl.Name)
			}

			if tmpl.Description == "" {
				t.Error("Expected non-empty description")
			}

			if tmpl.Template == "" {
				t.Error("Expected non-empty template")
			}

			break
		}
	}

	if !found {
		t.Error("Expected to find 'academic_session' template")
	}
}
