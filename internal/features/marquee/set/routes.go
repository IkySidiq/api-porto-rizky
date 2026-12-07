package set

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.POST("/marquee", helper.AuthRoute(accessSecret, h.Update))
	r.PUT("/marquee", helper.AuthRoute(accessSecret, h.Update))
	r.DELETE("/marquee", helper.AuthRoute(accessSecret, h.Delete))
}
