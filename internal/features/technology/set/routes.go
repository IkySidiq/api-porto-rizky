package set

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.POST("/technologies", helper.AuthRoute(accessSecret, h.Create))
	r.PUT("/technologies/:id", helper.AuthRoute(accessSecret, h.Update))
	r.DELETE("/technologies/:id", helper.AuthRoute(accessSecret, h.Delete))
}
