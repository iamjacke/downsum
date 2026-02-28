package tests

import (
	"context"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/worker"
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

func (m *MockSubtitleService) CreateSubtitle(_ context.Context, _ *model.Subtitle) error {
	return nil
}

func (m *MockSubtitleService) DeleteSubtitle(_ context.Context, _ string) error {
	return nil
}

func (m *MockSubtitleService) GetSubtitleByID(_ context.Context, _ string) (*model.Subtitle, error) {
	return nil, nil
}

func (m *MockSubtitleService) GetSubtitles(_ context.Context) ([]*model.Subtitle, error) {
	return nil, nil
}

func (m *MockSubtitleService) HasSubtitles(_ context.Context, _ string) bool {
	return false
}

func (m *MockSubtitleService) UpdateSubtitle(_ context.Context, _ *model.Subtitle) error {
	return nil
}

func (m *MockSubtitleService) GetSubtitle(_ context.Context, _ string) (*model.Subtitle, error) {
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
