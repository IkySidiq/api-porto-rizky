package get

import "github.com/julienschmidt/httprouter"

func RegisterRoutes(r *httprouter.Router, h *Handler) {
	r.GET("/profile-photo", h.Get)
}
