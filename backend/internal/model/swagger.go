package model

// ErrorResponse represents an error response
// @Description Error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SubtitleContent represents subtitle content
// @Description Subtitle content
type SubtitleContent struct {
	Content string `json:"content"`
}

// StatusResponse represents a status response
// @Description Status response
type StatusResponse struct {
	State    string  `json:"state"`
	Progress float64 `json:"progress"`
}
