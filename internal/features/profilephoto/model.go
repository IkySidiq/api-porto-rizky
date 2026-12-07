package profilephoto

import "API-portofolio-website/internal/helper"

// ProfilePhoto represents a row in the `profile_photos` table.
type ProfilePhoto struct {
	ID        string         `json:"id"`
	UserID    string         `json:"user_id"`
	Name      string         `json:"name,omitempty"`
	Role      string         `json:"role,omitempty"`
	AboutMe   string         `json:"about_me,omitempty"`
	PhotoURL  string         `json:"photo_url"`
	CreatedAt helper.WIBTime `json:"created_at"`
	UpdatedAt helper.WIBTime `json:"updated_at"`
}
