package technology

import "API-portofolio-website/internal/helper"

// Technology represents a row in the `technologies` table.
type Technology struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Data      []string       `json:"data"`
	Icon      *string        `json:"icon"`
	CreatedAt helper.WIBTime `json:"created_at"`
	UpdatedAt helper.WIBTime `json:"updated_at"`
}
