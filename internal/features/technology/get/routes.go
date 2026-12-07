package get

import "github.com/julienschmidt/httprouter"

func RegisterRoutes(r *httprouter.Router, h *Handler) {
	r.GET("/technologies", h.List)
	r.GET("/technologies/:id", h.GetByID)
}
