package set

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"API-portofolio-website/internal/helper"
	"github.com/google/uuid"
	"github.com/julienschmidt/httprouter"
)

const (
	maxUploadSize = 5 << 20 // 5 MB
	uploadDir     = "uploads/profile"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Upsert(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, ok := helper.GetClaimsFromContext(r.Context())
	if !ok {
		helper.Unauthorized(w, "Kredensial tidak ditemukan", "PUT /profile-photo")
		return
	}
	if _, err := uuid.Parse(claims.UserID); err != nil {
		helper.Unauthorized(w, "Kredensial user tidak valid", "PUT /profile-photo")
		return
	}

	var req UpsertProfilePhotoRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.Upsert(r.Context(), claims.UserID, req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Foto profile berhasil diperbarui", updated)
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "File terlalu besar atau format multipart tidak valid (maks 5MB)", err))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "Field 'file' wajib diisi", err))
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "Format gambar harus jpg, jpeg, png, atau webp", nil))
		return
	}

	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	id, _ := uuid.NewV7()
	filename := fmt.Sprintf("%s%s", id.String(), ext)
	destPath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(destPath)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	helper.RespondCreated(w, "Foto profile berhasil diupload", map[string]string{
		"photo_url": "/uploads/profile/" + filename,
	})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, ok := helper.GetClaimsFromContext(r.Context())
	if !ok {
		helper.Unauthorized(w, "Kredensial tidak ditemukan", "DELETE /profile-photo")
		return
	}
	if _, err := uuid.Parse(claims.UserID); err != nil {
		helper.Unauthorized(w, "Kredensial user tidak valid", "DELETE /profile-photo")
		return
	}

	if err := h.svc.Delete(r.Context(), claims.UserID); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Foto profile berhasil dihapus permanen", nil)
}
