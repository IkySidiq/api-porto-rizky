package set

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

func (h *Handler) Update(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req UpdateMarqueeRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.Update(r.Context(), req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Marquee items berhasil diperbarui", updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if err := h.svc.Delete(r.Context()); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Marquee items berhasil dihapus permanen", nil)
}
