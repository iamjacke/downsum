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

func (m *MockSubtitleContentService) ValidateSubtitleFiles(ctx context.Context, videoID string) error {
	args := m.Called(ctx, videoID)
	return args.Error(0)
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
	mockSubtitleSvc.On("DownloadAndSaveSubtitleWithPyOut", mock.Anything, videoID, "txt", mock.AnythingOfType("*model.PyOutput")).Return([]byte("txt content"), nil).Once()
	mockSubtitleSvc.On("DownloadAndSaveSubtitleWithPyOut", mock.Anything, videoID, "srt", mock.AnythingOfType("*model.PyOutput")).Return([]byte("srt content"), nil).Once()
	mockSubtitleSvc.On("ValidateSubtitleFiles", mock.Anything, videoID).Return(nil).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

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

func TestHandleFetchTask_InvalidPayload(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)
	storageSvc := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, nil)
	stateManager := service.NewSubtitleStateManager(statusService)

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	tests := []struct {
		name    string
		task    *Task
		wantErr bool
		errMsg  string
	}{
		{
			name: "invalid_payload_type",
			task: &Task{
				Type: "fetch_subtitle",
				Data: "invalid_string_data",
			},
			wantErr: true,
			errMsg:  "unsupported payload type",
		},
		{
			name: "nil_data",
			task: &Task{
				Type: "fetch_subtitle",
				Data: nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handlers.HandleFetchTask(context.Background(), tt.task)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestHandleFetchTask_DownloadError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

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

	videoID := "error_video"

	// Mock GetSubtitleGoOutputWithRetry to return error
	mockSubtitleSvc.On("GetSubtitleGoOutputWithRetry", mock.Anything, videoID, 3).
		Return((*service.PyOutput)(nil), assert.AnError).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "fetch_subtitle",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleFetchTask(context.Background(), task)
	assert.Error(t, err)

	// Verify state is error
	progress := stateManager.GetState(videoID)
	assert.Equal(t, service.StateError, progress.State)

	mockSubtitleSvc.AssertExpectations(t)
}

func TestHandleFetchTask_PartialDownloadFailure(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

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

	videoID := "partial_fail_video"

	// Mock successful fetch but one format fails
	mockSubtitleSvc.On("GetSubtitleGoOutputWithRetry", mock.Anything, videoID, 3).
		Return(&service.PyOutput{Title: "Test", Token: "token"}, nil).Once()
	mockSubtitleSvc.On("DownloadAndSaveSubtitleWithPyOut", mock.Anything, videoID, "txt", mock.Anything).
		Return([]byte("content"), nil).Once()
	mockSubtitleSvc.On("DownloadAndSaveSubtitleWithPyOut", mock.Anything, videoID, "srt", mock.Anything).
		Return([]byte{}, assert.AnError).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "fetch_subtitle",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleFetchTask(context.Background(), task)
	assert.Error(t, err)

	// Verify state is error due to partial failure
	progress := stateManager.GetState(videoID)
	assert.Equal(t, service.StateError, progress.State)

	mockSubtitleSvc.AssertExpectations(t)
}

func TestHandleSummaryTask_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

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

	videoID := "summary_video"
	summaryContent := []byte("This is a test summary")

	mockSubtitleSvc.On("GetSubtitleContent", mock.Anything, videoID, "summary").
		Return(summaryContent, nil).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "summary",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleSummaryTask(context.Background(), task)
	assert.NoError(t, err)

	// Verify state is completed
	progress := stateManager.GetState(videoID)
	assert.Equal(t, service.StateCompleted, progress.State)
	assert.Equal(t, uint8(100), progress.Progress)

	mockSubtitleSvc.AssertExpectations(t)
}

func TestHandleSummaryTask_InvalidPayload(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)
	storageSvc := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, nil)
	stateManager := service.NewSubtitleStateManager(statusService)

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "summary",
		Data: "invalid_data",
	}

	err := handlers.HandleSummaryTask(context.Background(), task)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported payload type")
}

func TestHandleSummaryTask_GetContentError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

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

	videoID := "summary_error_video"

	mockSubtitleSvc.On("GetSubtitleContent", mock.Anything, videoID, "summary").
		Return([]byte{}, assert.AnError).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "summary",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleSummaryTask(context.Background(), task)
	assert.Error(t, err)

	// Verify state is error
	progress := stateManager.GetState(videoID)
	assert.Equal(t, service.StateError, progress.State)

	mockSubtitleSvc.AssertExpectations(t)
}

func TestHandleDeleteTask_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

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

	videoID := "delete_video"

	mockSubtitleSvc.On("DeleteSubtitleContent", mock.Anything, videoID).
		Return(nil).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "delete",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleDeleteTask(context.Background(), task)
	assert.NoError(t, err)

	mockSubtitleSvc.AssertExpectations(t)
}

func TestHandleDeleteTask_InvalidPayload(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)
	storageSvc := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, nil)
	stateManager := service.NewSubtitleStateManager(statusService)

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "delete",
		Data: []string{"invalid"},
	}

	err := handlers.HandleDeleteTask(context.Background(), task)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported payload type")
}

func TestHandleDeleteTask_DeleteError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)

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

	videoID := "delete_error_video"

	mockSubtitleSvc.On("DeleteSubtitleContent", mock.Anything, videoID).
		Return(assert.AnError).Once()

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	task := &Task{
		Type: "delete",
		Data: map[string]interface{}{"videoID": videoID},
	}

	err := handlers.HandleDeleteTask(context.Background(), task)
	assert.Error(t, err)

	mockSubtitleSvc.AssertExpectations(t)
}

func TestNewTaskHandlers(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockSubtitleSvc := new(MockSubtitleContentService)
	storageSvc := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, nil)
	stateManager := service.NewSubtitleStateManager(statusService)

	handlers := NewTaskHandlers(logger, mockSubtitleSvc, nil, nil, nil, storageSvc, stateManager, nil)

	assert.NotNil(t, handlers)
	assert.NotNil(t, handlers.logger)
	assert.NotNil(t, handlers.subtitleTasks)
}
