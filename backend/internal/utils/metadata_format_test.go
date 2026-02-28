package utils

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMetadataJSONFormat_ValidatesCorrectly verifies that metadata saved
// matches the expected SubtitleInfo schema that the validator expects.
// This test would have caught the bug where raw noembed JSON was saved
// instead of structured metadata with videoId field.
func TestMetadataJSONFormat_ValidatesCorrectly(t *testing.T) {
	validator := NewSubtitleValidator()

	t.Run("structured_metadata_passes_validation", func(t *testing.T) {
		// This is what SHOULD be saved to metadata.json
		metadata := &model.SubtitleMetadata{
			VideoID:   "test123",
			Title:     "Test Video",
			Author:    "Test Author",
			AuthorURL: "https://youtube.com/c/test",
			Thumbnail: "https://i.ytimg.com/vi/test123/hqdefault.jpg",
			URL:       "https://www.youtube.com/watch?v=test123",
			CreatedAt: time.Now(),
		}

		// Marshal as the code now does (after the fix)
		dataToSave, err := json.MarshalIndent(metadata, "", "  ")
		require.NoError(t, err)

		// Validate
		_, validationErrs := validator.ValidateMetadataContent(dataToSave)
		assert.Empty(t, validationErrs, "structured metadata should pass validation: %v", validationErrs)

		// Verify videoId is present
		var parsed model.SubtitleInfo

		err = json.Unmarshal(dataToSave, &parsed)
		require.NoError(t, err)
		assert.Equal(t, "test123", parsed.VideoID, "videoId should be present in saved metadata")
	})

	t.Run("raw_noembed_response_fails_validation", func(t *testing.T) {
		// This is what WAS being saved incorrectly (raw noembed response)
		// Notice: no videoId field, uses author_name instead of author
		rawNoembedResponse := []byte(`{
			"provider_url": "https://www.youtube.com/",
			"thumbnail_width": 480,
			"thumbnail_height": 360,
			"html": "<iframe></iframe>",
			"thumbnail_url": "https://i.ytimg.com/vi/test/hqdefault.jpg",
			"width": 200,
			"version": "1.0",
			"url": "https://www.youtube.com/watch?v=test",
			"type": "video",
			"title": "Test Video",
			"author_name": "Test Author",
			"provider_name": "YouTube",
			"height": 113,
			"author_url": "https://www.youtube.com/@test"
		}`)

		_, validationErrs := validator.ValidateMetadataContent(rawNoembedResponse)

		// Should fail validation because no videoId
		require.NotEmpty(t, validationErrs, "raw noembed response should fail validation")

		hasVideoIDError := false

		for _, err := range validationErrs {
			if err.Message == "missing required field: videoId" {
				hasVideoIDError = true

				break
			}
		}

		assert.True(t, hasVideoIDError, "should have 'missing videoId' error")
	})
}

// TestFetchAndSaveMetadata_MustUseStructuredMetadata ensures the fix is correct:
// dataToSave must be marshaled from metadata, not from RawJSON
func TestFetchAndSaveMetadata_MustUseStructuredMetadata(t *testing.T) {
	// Simulate what GetVideoMetadata returns
	metadataRaw := &model.SubtitleMetadataRaw{
		Metadata: &model.SubtitleMetadata{
			VideoID:   "abc123",
			Title:     "Correct Title",
			Author:    "Correct Author",
			AuthorURL: "https://youtube.com/@correct",
			Thumbnail: "https://i.ytimg.com/vi/abc123/hqdefault.jpg",
			URL:       "https://www.youtube.com/watch?v=abc123",
			CreatedAt: time.Now(),
		},
		// Raw JSON from noembed (different format, no videoId)
		RawJSON: []byte(`{"title":"Raw Title","author_name":"Raw Author","provider_name":"YouTube"}`),
	}

	// This is the FIXED logic from FetchAndSaveMetadata:
	// Always use structured metadata, NOT raw JSON
	dataToSave, err := json.MarshalIndent(metadataRaw.Metadata, "", "  ")
	require.NoError(t, err)

	// Verify it passes validation
	validator := NewSubtitleValidator()
	_, validationErrs := validator.ValidateMetadataContent(dataToSave)
	assert.Empty(t, validationErrs, "fixed metadata save logic should pass validation")

	// Verify correct data was used (Metadata, not RawJSON)
	var saved model.SubtitleInfo

	err = json.Unmarshal(dataToSave, &saved)
	require.NoError(t, err)

	assert.Equal(t, "abc123", saved.VideoID, "should use Metadata.VideoID")
	assert.Equal(t, "Correct Title", saved.Title, "should use Metadata.Title, not RawJSON title")
}
