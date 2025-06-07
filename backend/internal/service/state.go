package service

import (
	"sync"
	"time"
)

// SubtitleState represents the possible states of subtitle processing
type SubtitleState string

const (
	StateUnknown     SubtitleState = "unknown"
	StateDownloading SubtitleState = "downloading"
	StateSummarizing SubtitleState = "summarizing"
	StateCompleted   SubtitleState = "completed"
	StateError       SubtitleState = "error"
)

// SubtitleProgress represents progress within a specific state
type SubtitleProgress struct {
	State     SubtitleState `json:"state"`
	Progress  uint8         `json:"progress"`
	Error     string        `json:"error,omitempty"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// SubtitleStateManager handles state transitions and progress tracking
type SubtitleStateManager struct {
	states sync.Map // map[string]SubtitleProgress
}

// NewSubtitleStateManager creates a new state manager
func NewSubtitleStateManager() *SubtitleStateManager {
	return &SubtitleStateManager{}
}

// SetState sets the state and progress for a video
func (m *SubtitleStateManager) SetState(videoID string, state SubtitleState, progress uint8, err error) {
	if progress > 100 {
		progress = 100
	}

	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}

	m.states.Store(videoID, SubtitleProgress{
		State:     state,
		Progress:  progress,
		Error:     errMsg,
		UpdatedAt: time.Now(),
	})
}

// GetState returns the current state and progress for a video
func (m *SubtitleStateManager) GetState(videoID string) SubtitleProgress {
	if v, ok := m.states.Load(videoID); ok {
		return v.(SubtitleProgress)
	}
	return SubtitleProgress{
		State:     StateUnknown,
		Progress:  0,
		UpdatedAt: time.Now(),
	}
}

// UpdateProgress updates only the progress for a video
func (m *SubtitleStateManager) UpdateProgress(videoID string, progress uint8) {
	if v, ok := m.states.Load(videoID); ok {
		current := v.(SubtitleProgress)
		m.SetState(videoID, current.State, progress, nil)
	}
}

// ValidateStateTransition checks if a state transition is valid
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
