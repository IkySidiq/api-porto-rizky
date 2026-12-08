package experience

import "API-portofolio-website/internal/helper"

// WorkExperience represents a row in the `work_experiences` table.
type WorkExperience struct {
	ID           string         `json:"id"`
	UserID       string         `json:"user_id"`
	Slug         string         `json:"slug"`
	CompanyName  string         `json:"company_name"`
	Position     string         `json:"position"`
	Location     string         `json:"location"`
	StartDate    string         `json:"start_date"`
	EndDate      *string        `json:"end_date"`
	IsCurrent    bool           `json:"is_current"`
	Description  string         `json:"description"`
	ThumbnailURL []string       `json:"thumbnail_url"`
	CreatedAt    helper.WIBTime `json:"created_at"`
	UpdatedAt    helper.WIBTime `json:"updated_at"`
}
