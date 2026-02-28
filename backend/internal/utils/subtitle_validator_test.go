package utils

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockStorage is a mock implementation of StorageReader
type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) Get(ctx context.Context, path string) ([]byte, error) {
	args := m.Called(ctx, path)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockStorage) Exists(ctx context.Context, path string) (bool, error) {
	args := m.Called(ctx, path)
	return args.Bool(0), args.Error(1)
}

func TestSubtitleValidator_ValidateSubtitleContent(t *testing.T) {
	validator := NewSubtitleValidator()

	tests := []struct {
		name     string
		content  []byte
		filename string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid content with multiple words",
			content:  []byte("Hello world this is a test"),
			filename: "subtitle.txt",
			wantErr:  false,
		},
		{
			name:     "empty content",
			content:  []byte{},
			filename: "subtitle.txt",
			wantErr:  true,
			errMsg:   "file is empty",
		},
		{
			name:     "content with only one word",
			content:  []byte("Hello"),
			filename: "subtitle.txt",
			wantErr:  true,
			errMsg:   "minimum required: 2",
		},
		{
			name:     "content with BOM",
			content:  append([]byte("\xef\xbb\xbf"), []byte("Hello world")...),
			filename: "subtitle.txt",
			wantErr:  false,
		},
		{
			name:     "invalid UTF-8",
			content:  []byte{0xff, 0xfe, 0x00, 0x01},
			filename: "subtitle.txt",
			wantErr:  true,
			errMsg:   "not valid UTF-8",
		},
		{
			name:     "SRT content with timestamps",
			content:  []byte("1\n00:00:01,000 --> 00:00:05,000\nHello world\n\n2\n00:00:06,000 --> 00:00:10,000\nThis is a test"),
			filename: "subtitle.srt",
			wantErr:  false,
		},
		{
			name:     "content with only pure numbers",
			content:  []byte("123 456"),
			filename: "subtitle.txt",
			wantErr:  true,
			errMsg:   "minimum required: 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := validator.ValidateSubtitleContent(tt.content, tt.filename)
			if tt.wantErr {
				assert.NotEmpty(t, errs, "expected validation errors")

				if tt.errMsg != "" {
					found := false

					for _, err := range errs {
						if assert.Contains(t, err.Message, tt.errMsg) {
							found = true

							break
						}
					}

					assert.True(t, found, "expected error message containing: %s", tt.errMsg)
				}
			} else {
				assert.Empty(t, errs, "expected no validation errors")
			}
		})
	}
}

func TestSubtitleValidator_ValidateMetadataContent(t *testing.T) {
	validator := NewSubtitleValidator()

	tests := []struct {
		name    string
		content []byte
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid metadata",
			content: []byte(`{"videoId": "abc123", "title": "Test Video"}`),
			wantErr: false,
		},
		{
			name:    "empty content",
			content: []byte{},
			wantErr: true,
			errMsg:  "file is empty",
		},
		{
			name:    "invalid JSON",
			content: []byte(`{invalid json}`),
			wantErr: true,
			errMsg:  "invalid JSON",
		},
		{
			name:    "missing videoId",
			content: []byte(`{"title": "Test Video"}`),
			wantErr: true,
			errMsg:  "missing required field: videoId",
		},
		{
			name:    "missing title",
			content: []byte(`{"videoId": "abc123"}`),
			wantErr: true,
			errMsg:  "missing required field: title",
		},
		{
			name:    "metadata with BOM",
			content: append([]byte("\xef\xbb\xbf"), []byte(`{"videoId": "abc123", "title": "Test"}`)...),
			wantErr: false,
		},
		{
			name:    "metadata with leading garbage",
			content: []byte(`some garbage{"videoId": "abc123", "title": "Test"}`),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata, errs := validator.ValidateMetadataContent(tt.content)
			if tt.wantErr {
				assert.NotEmpty(t, errs, "expected validation errors")

				if tt.errMsg != "" {
					found := false

					for _, err := range errs {
						if assert.Contains(t, err.Message, tt.errMsg) {
							found = true

							break
						}
					}

					assert.True(t, found, "expected error message containing: %s", tt.errMsg)
				}
			} else {
				assert.Empty(t, errs, "expected no validation errors")
				assert.NotNil(t, metadata, "expected metadata to be parsed")
			}
		})
	}
}

func TestSubtitleValidator_ValidateSubtitleFiles(t *testing.T) {
	ctx := context.Background()
	validator := NewSubtitleValidator()
	videoID := "test123"

	t.Run("all files valid", func(t *testing.T) {
		mockStorage := new(MockStorage)

		// Setup expectations
		mockStorage.On("Exists", ctx, "test123/subtitle.txt").Return(true, nil)
		mockStorage.On("Get", ctx, "test123/subtitle.txt").Return([]byte("Hello world"), nil)
		mockStorage.On("Exists", ctx, "test123/subtitle.srt").Return(true, nil)
		mockStorage.On("Get", ctx, "test123/subtitle.srt").Return([]byte("1\n00:00:01,000 --> 00:00:05,000\nHello world"), nil)
		mockStorage.On("Exists", ctx, "test123/metadata.json").Return(true, nil)
		mockStorage.On("Get", ctx, "test123/metadata.json").Return([]byte(`{"videoId": "test123", "title": "Test Video"}`), nil)

		result := validator.ValidateSubtitleFiles(ctx, mockStorage, videoID)

		assert.True(t, result.IsValid())
		assert.Empty(t, result.Errors)
		assert.NotNil(t, result.Metadata)
		mockStorage.AssertExpectations(t)
	})

	t.Run("missing subtitle.txt", func(t *testing.T) {
		mockStorage := new(MockStorage)

		mockStorage.On("Exists", ctx, "test123/subtitle.txt").Return(false, nil)
		mockStorage.On("Exists", ctx, "test123/subtitle.srt").Return(true, nil)
		mockStorage.On("Get", ctx, "test123/subtitle.srt").Return([]byte("Hello world"), nil)
		mockStorage.On("Exists", ctx, "test123/metadata.json").Return(true, nil)
		mockStorage.On("Get", ctx, "test123/metadata.json").Return([]byte(`{"videoId": "test123", "title": "Test"}`), nil)

		result := validator.ValidateSubtitleFiles(ctx, mockStorage, videoID)

		assert.False(t, result.IsValid())
		assert.Len(t, result.Errors, 1)
		assert.Equal(t, "subtitle.txt", result.Errors[0].Field)
		assert.Contains(t, result.Errors[0].Message, "does not exist")
		mockStorage.AssertExpectations(t)
	})

	t.Run("all files missing", func(t *testing.T) {
		mockStorage := new(MockStorage)

		mockStorage.On("Exists", ctx, "test123/subtitle.txt").Return(false, nil)
		mockStorage.On("Exists", ctx, "test123/subtitle.srt").Return(false, nil)
		mockStorage.On("Exists", ctx, "test123/metadata.json").Return(false, nil)

		result := validator.ValidateSubtitleFiles(ctx, mockStorage, videoID)

		assert.False(t, result.IsValid())
		assert.Len(t, result.Errors, 3)
		mockStorage.AssertExpectations(t)
	})
}

func TestCountWords(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected int
	}{
		{"empty string", "", 0},
		{"single word", "hello", 1},
		{"multiple words", "hello world test", 3},
		{"pure numbers only", "123 456 789", 0},
		{"mixed content", "Hello 123 world", 2},
		{"text with punctuation", "Hello, world! How are you?", 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := countWords(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsMeaningfulWord(t *testing.T) {
	tests := []struct {
		word     string
		expected bool
	}{
		{"hello", true},
		{"world", true},
		{"123", false},
		{"456", false},
		{"-->", true},    // Contains non-digit after trimming, so true
		{"", false},
		{"abc123", true}, // Mixed alphanumeric is meaningful
		{"test", true},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			result := isMeaningfulWord(tt.word)
			assert.Equal(t, tt.expected, result)
		})
	}
}
