package tests

import (
	"context"

	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/worker"
	"github.com/stretchr/testify/mock"
)

type MockSubtitleService struct {
	mock.Mock
}

func (m *MockSubtitleService) GetSubtitleContent(videoID, format string) ([]byte, error) {
	args := m.Called(videoID, format)
	val := args.Get(0)
	if val == nil {
		return nil, args.Error(1)
	}
	return val.([]byte), args.Error(1)
}

func (m *MockSubtitleService) DeleteSubtitleContent(videoID string) error {
	args := m.Called(videoID)
	return args.Error(0)
}

func (m *MockSubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	return nil
}

func (m *MockSubtitleService) DeleteSubtitle(ctx context.Context, id string) error {
	return nil
}

func (m *MockSubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	return nil, nil
}

func (m *MockSubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	return nil, nil
}

func (m *MockSubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	return false
}

func (m *MockSubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	return nil
}

func (m *MockSubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	return nil, nil
}

type MockPool struct {
	mock.Mock
}

func (m *MockPool) SubmitTask(task *worker.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockPool) Start()        { m.Called() }
func (m *MockPool) GracefulStop() { m.Called() }
