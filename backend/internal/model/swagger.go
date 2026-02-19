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
	Error    string  `json:"error,omitempty"`
	ErrorType string `json:"error_type,omitempty"`
}

// LoginResponse represents the response for login
// @Description Login response containing OAuth URL
type LoginResponse struct {
	URL string `json:"url"`
}

// ProfileResponse represents the response for user profile
// @Description User profile response containing user info and settings
type ProfileResponse struct {
	User     interface{} `json:"user"`
	Settings interface{} `json:"settings"`
}
