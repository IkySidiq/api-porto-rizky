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

func (h *Handler) Me(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, ok := helper.GetClaimsFromContext(r.Context())
	if !ok {
		helper.Unauthorized(w, "Kredensial tidak ditemukan", "GET /auth/me")
		return
	}

	profile, err := h.svc.Me(r.Context(), claims.UserID)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}

	helper.RespondSuccess(w, "Profile retrieved successfully", profile)
}
