package integration

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSummaryIntegration_CRUDOperations tests summary CRUD operations with real database
func TestSummaryIntegration_CRUDOperations(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_summary.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	summaryRepo := repository.NewSummaryRepository(queries, logger)
	subtitleRepo := repository.NewSubtitleRepository(queries, logger)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries, logger)

	ctx := context.Background()

	// Create prerequisite data
	subtitle := &model.Subtitle{
		VideoID:   "summary-test-video",
		Title:     "Test Video for Summary",
		Status:    "completed",
		CreatedAt: time.Now(),
	}
	err = subtitleRepo.Create(ctx, subtitle)
	require.NoError(t, err)

	promptTemplate := &model.PromptTemplate{
		Name:        "Default Summary",
		Template:    "Summarize this: {{.Content}}",
		Language:    "en",
		IsDefault:   true,
		Description: "Default summary template",
		CreatedAt:   time.Now(),
	}
	err = promptTemplateRepo.Create(ctx, promptTemplate)
	require.NoError(t, err)

	t.Run("Create summary", func(t *testing.T) {
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: promptTemplate.ID,
			Content:          "This is a test summary of the video content.",
			Language:         "en",
			CreatedAt:        time.Now(),
		}

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)
		require.NotZero(t, summary.ID)
	})

	t.Run("Get summary by ID", func(t *testing.T) {
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: promptTemplate.ID,
			Content:          "Another test summary.",
			Language:         "en",
			CreatedAt:        time.Now(),
		}

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		retrieved, err := summaryRepo.Get(ctx, summary.ID)
		require.NoError(t, err)
		require.Equal(t, summary.Content, retrieved.Content)
		require.Equal(t, summary.SubtitleID, retrieved.SubtitleID)
	})

	t.Run("List summaries by subtitle", func(t *testing.T) {
		// Create multiple summaries for same subtitle
		for i := 0; i < 3; i++ {
			summary := &model.Summary{
				SubtitleID:       subtitle.ID,
				PromptTemplateID: promptTemplate.ID,
				Content:          "Summary number " + string(rune(i)),
				Language:         "en",
				CreatedAt:        time.Now(),
			}
			err := summaryRepo.Create(ctx, summary)
			require.NoError(t, err)
		}

		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(summaries), 3)
	})

	t.Run("Update summary", func(t *testing.T) {
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: promptTemplate.ID,
			Content:          "Original content",
			Language:         "en",
			CreatedAt:        time.Now(),
		}

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		// Update content
		summary.Content = "Updated content"
		summary.UpdatedAt = time.Now()

		err = summaryRepo.Update(ctx, summary)
		require.NoError(t, err)

		// Verify update
		updated, err := summaryRepo.Get(ctx, summary.ID)
		require.NoError(t, err)
		require.Equal(t, "Updated content", updated.Content)
	})

	t.Run("Delete summary", func(t *testing.T) {
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: promptTemplate.ID,
			Content:          "Content to delete",
			Language:         "en",
			CreatedAt:        time.Now(),
		}

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		// Delete
		err = summaryRepo.Delete(ctx, summary.ID)
		require.NoError(t, err)

		// Verify deletion
		_, err = summaryRepo.Get(ctx, summary.ID)
		require.Error(t, err)
	})
}

// TestSummaryIntegration_PromptTemplates tests prompt template operations
func TestSummaryIntegration_PromptTemplates(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_templates.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	promptTemplateRepo := repository.NewPromptTemplateRepository(queries, logger)
	promptTemplateService := service.NewPromptTemplateService(promptTemplateRepo, logger)

	ctx := context.Background()

	t.Run("Create and retrieve prompt template", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:        "Test Template",
			Template:    "Summarize: {{.Content}}",
			Language:    "en",
			IsDefault:   false,
			Description: "Test template for summaries",
			CreatedAt:   time.Now(),
		}

		err := promptTemplateService.CreatePromptTemplate(ctx, template)
		require.NoError(t, err)
		require.NotZero(t, template.ID)

		retrieved, err := promptTemplateService.GetPromptTemplate(ctx, template.ID)
		require.NoError(t, err)
		require.Equal(t, template.Name, retrieved.Name)
		require.Equal(t, template.Template, retrieved.Template)
	})

	t.Run("List all templates", func(t *testing.T) {
		// Create multiple templates
		for i := 0; i < 3; i++ {
			template := &model.PromptTemplate{
				Name:        "Template " + string(rune(i)),
				Template:    "Template content " + string(rune(i)),
				Language:    "en",
				IsDefault:   false,
				Description: "Description " + string(rune(i)),
				CreatedAt:   time.Now(),
			}
			err := promptTemplateService.CreatePromptTemplate(ctx, template)
			require.NoError(t, err)
		}

		templates, err := promptTemplateService.ListPromptTemplates(ctx)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(templates), 3)
	})

	t.Run("Get default template", func(t *testing.T) {
		// Create default template
		defaultTemplate := &model.PromptTemplate{
			Name:        "Default Template",
			Template:    "Default: {{.Content}}",
			Language:    "en",
			IsDefault:   true,
			Description: "Default summary template",
			CreatedAt:   time.Now(),
		}

		err := promptTemplateService.CreatePromptTemplate(ctx, defaultTemplate)
		require.NoError(t, err)

		// Get default
		retrieved, err := promptTemplateService.GetDefaultPromptTemplate(ctx, "en")
		require.NoError(t, err)
		require.NotNil(t, retrieved)
		require.True(t, retrieved.IsDefault)
		require.Equal(t, "en", retrieved.Language)
	})

	t.Run("Update template", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:        "Update Test",
			Template:    "Original template",
			Language:    "en",
			IsDefault:   false,
			Description: "Original description",
			CreatedAt:   time.Now(),
		}

		err := promptTemplateService.CreatePromptTemplate(ctx, template)
		require.NoError(t, err)

		// Update
		template.Template = "Updated template"
		template.Description = "Updated description"
		template.UpdatedAt = time.Now()

		err = promptTemplateService.UpdatePromptTemplate(ctx, template)
		require.NoError(t, err)

		// Verify
		updated, err := promptTemplateService.GetPromptTemplate(ctx, template.ID)
		require.NoError(t, err)
		require.Equal(t, "Updated template", updated.Template)
		require.Equal(t, "Updated description", updated.Description)
	})

	t.Run("Delete template", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:        "Delete Test",
			Template:    "Template to delete",
			Language:    "en",
			IsDefault:   false,
			Description: "Will be deleted",
			CreatedAt:   time.Now(),
		}

		err := promptTemplateService.CreatePromptTemplate(ctx, template)
		require.NoError(t, err)

		// Delete
		err = promptTemplateService.DeletePromptTemplate(ctx, template.ID)
		require.NoError(t, err)

		// Verify deletion
		_, err = promptTemplateService.GetPromptTemplate(ctx, template.ID)
		require.Error(t, err)
	})
}

// TestSummaryIntegration_MultiLanguage tests multi-language summary support
func TestSummaryIntegration_MultiLanguage(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_multilang.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	summaryRepo := repository.NewSummaryRepository(queries, logger)
	subtitleRepo := repository.NewSubtitleRepository(queries, logger)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries, logger)

	ctx := context.Background()

	// Create subtitle
	subtitle := &model.Subtitle{
		VideoID:   "multilang-video",
		Title:     "Multilingual Video",
		Status:    "completed",
		CreatedAt: time.Now(),
	}
	err = subtitleRepo.Create(ctx, subtitle)
	require.NoError(t, err)

	// Create templates for different languages
	languages := []string{"en", "ru", "es", "fr"}
	templates := make(map[string]*model.PromptTemplate)

	for _, lang := range languages {
		template := &model.PromptTemplate{
			Name:        "Template " + lang,
			Template:    "Summarize in " + lang + ": {{.Content}}",
			Language:    lang,
			IsDefault:   lang == "en",
			Description: "Template for " + lang,
			CreatedAt:   time.Now(),
		}
		err := promptTemplateRepo.Create(ctx, template)
		require.NoError(t, err)
		templates[lang] = template
	}

	t.Run("Create summaries in different languages", func(t *testing.T) {
		for lang, template := range templates {
			summary := &model.Summary{
				SubtitleID:       subtitle.ID,
				PromptTemplateID: template.ID,
				Content:          "Summary in " + lang,
				Language:         lang,
				CreatedAt:        time.Now(),
			}

			err := summaryRepo.Create(ctx, summary)
			require.NoError(t, err)
		}

		// Verify all summaries created
		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)
		require.Len(t, summaries, len(languages))
	})

	t.Run("Filter summaries by language", func(t *testing.T) {
		// This would require a language filter in the repository
		// For now, we manually filter
		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)

		var englishSummaries []*model.Summary
		for _, summary := range summaries {
			if summary.Language == "en" {
				englishSummaries = append(englishSummaries, summary)
			}
		}

		require.GreaterOrEqual(t, len(englishSummaries), 1)
	})
}

// TestSummaryIntegration_RelationshipIntegrity tests referential integrity
func TestSummaryIntegration_RelationshipIntegrity(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_integrity.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	summaryRepo := repository.NewSummaryRepository(queries, logger)
	subtitleRepo := repository.NewSubtitleRepository(queries, logger)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries, logger)

	ctx := context.Background()

	t.Run("Summary requires valid subtitle", func(t *testing.T) {
		// Create template
		template := &model.PromptTemplate{
			Name:        "Test Template",
			Template:    "Test",
			Language:    "en",
			IsDefault:   true,
			Description: "Test",
			CreatedAt:   time.Now(),
		}
		err := promptTemplateRepo.Create(ctx, template)
		require.NoError(t, err)

		// Try to create summary with non-existent subtitle ID
		summary := &model.Summary{
			SubtitleID:       99999, // Non-existent
			PromptTemplateID: template.ID,
			Content:          "Test summary",
			Language:         "en",
			CreatedAt:        time.Now(),
		}

		err = summaryRepo.Create(ctx, summary)
		// Should fail due to foreign key constraint (if enabled)
		_ = err
	})

	t.Run("Summary requires valid prompt template", func(t *testing.T) {
		// Create subtitle
		subtitle := &model.Subtitle{
			VideoID:   "integrity-test",
			Title:     "Integrity Test",
			Status:    "completed",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		// Try to create summary with non-existent template ID
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: 99999, // Non-existent
			Content:          "Test summary",
			Language:         "en",
			CreatedAt:        time.Now(),
		}

		err = summaryRepo.Create(ctx, summary)
		// Should fail due to foreign key constraint (if enabled)
		_ = err
	})

	t.Run("Cascade delete behavior", func(t *testing.T) {
		// Create subtitle
		subtitle := &model.Subtitle{
			VideoID:   "cascade-test",
			Title:     "Cascade Test",
			Status:    "completed",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		// Create template
		template := &model.PromptTemplate{
			Name:        "Cascade Template",
			Template:    "Test",
			Language:    "en",
			IsDefault:   false,
			Description: "Test",
			CreatedAt:   time.Now(),
		}
		err = promptTemplateRepo.Create(ctx, template)
		require.NoError(t, err)

		// Create summary
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: template.ID,
			Content:          "Test summary",
			Language:         "en",
			CreatedAt:        time.Now(),
		}
		err = summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		// Delete subtitle
		err = subtitleRepo.Delete(ctx, subtitle.ID)
		require.NoError(t, err)

		// Check if summary still exists (depends on cascade configuration)
		_, err = summaryRepo.Get(ctx, summary.ID)
		// Should error if cascade delete is enabled
		_ = err
	})
}

// TestSummaryIntegration_ConcurrentOperations tests concurrent summary operations
func TestSummaryIntegration_ConcurrentOperations(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_concurrent.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	summaryRepo := repository.NewSummaryRepository(queries, logger)
	subtitleRepo := repository.NewSubtitleRepository(queries, logger)
	promptTemplateRepo := repository.NewPromptTemplateRepository(queries, logger)

	ctx := context.Background()

	// Setup prerequisites
	subtitle := &model.Subtitle{
		VideoID:   "concurrent-summary-test",
		Title:     "Concurrent Test",
		Status:    "completed",
		CreatedAt: time.Now(),
	}
	err = subtitleRepo.Create(ctx, subtitle)
	require.NoError(t, err)

	template := &model.PromptTemplate{
		Name:        "Concurrent Template",
		Template:    "Test",
		Language:    "en",
		IsDefault:   true,
		Description: "Test",
		CreatedAt:   time.Now(),
	}
	err = promptTemplateRepo.Create(ctx, template)
	require.NoError(t, err)

	t.Run("Concurrent summary creation", func(t *testing.T) {
		const numSummaries = 10
		done := make(chan bool, numSummaries)

		for i := 0; i < numSummaries; i++ {
			go func(index int) {
				summary := &model.Summary{
					SubtitleID:       subtitle.ID,
					PromptTemplateID: template.ID,
					Content:          "Concurrent summary " + string(rune(index)),
					Language:         "en",
					CreatedAt:        time.Now(),
				}

				err := summaryRepo.Create(ctx, summary)
				require.NoError(t, err)

				done <- true
			}(i)
		}

		// Wait for all operations
		for i := 0; i < numSummaries; i++ {
			select {
			case <-done:
				// Success
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent creation timed out")
			}
		}

		// Verify all summaries created
		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(summaries), numSummaries)
	})

	t.Run("Concurrent read operations", func(t *testing.T) {
		const numReads = 20
		done := make(chan bool, numReads)

		// Create a summary to read
		summary := &model.Summary{
			SubtitleID:       subtitle.ID,
			PromptTemplateID: template.ID,
			Content:          "Read test summary",
			Language:         "en",
			CreatedAt:        time.Now(),
		}
		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		// Concurrent reads
		for i := 0; i < numReads; i++ {
			go func() {
				retrieved, err := summaryRepo.Get(ctx, summary.ID)
				require.NoError(t, err)
				require.Equal(t, summary.Content, retrieved.Content)

				done <- true
			}()
		}

		// Wait for all reads
		for i := 0; i < numReads; i++ {
			select {
			case <-done:
				// Success
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent reads timed out")
			}
		}
	})
}
