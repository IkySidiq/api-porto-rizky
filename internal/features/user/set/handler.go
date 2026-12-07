package set

import (
	"log"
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

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req CreateUserRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	created, err := h.svc.CreateUser(r.Context(), req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondCreated(w, "User berhasil dibuat", created)
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID user tidak valid", err))
		return
	}

	var req UpdateUserRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	log.Printf("[DEBUG UpdateUser] id=%s about_me=%q", id, req.AboutMe)

	updated, err := h.svc.UpdateUser(r.Context(), id, req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	log.Printf("[DEBUG UpdateUser] saved about_me=%q", updated.AboutMe)
	helper.RespondSuccess(w, "User berhasil diperbarui", updated)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID user tidak valid", err))
		return
	}

	if err := h.svc.DeleteUser(r.Context(), id); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "User berhasil dihapus", nil)
}
