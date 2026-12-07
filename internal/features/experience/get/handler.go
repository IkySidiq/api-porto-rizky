package get

import (
	"net/http"
	"strings"

	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Berhasil mengambil daftar riwayat kerja", items)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idOrSlug := strings.TrimSpace(ps.ByName("id"))
	if idOrSlug == "" {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID atau slug experience tidak valid", nil))
		return
	}

	item, err := h.svc.GetByID(r.Context(), idOrSlug)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Berhasil mengambil detail riwayat kerja", item)
}
