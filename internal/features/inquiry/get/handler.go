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
	helper.RespondSuccess(w, "Berhasil mengambil daftar pesan", items)
}

func (h *Handler) UnreadCount(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	count, err := h.svc.UnreadCount(r.Context())
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Berhasil mengambil jumlah pesan belum dibaca", map[string]int64{
		"unread_count": count,
	})
}

func (h *Handler) GetDetail(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID pesan tidak valid", err))
		return
	}

	item, err := h.svc.GetDetail(r.Context(), id)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Berhasil mengambil detail pesan", item)
}
