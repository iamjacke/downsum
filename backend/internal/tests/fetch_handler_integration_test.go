package tests

import (
	"context"
	"os/exec"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/mock"
)

func TestFetchHandler_success(t *testing.T) {
	t.Skip("Test disabled until app package is implemented")
}

// --- Helpers below ---

var execCommand = exec.Command

func fakeCmd(output string) *exec.Cmd {
	script := `
		import sys, json
		sys.stdout.write("""` + output + `""")
	`
	return exec.Command("python3", "-c", script)
}

// FetchMockSubtitleService is a mock implementation of service.SubtitleServiceInterface
type FetchMockSubtitleService struct {
	mock.Mock
}

func (m *FetchMockSubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*model.Subtitle), args.Error(1)
}

func (m *FetchMockSubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *FetchMockSubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *FetchMockSubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	args := m.Called(ctx, subtitle)
	return args.Error(0)
}

func (m *FetchMockSubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	args := m.Called(ctx, subtitle)
	return args.Error(0)
}

func (m *FetchMockSubtitleService) DeleteSubtitle(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *FetchMockSubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	args := m.Called(ctx, videoID)
	return args.Bool(0)
}

// MockSummaryService is a mock implementation of service.SummaryServiceInterface
type MockSummaryService struct {
	mock.Mock
}

func (m *MockSummaryService) GenerateSummary(ctx context.Context, subtitleID int64, language string, promptTemplateID int64, content string) (*model.Summary, error) {
	args := m.Called(ctx, subtitleID, language, promptTemplateID, content)
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) GetSummary(ctx context.Context, id string) (*model.Summary, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) GetSummaryBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error) {
	args := m.Called(ctx, subtitleID, templateID)
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	args := m.Called(ctx, subtitleID)
	return args.Get(0).([]*model.Summary), args.Error(1)
}

func (m *MockSummaryService) CreateSummary(ctx context.Context, summary *model.Summary) error {
	args := m.Called(ctx, summary)
	return args.Error(0)
}

func (m *MockSummaryService) UpdateSummary(ctx context.Context, summary *model.Summary) error {
	args := m.Called(ctx, summary)
	return args.Error(0)
}

func (m *MockSummaryService) DeleteSummary(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSummaryService) RegenerateSummary(ctx context.Context, summaryID string) (*model.Summary, error) {
	args := m.Called(ctx, summaryID)
	return args.Get(0).(*model.Summary), args.Error(1)
}

// MockSubtitleContentService is a mock implementation of service.SubtitleContentServiceInterface
type MockSubtitleContentService struct {
	mock.Mock
}

// implement required methods for the interface (empty for now)
