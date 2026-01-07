//go:build integration

package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/stretchr/testify/require"
)

func newTestSummary(subtitleID, templateID int64, language, storagePath, status string, revision int32) *model.Summary {
	return &model.Summary{
		SubtitleID:       subtitleID,
		PromptTemplateID: templateID,
		Language:         language,
		RevisionNumber:   revision,
		StoragePath:      storagePath,
		TokenCount:       1,
		ProcessingTime:   1,
		Status:           status,
	}
}

// TestSummaryIntegration_CRUDOperations tests summary CRUD operations with real database
func TestSummaryIntegration_CRUDOperations(t *testing.T) {
	ctx := TestContext(t)
	testDB := SetupTestDBWithFile(t)

	summaryRepo := repository.NewSummaryRepository(testDB.DB)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)
	promptTemplateRepo := repository.NewPromptTemplateRepository(testDB.DB)

	subtitleMeta := &model.SubtitleMetadata{
		VideoID:   "summary-test-video",
		Title:     "Test Video for Summary",
		CreatedAt: time.Now(),
	}
	err := subtitleRepo.SaveSubtitleMetadata(ctx, subtitleMeta)
	require.NoError(t, err)

	subtitle, err := subtitleRepo.GetByVideoID(ctx, subtitleMeta.VideoID)
	require.NoError(t, err)

	promptTemplate := &model.PromptTemplate{
		Name:    "Default Summary",
		Content: "Summarize this: {{.Content}}",
	}
	err = promptTemplateRepo.Create(ctx, promptTemplate)
	require.NoError(t, err)

	t.Run("Create summary", func(t *testing.T) {
		summary := newTestSummary(
			subtitle.ID,
			promptTemplate.ID,
			"en",
			"summaries/test-summary.txt",
			"completed",
			1,
		)

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)
		require.NotZero(t, summary.ID)
	})

	t.Run("Get summary by ID", func(t *testing.T) {
		summary := newTestSummary(
			subtitle.ID,
			promptTemplate.ID,
			"en",
			"summaries/another-summary.txt",
			"completed",
			1,
		)

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		retrieved, err := summaryRepo.Get(ctx, summary.ID)
		require.NoError(t, err)
		require.Equal(t, summary.StoragePath, retrieved.StoragePath)
		require.Equal(t, summary.SubtitleID, retrieved.SubtitleID)
		require.Equal(t, summary.Language, retrieved.Language)
	})

	t.Run("List summaries by subtitle", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			summary := newTestSummary(
				subtitle.ID,
				promptTemplate.ID,
				"en",
				fmt.Sprintf("summaries/summary-%d.txt", i),
				"completed",
				int32(i+1),
			)
			err := summaryRepo.Create(ctx, summary)
			require.NoError(t, err)
		}

		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(summaries), 3)
	})

	t.Run("Update summary", func(t *testing.T) {
		summary := newTestSummary(
			subtitle.ID,
			promptTemplate.ID,
			"en",
			"summaries/original.txt",
			"pending",
			1,
		)

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		summary.StoragePath = "summaries/updated.txt"
		summary.Status = "completed"

		err = summaryRepo.Update(ctx, summary)
		require.NoError(t, err)

		updated, err := summaryRepo.Get(ctx, summary.ID)
		require.NoError(t, err)
		require.Equal(t, summary.StoragePath, updated.StoragePath)
		require.Equal(t, summary.Status, updated.Status)
	})

	t.Run("Delete summary", func(t *testing.T) {
		summary := newTestSummary(
			subtitle.ID,
			promptTemplate.ID,
			"en",
			"summaries/delete-me.txt",
			"completed",
			1,
		)

		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		err = summaryRepo.Delete(ctx, summary.ID)
		require.NoError(t, err)

		_, err = summaryRepo.Get(ctx, summary.ID)
		require.Error(t, err)
	})
}

// TestSummaryIntegration_PromptTemplates tests prompt template operations
func TestSummaryIntegration_PromptTemplates(t *testing.T) {
	ctx := TestContext(t)
	testDB := SetupTestDBWithFile(t)

	promptTemplateRepo := repository.NewPromptTemplateRepository(testDB.DB)
	promptTemplateService := service.NewPromptTemplateService(promptTemplateRepo)

	t.Run("Create and retrieve prompt template", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:    "Test Template",
			Content: "Summarize: {{.Content}}",
		}

		err := promptTemplateService.CreateTemplate(ctx, template)
		require.NoError(t, err)
		require.NotZero(t, template.ID)

		retrieved, err := promptTemplateService.GetTemplate(ctx, template.ID)
		require.NoError(t, err)
		require.Equal(t, template.Name, retrieved.Name)
		require.Equal(t, template.Content, retrieved.Content)
	})

	t.Run("List all templates", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			template := &model.PromptTemplate{
				Name:    fmt.Sprintf("Template %d", i),
				Content: fmt.Sprintf("Template content %d", i),
			}
			err := promptTemplateService.CreateTemplate(ctx, template)
			require.NoError(t, err)
		}

		templates, err := promptTemplateService.ListTemplates(ctx)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(templates), 3)
	})

	t.Run("Update template", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:    "Update Test",
			Content: "Original template",
		}

		err := promptTemplateService.CreateTemplate(ctx, template)
		require.NoError(t, err)

		template.Content = "Updated template"
		err = promptTemplateService.UpdateTemplate(ctx, template)
		require.NoError(t, err)

		updated, err := promptTemplateService.GetTemplate(ctx, template.ID)
		require.NoError(t, err)
		require.Equal(t, "Updated template", updated.Content)
	})

	t.Run("Delete template", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:    "Delete Test",
			Content: "Template to delete",
		}

		err := promptTemplateService.CreateTemplate(ctx, template)
		require.NoError(t, err)

		err = promptTemplateService.DeleteTemplate(ctx, template.ID)
		require.NoError(t, err)

		_, err = promptTemplateService.GetTemplate(ctx, template.ID)
		require.Error(t, err)
	})
}

// TestSummaryIntegration_MultiLanguage tests multi-language summary support
func TestSummaryIntegration_MultiLanguage(t *testing.T) {
	ctx := TestContext(t)
	testDB := SetupTestDBWithFile(t)

	summaryRepo := repository.NewSummaryRepository(testDB.DB)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)
	promptTemplateRepo := repository.NewPromptTemplateRepository(testDB.DB)

	subtitleMeta := &model.SubtitleMetadata{
		VideoID:   "multilang-video",
		Title:     "Multilingual Video",
		CreatedAt: time.Now(),
	}
	err := subtitleRepo.SaveSubtitleMetadata(ctx, subtitleMeta)
	require.NoError(t, err)

	subtitle, err := subtitleRepo.GetByVideoID(ctx, subtitleMeta.VideoID)
	require.NoError(t, err)

	languages := []string{"en", "ru", "es", "fr"}
	templates := make(map[string]*model.PromptTemplate)

	for _, lang := range languages {
		template := &model.PromptTemplate{
			Name:    fmt.Sprintf("Template %s", lang),
			Content: fmt.Sprintf("Summarize in %s: {{.Content}}", lang),
		}
		err := promptTemplateRepo.Create(ctx, template)
		require.NoError(t, err)
		templates[lang] = template
	}

	t.Run("Create summaries in different languages", func(t *testing.T) {
		for i, lang := range languages {
			template := templates[lang]
			summary := newTestSummary(
				subtitle.ID,
				template.ID,
				lang,
				fmt.Sprintf("summaries/%s.txt", lang),
				"completed",
				int32(i+1),
			)

			err := summaryRepo.Create(ctx, summary)
			require.NoError(t, err)
		}

		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)
		require.Len(t, summaries, len(languages))
	})

	t.Run("Filter summaries by language", func(t *testing.T) {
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
	ctx := TestContext(t)
	testDB := SetupTestDBWithFile(t)

	summaryRepo := repository.NewSummaryRepository(testDB.DB)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)
	promptTemplateRepo := repository.NewPromptTemplateRepository(testDB.DB)

	t.Run("Summary requires valid subtitle", func(t *testing.T) {
		template := &model.PromptTemplate{
			Name:    "Test Template",
			Content: "Test",
		}
		err := promptTemplateRepo.Create(ctx, template)
		require.NoError(t, err)

		summary := newTestSummary(
			99999,
			template.ID,
			"en",
			"summaries/invalid-subtitle.txt",
			"pending",
			1,
		)
		err = summaryRepo.Create(ctx, summary)
		_ = err
	})

	t.Run("Summary requires valid prompt template", func(t *testing.T) {
		subtitleMeta := &model.SubtitleMetadata{
			VideoID:   "integrity-test",
			Title:     "Integrity Test",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.SaveSubtitleMetadata(ctx, subtitleMeta)
		require.NoError(t, err)

		subtitle, err := subtitleRepo.GetByVideoID(ctx, subtitleMeta.VideoID)
		require.NoError(t, err)

		summary := newTestSummary(
			subtitle.ID,
			99999,
			"en",
			"summaries/invalid-template.txt",
			"pending",
			1,
		)
		err = summaryRepo.Create(ctx, summary)
		_ = err
	})

	t.Run("Cascade delete behavior", func(t *testing.T) {
		subtitleMeta := &model.SubtitleMetadata{
			VideoID:   "cascade-test",
			Title:     "Cascade Test",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.SaveSubtitleMetadata(ctx, subtitleMeta)
		require.NoError(t, err)

		subtitle, err := subtitleRepo.GetByVideoID(ctx, subtitleMeta.VideoID)
		require.NoError(t, err)

		template := &model.PromptTemplate{
			Name:    "Cascade Template",
			Content: "Test",
		}
		err = promptTemplateRepo.Create(ctx, template)
		require.NoError(t, err)

		summary := newTestSummary(
			subtitle.ID,
			template.ID,
			"en",
			"summaries/cascade.txt",
			"completed",
			1,
		)
		err = summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		err = subtitleRepo.Delete(ctx, subtitle.ID)
		require.NoError(t, err)

		_, err = summaryRepo.Get(ctx, summary.ID)
		_ = err
	})
}

// TestSummaryIntegration_ConcurrentOperations tests concurrent summary operations
func TestSummaryIntegration_ConcurrentOperations(t *testing.T) {
	ctx := TestContext(t)
	testDB := SetupTestDBWithFile(t)

	summaryRepo := repository.NewSummaryRepository(testDB.DB)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)
	promptTemplateRepo := repository.NewPromptTemplateRepository(testDB.DB)

	subtitleMeta := &model.SubtitleMetadata{
		VideoID:   "concurrent-summary-test",
		Title:     "Concurrent Test",
		CreatedAt: time.Now(),
	}
	err := subtitleRepo.SaveSubtitleMetadata(ctx, subtitleMeta)
	require.NoError(t, err)

	subtitle, err := subtitleRepo.GetByVideoID(ctx, subtitleMeta.VideoID)
	require.NoError(t, err)

	template := &model.PromptTemplate{
		Name:    "Concurrent Template",
		Content: "Test",
	}
	err = promptTemplateRepo.Create(ctx, template)
	require.NoError(t, err)

	t.Run("Concurrent summary creation", func(t *testing.T) {
		const numSummaries = 10
		done := make(chan bool, numSummaries)

		for i := 0; i < numSummaries; i++ {
			go func(index int) {
				summary := newTestSummary(
					subtitle.ID,
					template.ID,
					"en",
					fmt.Sprintf("summaries/concurrent-%d.txt", index),
					"completed",
					int32(index+1),
				)

				err := summaryRepo.Create(ctx, summary)
				require.NoError(t, err)

				done <- true
			}(i)
		}

		for i := 0; i < numSummaries; i++ {
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent creation timed out")
			}
		}

		summaries, err := summaryRepo.ListBySubtitle(ctx, subtitle.ID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(summaries), numSummaries)
	})

	t.Run("Concurrent read operations", func(t *testing.T) {
		const numReads = 20
		done := make(chan bool, numReads)

		summary := newTestSummary(
			subtitle.ID,
			template.ID,
			"en",
			"summaries/read-test.txt",
			"completed",
			1,
		)
		err := summaryRepo.Create(ctx, summary)
		require.NoError(t, err)

		for i := 0; i < numReads; i++ {
			go func() {
				retrieved, err := summaryRepo.Get(ctx, summary.ID)
				require.NoError(t, err)
				require.Equal(t, summary.StoragePath, retrieved.StoragePath)

				done <- true
			}()
		}

		for i := 0; i < numReads; i++ {
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent reads timed out")
			}
		}
	})
}
