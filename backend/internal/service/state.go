// Package service provides business logic implementation for the application.
package service

import (
	"time"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// SubtitleState represents the possible states of subtitle processing.
// It defines the lifecycle stages that a subtitle can be in during processing.
type SubtitleState string

const (
	// StateUnknown indicates that the subtitle state is not yet determined
	StateUnknown SubtitleState = "unknown"
	// StateDownloading indicates that the subtitle is currently being downloaded
	StateDownloading SubtitleState = "downloading"
	// StateSummarizing indicates that the subtitle is being processed for summary generation
	StateSummarizing SubtitleState = "summarizing"
	// StateCompleted indicates that the subtitle processing has been successfully completed
	StateCompleted SubtitleState = "completed"
	// StateError indicates that an error occurred during subtitle processing
	StateError SubtitleState = "error"
)

// SubtitleProgress represents the progress information for a subtitle processing operation.
// It tracks the current state, progress percentage, any errors, and when the status was last updated.
type SubtitleProgress struct {
	State     SubtitleState `json:"state"`           // Current state of the subtitle processing
	Progress  uint8         `json:"progress"`        // Progress percentage (0-100)
	Error     string        `json:"error,omitempty"` // Error message if any
	UpdatedAt time.Time     `json:"updated_at"`      // Timestamp of the last status update
}

// SubtitleStateManager handles state transitions and progress tracking for subtitle processing.
// It provides thread-safe operations for managing the state of multiple subtitle processing operations.
type SubtitleStateManager struct {
	statusService *StatusService
}

// NewSubtitleStateManager creates a new instance of SubtitleStateManager.
// It initializes a new state manager with a reference to the status service.
//
// Parameters:
//   - statusService: The status service to use for state updates
//
// Returns:
//   - *SubtitleStateManager: A new SubtitleStateManager instance
func NewSubtitleStateManager(statusService *StatusService) *SubtitleStateManager {
	return &SubtitleStateManager{
		statusService: statusService,
	}
}

// SetState sets the state and progress for a video's subtitle processing.
// It updates the state, progress percentage, and any error information for the specified video.
//
// Parameters:
//   - videoID: The YouTube video ID
//   - state: The new state to set
//   - progress: The progress percentage (0-100)
//   - err: Any error that occurred during processing
func (m *SubtitleStateManager) SetState(videoID string, state SubtitleState, progress uint8, err error) {
	m.statusService.logger.Info("SetState", zap.String("videoID", videoID), zap.String("state", string(state)), zap.Uint8("progress", progress), zap.Error(err))

	if progress > 100 {
		progress = 100
	}

	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}

	m.statusService.UpdateSubtitleStatus(videoID, model.StatusType(state), progress, errMsg)
}

// GetState returns the current state and progress for a video's subtitle processing.
// If no state is found for the video, it returns a default state with StateUnknown.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - SubtitleProgress: The current progress information for the video
func (m *SubtitleStateManager) GetState(videoID string) SubtitleProgress {
	status := m.statusService.GetSubtitleStatus(videoID)

	return SubtitleProgress{
		State:     SubtitleState(status.Type),
		Progress:  status.Progress,
		Error:     status.Error,
		UpdatedAt: status.UpdatedAt,
	}
}

// UpdateProgress updates only the progress percentage for a video's subtitle processing.
// It preserves the current state and error information while updating the progress.
//
// Parameters:
//   - videoID: The YouTube video ID
//   - progress: The new progress percentage (0-100)
func (m *SubtitleStateManager) UpdateProgress(videoID string, progress uint8) {
	status := m.statusService.GetSubtitleStatus(videoID)
	m.statusService.UpdateSubtitleStatus(videoID, status.Type, progress, status.Error)
}

// ValidateStateTransition checks if a state transition is valid according to the defined state machine.
// It ensures that state transitions follow the allowed paths in the processing workflow.
//
// Parameters:
//   - from: The current state
//   - to: The target state
//
// Returns:
//   - bool: True if the transition is valid, false otherwise
func (m *SubtitleStateManager) ValidateStateTransition(from, to SubtitleState) bool {
	validTransitions := map[SubtitleState][]SubtitleState{
		StateUnknown:     {StateDownloading, StateError},
		StateDownloading: {StateSummarizing, StateError},
		StateSummarizing: {StateCompleted, StateError},
		StateCompleted:   {StateError},
		StateError:       {StateDownloading},
	}

	if allowed, ok := validTransitions[from]; ok {
		for _, state := range allowed {
			if state == to {
				return true
			}
		}
	}

	return false
}
