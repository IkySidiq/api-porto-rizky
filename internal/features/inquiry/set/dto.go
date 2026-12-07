package set

// CreateInquiryRequest is the public payload for POST /inquiries.
type CreateInquiryRequest struct {
	SenderName    string `json:"sender_name"`
	SenderEmail   string `json:"sender_email"`
	CompanyName   string `json:"company_name"`
	Subject       string `json:"subject"`
	Message       string `json:"message"`
	AttachmentURL string `json:"attachment_url"`
}
