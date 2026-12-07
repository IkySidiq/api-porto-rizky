package set

import (
	"net/http"
	"strings"
	"time"

	"API-portofolio-website/internal/helper"
	"github.com/julienschmidt/httprouter"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req LoginRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	res, err := h.svc.Login(r.Context(), req, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}

	setAuthCookies(w, res.AccessToken, res.RefreshToken, res.AccessExpiresAt.Time, res.RefreshExpiresAt.Time)
	helper.RespondSuccess(w, "Login berhasil", res)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req RefreshRequest
	if cookie, err := r.Cookie("refresh_token"); err == nil && cookie.Value != "" {
		req.RefreshToken = cookie.Value
	} else if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	pair, err := h.svc.Refresh(r.Context(), req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}

	setAuthCookies(w, pair.AccessToken, pair.RefreshToken, pair.AccessExpiresAt.Time, pair.RefreshExpiresAt.Time)
	helper.RespondSuccess(w, "Token berhasil diperbarui", pair)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var accessToken, refreshToken string
	if authHeader := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		accessToken = strings.TrimSpace(authHeader[7:])
	} else if c, err := r.Cookie("access_token"); err == nil {
		accessToken = c.Value
	}
	if c, err := r.Cookie("refresh_token"); err == nil {
		refreshToken = c.Value
	}
	h.svc.Logout(r.Context(), accessToken, refreshToken)

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	helper.RespondSuccess(w, "Logout berhasil", nil)
}

func setAuthCookies(w http.ResponseWriter, accessToken, refreshToken string, accessExp, refreshExp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		Expires:  accessExp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		Expires:  refreshExp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
