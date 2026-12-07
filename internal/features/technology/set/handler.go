package set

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

func (h *Handler) Create(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req UpsertTechnologyRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	created, err := h.svc.Create(r.Context(), req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondCreated(w, "Technology berhasil ditambahkan", created)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID technology tidak valid", err))
		return
	}

	var req UpsertTechnologyRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Technology berhasil diperbarui", updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID technology tidak valid", err))
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Technology berhasil dihapus permanen", nil)
}
