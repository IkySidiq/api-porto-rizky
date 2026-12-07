package marquee

import "API-portofolio-website/internal/helper"

// MarqueeItems represents a row in the `marquee_items` table.
type MarqueeItems struct {
	ID        string         `json:"id"`
	Items     []string       `json:"items"`
	CreatedAt helper.WIBTime `json:"created_at"`
	UpdatedAt helper.WIBTime `json:"updated_at"`
}
