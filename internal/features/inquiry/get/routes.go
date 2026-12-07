package get

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.GET("/inquiries", helper.AuthRoute(accessSecret, h.List))
	r.GET("/inquiries-unread-count", helper.AuthRoute(accessSecret, h.UnreadCount))
	r.GET("/inquiries/:id", helper.AuthRoute(accessSecret, h.GetDetail))
}
