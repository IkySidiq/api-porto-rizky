package set

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, limiter *helper.RateLimiter, accessSecret string) {
	// Public endpoints (throttled to prevent spam)
	r.POST("/inquiries", helper.ThrottleRoute(limiter, h.Create))
	r.POST("/inquiries/upload", helper.ThrottleRoute(limiter, h.UploadAttachment))

	// Authenticated endpoints
	r.PATCH("/inquiries/read-all", helper.AuthRoute(accessSecret, h.MarkAllRead))
	r.DELETE("/inquiries/:id", helper.AuthRoute(accessSecret, h.Delete))
}
