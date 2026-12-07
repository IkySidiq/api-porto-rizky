package get

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.GET("/users", helper.AuthRoute(accessSecret, h.ListUsers))
	r.GET("/users/:id", helper.AuthRoute(accessSecret, h.GetUserByID))
}
