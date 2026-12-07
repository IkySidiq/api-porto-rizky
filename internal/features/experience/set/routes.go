package set

import (
	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

func RegisterRoutes(r *httprouter.Router, h *Handler, accessSecret string) {
	r.POST("/experiences", helper.AuthRoute(accessSecret, h.Create))
	r.PUT("/experiences/:id", helper.AuthRoute(accessSecret, h.Update))
	r.DELETE("/experiences/:id", helper.AuthRoute(accessSecret, h.Delete))
	r.POST("/experiences/upload", helper.AuthRoute(accessSecret, h.UploadThumbnail))
}
