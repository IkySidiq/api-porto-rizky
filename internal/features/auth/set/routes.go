package set

import "github.com/julienschmidt/httprouter"

func RegisterRoutes(r *httprouter.Router, h *Handler) {
	r.POST("/auth/login", h.Login)
	r.POST("/auth/refresh", h.Refresh)
	r.POST("/auth/logout", h.Logout)
}
