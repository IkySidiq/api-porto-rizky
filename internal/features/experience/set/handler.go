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
	uploadDir     = "uploads/experiences"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, ok := helper.GetClaimsFromContext(r.Context())
	if !ok {
		helper.Unauthorized(w, "Kredensial tidak ditemukan", "POST /experiences")
		return
	}
	if _, err := uuid.Parse(claims.UserID); err != nil {
		helper.Unauthorized(w, "Kredensial user tidak valid", "POST /experiences")
		return
	}

	var req UpsertExperienceRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	created, err := h.svc.Create(r.Context(), claims.UserID, req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondCreated(w, "Riwayat kerja berhasil ditambahkan", created)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID experience tidak valid", err))
		return
	}

	var req UpsertExperienceRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Riwayat kerja berhasil diperbarui", updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID experience tidak valid", err))
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Riwayat kerja berhasil dihapus", nil)
}

// UploadThumbnail saves an uploaded image (field "file") to ./uploads/experiences/
// and returns its relative URL (/uploads/experiences/<filename>).
func (h *Handler) UploadThumbnail(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "Ukuran file maksimal 5MB", err))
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
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryValidation, helper.StatusUnprocessableEntity, "Format file harus .jpg, .jpeg, .png, atau .webp", nil))
		return
	}

	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	filename := fmt.Sprintf("%d%s", helper.NowWIB().UnixNano(), ext)
	dstPath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	helper.RespondCreated(w, "Thumbnail berhasil diupload", map[string]string{
		"thumbnail_url": "/uploads/experiences/" + filename,
	})
}
