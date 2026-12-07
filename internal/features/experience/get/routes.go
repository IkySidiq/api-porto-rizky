package get

import "github.com/julienschmidt/httprouter"

func RegisterRoutes(r *httprouter.Router, h *Handler) {
	// Public read endpoints for portfolio frontend
	r.GET("/experiences", h.List)
	r.GET("/experiences/:id", h.GetByID)
}
