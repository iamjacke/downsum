package worker

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// Мок для SubtitleContentServiceInterface
//
//goland:noinspection GoNameStartsWithPackageName
type MockSubtitleContentService struct {
	mock.Mock
}

func (m *MockSubtitleContentService) GetSubtitleContent(ctx context.Context, videoID string, format string) ([]byte, error) {
	args := m.Called(ctx, videoID, format)
	return args.Get(0).([]byte), args.Error(1)
}
func (m *MockSubtitleContentService) GetSubtitleMetadata(ctx context.Context, videoID string) (map[string]interface{}, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}
func (m *MockSubtitleContentService) DeleteSubtitleContent(ctx context.Context, videoID string) error {
	args := m.Called(ctx, videoID)
	return args.Error(0)
}
func (m *MockSubtitleContentService) DownloadAndSaveSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	args := m.Called(ctx, videoID, format)
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockSubtitleContentService) GetSubtitleGoOutput(ctx context.Context, videoID string) (*service.PyOutput, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(*service.PyOutput), args.Error(1)
}

func (m *MockSubtitleContentService) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*service.PyOutput, error) {
	args := m.Called(ctx, videoID, maxRetries)
	return args.Get(0).(*service.PyOutput), args.Error(1)
}

func (m *MockSubtitleContentService) GetSubtitlePyOutput(ctx context.Context, videoID string) (*service.PyOutput, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(*service.PyOutput), args.Error(1)
}

// Satisfy updated interface by delegating retry to the existing expectation
func (m *MockSubtitleContentService) GetSubtitlePyOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*service.PyOutput, error) {
	return m.GetSubtitlePyOutput(ctx, videoID)
}

func (m *MockSubtitleContentService) DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *service.PyOutput) ([]byte, error) {
	args := m.Called(ctx, videoID, format, pyOut)
	return args.Get(0).([]byte), args.Error(1)
}

// Вспомогательный тип для мокирования SaveMetadata у реального StorageService

type StorageServiceWithMockedSaveMetadata struct {
	*storage.StorageService
	mock.Mock
}

func (m *StorageServiceWithMockedSaveMetadata) SaveMetadata(videoID string, metadata []byte) error {
	args := m.Called(videoID, metadata)
	return args.Error(0)
}

func TestHandleFetchTask_FullFlow(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

	// Создаем временную директорию и симлинк data/storage -> tempDir
	tempDir := t.TempDir()
	cwd, _ := os.Getwd()
	dataDir := filepath.Join(cwd, "data")
	storageDir := filepath.Join(dataDir, "storage")
	_ = os.MkdirAll(dataDir, 0755)
	_ = os.RemoveAll(storageDir)
	_ = os.Symlink(tempDir, storageDir)

	storageSvc := storage.NewStorageService(logger)

	statusService := service.NewStatusService(logger, nil)
	stateManager := service.NewSubtitleStateManager(statusService)

	videoID := "Gw2X5DibXQ8"
	title := "Test Video Title"

	// Ожидания моков
	mockSubtitleSvc.On("GetSubtitleGoOutputWithRetry", mock.Anything, videoID, 3).Return(&service.PyOutput{Title: title, Token: "test-token"}, nil).Once()
	mockSubtitleSvc.On("DownloadAndSaveSubtitleWithPyOut", mock.Anything, videoID, "txt", mock.AnythingOfType("*service.PyOutput")).Return([]byte("txt content"), nil).Once()
	mockSubtitleSvc.On("DownloadAndSaveSubtitleWithPyOut", mock.Anything, videoID, "srt", mock.AnythingOfType("*service.PyOutput")).Return([]byte("srt content"), nil).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, storageSvc, stateManager)

	task := &Task{
		Type: "fetch_subtitle",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleFetchTask(context.Background(), task)
	assert.NoError(t, err)

	// Проверяем, что состояние обновилось на completed
	progress := stateManager.GetState(videoID)
	assert.Equal(t, service.StateCompleted, progress.State)
	assert.Equal(t, uint8(100), progress.Progress)

	mockSubtitleSvc.AssertExpectations(t)
}
