package get

import "github.com/julienschmidt/httprouter"

func RegisterRoutes(r *httprouter.Router, h *Handler) {
	r.GET("/marquee", h.Get)
}
