package get

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.GET("/auth/me", helper.AuthRoute(accessSecret, h.Me))
}
