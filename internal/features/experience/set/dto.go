package set

// UpsertExperienceRequest is the payload for POST /experiences and PUT /experiences/:id.
type UpsertExperienceRequest struct {
	Slug         string   `json:"slug"`
	CompanyName  string   `json:"company_name"`
	Position     string   `json:"position"`
	Location     string   `json:"location"`
	StartDate    string   `json:"start_date"` // Format: YYYY-MM-DD
	EndDate      *string  `json:"end_date"`   // Format: YYYY-MM-DD or null
	IsCurrent    bool     `json:"is_current"`
	Description  string   `json:"description"`
	ThumbnailURL []string `json:"thumbnail_url"`
}
