package set

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.POST("/profile-photo", helper.AuthRoute(accessSecret, h.Upsert))
	r.PUT("/profile-photo", helper.AuthRoute(accessSecret, h.Upsert))
	r.DELETE("/profile-photo", helper.AuthRoute(accessSecret, h.Delete))
	r.POST("/profile-photo/upload", helper.AuthRoute(accessSecret, h.Upload))
}
