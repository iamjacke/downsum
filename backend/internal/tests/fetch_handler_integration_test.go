package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/Jacke/downsub/internal/app"
	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/service"
	"github.com/Jacke/downsub/internal/worker"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

func TestFetchHandler_success(t *testing.T) {
	// --- Setup ---
	videoID := "dQw4w9WgXcQ"

	// Initialize i18n bundle
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)
	bundle.MustLoadMessageFile("internal/prompts/translations/active.en.yaml")
	bundle.MustLoadMessageFile("internal/prompts/translations/active.ru.yaml")
	bundle.MustLoadMessageFile("internal/prompts/translations/active.es.yaml")

	// Create test app
	logger, _ := zap.NewDevelopment()
	mockSvc := new(FetchMockSubtitleService)
	mockContentSvc := new(MockSubtitleContentService)
	mockPool := new(MockPool)
	mockStateManager := service.NewSubtitleStateManager()
	mockSummaryService := new(MockSummaryService)
	appInstance := app.NewApp(logger, mockSvc, mockContentSvc, mockStateManager, mockPool, bundle, mockSummaryService)

	// Setup mock expectations
	mockPool.On("SubmitTask", mock.MatchedBy(func(task *worker.Task) bool {
		return task.Type == string(worker.TaskTypeFetch) && task.Data.(map[string]interface{})["videoID"] == videoID
	})).Return(nil)

	// Prepare request
	reqBody := map[string]string{"video_id": videoID}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/subtitles/fetch", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	// --- Execute handler ---
	router := appInstance.SetupRouter()
	router.ServeHTTP(rec, req)

	// --- Validate response ---
	res := rec.Result()
	defer res.Body.Close()
	assert.Equal(t, http.StatusAccepted, res.StatusCode)

	var output map[string]interface{}
	err := json.NewDecoder(res.Body).Decode(&output)
	require.NoError(t, err)

	assert.Equal(t, "Task submitted", output["message"])
	assert.Contains(t, output["task_id"], "fetch_"+videoID)

	// Verify mock expectations
	mockPool.AssertExpectations(t)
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

func (m *MockSummaryService) GetSummary(ctx context.Context, id int64) (*model.Summary, error) {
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

func (m *MockSummaryService) DeleteSummary(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSummaryService) RegenerateSummary(ctx context.Context, summaryID int64) (*model.Summary, error) {
	args := m.Called(ctx, summaryID)
	return args.Get(0).(*model.Summary), args.Error(1)
}

// MockSubtitleContentService is a mock implementation of service.SubtitleContentServiceInterface
type MockSubtitleContentService struct {
	mock.Mock
}

// implement required methods for the interface (empty for now)
