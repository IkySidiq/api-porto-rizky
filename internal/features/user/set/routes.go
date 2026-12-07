package set

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.POST("/users", helper.AuthRoute(accessSecret, h.CreateUser))
	r.PUT("/users/:id", helper.AuthRoute(accessSecret, h.UpdateUser))
	r.DELETE("/users/:id", helper.AuthRoute(accessSecret, h.DeleteUser))
}
