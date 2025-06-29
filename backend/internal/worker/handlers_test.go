package worker

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jacke/downsum/internal/model"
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

	serviceInstance := storage.NewStorageService(logger)
	mockStorageSvc := &StorageServiceWithMockedSaveMetadata{StorageService: serviceInstance}

	statusService := service.NewStatusService(logger, nil)
	stateManager := service.NewSubtitleStateManager(statusService)

	videoID := "Gw2X5DibXQ8"
	title := "Test Video Title"

	tokenAndTitle := []byte(title)

	// Ожидания моков
	mockSubtitleSvc.On("DownloadAndSaveSubtitle", mock.Anything, videoID, "txt").Return(tokenAndTitle, nil).Once()
	mockSubtitleSvc.On("DownloadAndSaveSubtitle", mock.Anything, videoID, "srt").Return([]byte("srt content"), nil).Once()
	mockStorageSvc.On("SaveMetadata", videoID, mock.AnythingOfType("[]uint8")).Return(nil).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, mockStorageSvc.StorageService, stateManager)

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

	// Проверяем, что SaveMetadata был вызван с корректным title
	mockStorageSvc.AssertCalled(t, "SaveMetadata", videoID, mock.MatchedBy(func(md []byte) bool {
		var info model.SubtitleInfo
		if err := json.Unmarshal(md, &info); err != nil {
			return false
		}
		return info.VideoID == videoID && info.Title == title
	}))

	mockSubtitleSvc.AssertExpectations(t)
	mockStorageSvc.AssertExpectations(t)
}
