package service

import (
	"sync"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestNewSubtitleStateManager(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	assert.NotNil(t, stateManager)
	assert.NotNil(t, stateManager.statusService)
}

func TestSubtitleStateManager_SetState(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	tests := []struct {
		name        string
		videoID     string
		state       SubtitleState
		progress    uint8
		err         error
		wantProgress uint8
	}{
		{
			name:        "set_downloading_state",
			videoID:     "test_video_1",
			state:       StateDownloading,
			progress:    10,
			err:         nil,
			wantProgress: 10,
		},
		{
			name:        "set_summarizing_state",
			videoID:     "test_video_2",
			state:       StateSummarizing,
			progress:    50,
			err:         nil,
			wantProgress: 50,
		},
		{
			name:        "set_completed_state",
			videoID:     "test_video_3",
			state:       StateCompleted,
			progress:    100,
			err:         nil,
			wantProgress: 100,
		},
		{
			name:        "set_error_state_with_error",
			videoID:     "test_video_4",
			state:       StateError,
			progress:    0,
			err:         assert.AnError,
			wantProgress: 0,
		},
		{
			name:        "progress_clamped_to_100",
			videoID:     "test_video_5",
			state:       StateCompleted,
			progress:    150,
			err:         nil,
			wantProgress: 100,
		},
		{
			name:        "zero_progress",
			videoID:     "test_video_6",
			state:       StateDownloading,
			progress:    0,
			err:         nil,
			wantProgress: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stateManager.SetState(tt.videoID, tt.state, tt.progress, tt.err)

			// Verify state was set correctly
			result := stateManager.GetState(tt.videoID)
			assert.Equal(t, tt.state, result.State)
			assert.Equal(t, tt.wantProgress, result.Progress)

			if tt.err != nil {
				assert.NotEmpty(t, result.Error)
				assert.Contains(t, result.Error, tt.err.Error())
			} else {
				assert.Empty(t, result.Error)
			}
		})
	}
}

func TestSubtitleStateManager_GetState(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	tests := []struct {
		name      string
		videoID   string
		setState  bool
		state     SubtitleState
		progress  uint8
		wantState SubtitleState
	}{
		{
			name:      "get_existing_downloading_state",
			videoID:   "existing_video",
			setState:  true,
			state:     StateDownloading,
			progress:  50,
			wantState: StateDownloading,
		},
		{
			name:      "get_completed_state",
			videoID:   "completed_video",
			setState:  true,
			state:     StateCompleted,
			progress:  100,
			wantState: StateCompleted,
		},
		{
			name:      "get_error_state",
			videoID:   "error_video",
			setState:  true,
			state:     StateError,
			progress:  0,
			wantState: StateError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setState {
				stateManager.SetState(tt.videoID, tt.state, tt.progress, nil)
			}

			result := stateManager.GetState(tt.videoID)
			assert.Equal(t, tt.wantState, result.State)

			if tt.setState {
				assert.Equal(t, tt.progress, result.Progress)
			}
		})
	}
}

func TestSubtitleStateManager_UpdateProgress(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "progress_test_video"

	// Set initial state
	stateManager.SetState(videoID, StateDownloading, 10, nil)

	tests := []struct {
		name        string
		progress    uint8
		wantProgress uint8
	}{
		{
			name:        "update_progress_to_25",
			progress:    25,
			wantProgress: 25,
		},
		{
			name:        "update_progress_to_50",
			progress:    50,
			wantProgress: 50,
		},
		{
			name:        "update_progress_to_75",
			progress:    75,
			wantProgress: 75,
		},
		{
			name:        "update_progress_to_100",
			progress:    100,
			wantProgress: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stateManager.UpdateProgress(videoID, tt.progress)

			result := stateManager.GetState(videoID)
			assert.Equal(t, tt.wantProgress, result.Progress)
			// State should remain unchanged
			assert.Equal(t, StateDownloading, result.State)
		})
	}
}

func TestSubtitleStateManager_ValidateStateTransition(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	tests := []struct {
		name  string
		from  SubtitleState
		to    SubtitleState
		valid bool
	}{
		// Valid transitions from StateUnknown
		{
			name:  "unknown_to_downloading",
			from:  StateUnknown,
			to:    StateDownloading,
			valid: true,
		},
		{
			name:  "unknown_to_error",
			from:  StateUnknown,
			to:    StateError,
			valid: true,
		},
		{
			name:  "unknown_to_summarizing_invalid",
			from:  StateUnknown,
			to:    StateSummarizing,
			valid: false,
		},
		{
			name:  "unknown_to_completed_invalid",
			from:  StateUnknown,
			to:    StateCompleted,
			valid: false,
		},

		// Valid transitions from StateDownloading
		{
			name:  "downloading_to_summarizing",
			from:  StateDownloading,
			to:    StateSummarizing,
			valid: true,
		},
		{
			name:  "downloading_to_error",
			from:  StateDownloading,
			to:    StateError,
			valid: true,
		},
		{
			name:  "downloading_to_completed_invalid",
			from:  StateDownloading,
			to:    StateCompleted,
			valid: false,
		},
		{
			name:  "downloading_to_unknown_invalid",
			from:  StateDownloading,
			to:    StateUnknown,
			valid: false,
		},

		// Valid transitions from StateSummarizing
		{
			name:  "summarizing_to_completed",
			from:  StateSummarizing,
			to:    StateCompleted,
			valid: true,
		},
		{
			name:  "summarizing_to_error",
			from:  StateSummarizing,
			to:    StateError,
			valid: true,
		},
		{
			name:  "summarizing_to_downloading_invalid",
			from:  StateSummarizing,
			to:    StateDownloading,
			valid: false,
		},
		{
			name:  "summarizing_to_unknown_invalid",
			from:  StateSummarizing,
			to:    StateUnknown,
			valid: false,
		},

		// Valid transitions from StateCompleted
		{
			name:  "completed_to_error",
			from:  StateCompleted,
			to:    StateError,
			valid: true,
		},
		{
			name:  "completed_to_downloading_invalid",
			from:  StateCompleted,
			to:    StateDownloading,
			valid: false,
		},
		{
			name:  "completed_to_summarizing_invalid",
			from:  StateCompleted,
			to:    StateSummarizing,
			valid: false,
		},
		{
			name:  "completed_to_unknown_invalid",
			from:  StateCompleted,
			to:    StateUnknown,
			valid: false,
		},

		// Valid transitions from StateError
		{
			name:  "error_to_downloading",
			from:  StateError,
			to:    StateDownloading,
			valid: true,
		},
		{
			name:  "error_to_completed_invalid",
			from:  StateError,
			to:    StateCompleted,
			valid: false,
		},
		{
			name:  "error_to_summarizing_invalid",
			from:  StateError,
			to:    StateSummarizing,
			valid: false,
		},
		{
			name:  "error_to_unknown_invalid",
			from:  StateError,
			to:    StateUnknown,
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stateManager.ValidateStateTransition(tt.from, tt.to)
			assert.Equal(t, tt.valid, result, "Expected transition from %s to %s to be %v", tt.from, tt.to, tt.valid)
		})
	}
}

func TestSubtitleStateManager_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "concurrent_test_video"
	numGoroutines := 100

	var wg sync.WaitGroup

	// Test concurrent SetState calls
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)

		go func(progress uint8) {
			defer wg.Done()

			stateManager.SetState(videoID, StateDownloading, progress, nil)
		}(uint8(i % 100))
	}

	wg.Wait()

	// Should not panic and should have some valid state
	result := stateManager.GetState(videoID)
	assert.NotNil(t, result)
	assert.Equal(t, StateDownloading, result.State)
}

func TestSubtitleStateManager_ConcurrentUpdateProgress(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "concurrent_progress_test"

	// Set initial state
	stateManager.SetState(videoID, StateDownloading, 0, nil)

	numGoroutines := 50

	var wg sync.WaitGroup

	// Test concurrent UpdateProgress calls
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)

		go func(progress uint8) {
			defer wg.Done()

			stateManager.UpdateProgress(videoID, progress)
		}(uint8(i * 2))
	}

	wg.Wait()

	// Should not panic and should have valid state
	result := stateManager.GetState(videoID)
	assert.NotNil(t, result)
	assert.Equal(t, StateDownloading, result.State)
	assert.LessOrEqual(t, result.Progress, uint8(100))
}

func TestSubtitleStateManager_ConcurrentReadWrite(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "concurrent_rw_test"
	numReaders := 50
	numWriters := 50

	var wg sync.WaitGroup

	// Set initial state
	stateManager.SetState(videoID, StateDownloading, 0, nil)

	// Launch readers
	for i := 0; i < numReaders; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 10; j++ { //nolint:wsl_v5
				_ = stateManager.GetState(videoID) //nolint:wsl_v5

				time.Sleep(time.Millisecond)
			}
		}()
	}

	// Launch writers
	for i := 0; i < numWriters; i++ {
		wg.Add(1)

		go func(idx int) {
			defer wg.Done()

			for j := 0; j < 10; j++ { //nolint:wsl_v5
				stateManager.SetState(videoID, StateDownloading, uint8((idx*10+j)%100), nil)

				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	// Should not panic and should have valid final state
	result := stateManager.GetState(videoID)
	assert.NotNil(t, result)
	assert.Equal(t, StateDownloading, result.State)
}

func TestSubtitleStateManager_MultipleVideos(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	// Set states for multiple videos
	videos := []struct {
		videoID  string
		state    SubtitleState
		progress uint8
	}{
		{"video1", StateDownloading, 10},
		{"video2", StateSummarizing, 50},
		{"video3", StateCompleted, 100},
		{"video4", StateError, 0},
		{"video5", StateDownloading, 75},
	}

	for _, v := range videos {
		stateManager.SetState(v.videoID, v.state, v.progress, nil)
	}

	// Verify each video has its own state
	for _, v := range videos {
		result := stateManager.GetState(v.videoID)
		assert.Equal(t, v.state, result.State, "Video %s should have state %s", v.videoID, v.state)
		assert.Equal(t, v.progress, result.Progress, "Video %s should have progress %d", v.videoID, v.progress)
	}
}

func TestSubtitleStateManager_StateProgression(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "progression_test_video"

	// Simulate a full subtitle processing lifecycle
	steps := []struct {
		state      SubtitleState
		progress   uint8
		err        error
		skipVerify bool // Skip verification if state is Unknown (to avoid nil storage access)
	}{
		{StateDownloading, 10, nil, false},
		{StateDownloading, 30, nil, false},
		{StateDownloading, 60, nil, false},
		{StateSummarizing, 70, nil, false},
		{StateSummarizing, 85, nil, false},
		{StateCompleted, 100, nil, false},
	}

	for i, step := range steps {
		stateManager.SetState(videoID, step.state, step.progress, step.err)

		if !step.skipVerify {
			result := stateManager.GetState(videoID)
			assert.Equal(t, step.state, result.State, "Step %d: state mismatch", i)
			assert.Equal(t, step.progress, result.Progress, "Step %d: progress mismatch", i)
			assert.NotZero(t, result.UpdatedAt, "Step %d: UpdatedAt should be set", i)
		}
	}
}

func TestSubtitleStateManager_ErrorHandling(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "error_test_video"

	tests := []struct {
		name  string
		state SubtitleState
		err   error
	}{
		{
			name:  "set_error_with_message",
			state: StateError,
			err:   assert.AnError,
		},
		{
			name:  "clear_error_with_nil",
			state: StateDownloading,
			err:   nil,
		},
		{
			name:  "set_error_again",
			state: StateError,
			err:   assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stateManager.SetState(videoID, tt.state, 0, tt.err)

			result := stateManager.GetState(videoID)
			assert.Equal(t, tt.state, result.State)

			if tt.err != nil {
				assert.NotEmpty(t, result.Error)
			} else {
				assert.Empty(t, result.Error)
			}
		})
	}
}

func TestSubtitleProgress_Timestamp(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "timestamp_test_video"

	before := time.Now()

	stateManager.SetState(videoID, StateDownloading, 50, nil)

	after := time.Now()

	result := stateManager.GetState(videoID)

	// Verify timestamp is within expected range
	assert.True(t, result.UpdatedAt.After(before) || result.UpdatedAt.Equal(before))
	assert.True(t, result.UpdatedAt.Before(after) || result.UpdatedAt.Equal(after))
}

func TestSubtitleStateManager_StatusServiceIntegration(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	statusService := NewStatusService(logger, nil)
	stateManager := NewSubtitleStateManager(statusService)

	videoID := "integration_test_video"

	// Set state through state manager
	stateManager.SetState(videoID, StateDownloading, 50, nil)

	// Verify state through state manager
	result := stateManager.GetState(videoID)
	assert.Equal(t, StateDownloading, result.State)
	assert.Equal(t, uint8(50), result.Progress)

	// Verify state through status service directly
	status := statusService.GetSubtitleStatus(videoID)
	assert.Equal(t, model.StatusType(StateDownloading), status.Type)
	assert.Equal(t, uint8(50), status.Progress)
}
