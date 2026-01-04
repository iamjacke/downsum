package worker

import (
	"fmt"
)

// TaskType represents the type of task
type TaskType string

const (
	TaskTypeFetch   TaskType = "fetch_subtitle"
	TaskTypeSummary TaskType = "summary"
	TaskTypeDelete  TaskType = "delete"
)

// VideoTaskPayload is a typed payload for video-related tasks.
type VideoTaskPayload struct {
	VideoID string
}

// NewFetchTask creates a new fetch task
func NewFetchTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("fetch_%s", videoID),
		Type:       string(TaskTypeFetch),
		Data:       VideoTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewSummaryTask creates a new summary task
func NewSummaryTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("summary_%s", videoID),
		Type:       string(TaskTypeSummary),
		Data:       VideoTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewDeleteTask creates a new delete task
func NewDeleteTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("delete_%s", videoID),
		Type:       string(TaskTypeDelete),
		Data:       VideoTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewSummarizeTask creates a new summarize task
func NewSummarizeTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("summarize_%s", videoID),
		Type:       string(TaskTypeSummary),
		Data:       VideoTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}
