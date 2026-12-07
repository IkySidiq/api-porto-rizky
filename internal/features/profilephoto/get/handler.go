package get

import (
	"net/http"

	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	photo, err := h.svc.GetProfilePhoto(r.Context())
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Berhasil mengambil foto profile", photo)
}
