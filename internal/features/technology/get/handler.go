package get

import (
	"net/http"

	"API-portofolio-website/internal/helper"
	"github.com/google/uuid"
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
	helper.RespondSuccess(w, "Berhasil mengambil daftar technologies", items)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID technology tidak valid", err))
		return
	}

	item, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Berhasil mengambil detail technology", item)
}
