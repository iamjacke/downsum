package model

import "time"

// BrowserTabSnapshot stores the latest browser tabs snapshot per user.
type BrowserTabSnapshot struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	CapturedAt time.Time `json:"captured_at"`
	Source     string    `json:"source"`
	TabsJSON   string    `json:"tabs_json"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
