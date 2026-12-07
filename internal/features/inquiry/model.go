package inquiry

import "API-portofolio-website/internal/helper"

// ContactMessage represents a row in the `contact_messages` table.
type ContactMessage struct {
	ID            string          `json:"id"`
	SenderName    string          `json:"sender_name"`
	SenderEmail   string          `json:"sender_email"`
	CompanyName   string          `json:"company_name"`
	Subject       string          `json:"subject"`
	Message       string          `json:"message"`
	AttachmentURL string          `json:"attachment_url"`
	IsRead        bool            `json:"is_read"`
	ReadAt        *helper.WIBTime `json:"read_at"`
	CreatedAt     helper.WIBTime  `json:"created_at"`
}
