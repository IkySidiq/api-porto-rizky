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
	maxAttachmentSize = 5 << 20 // 5 MB
	inquiryUploadDir  = "uploads/inquiries"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req CreateInquiryRequest
	if err := helper.DecodeJSON(w, r, &req); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	created, err := h.svc.Create(r.Context(), req)
	if err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondCreated(w, "Pesan berhasil dikirim", created)
}

func (h *Handler) UploadAttachment(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAttachmentSize)
	if err := r.ParseMultipartForm(maxAttachmentSize); err != nil {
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
	case ".pdf", ".doc", ".docx", ".jpg", ".jpeg", ".png", ".webp":
	default:
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryValidation, helper.StatusUnprocessableEntity, "Format file harus .pdf, .doc, .docx, .jpg, .jpeg, .png, atau .webp", nil))
		return
	}

	if err := os.MkdirAll(inquiryUploadDir, 0o755); err != nil {
		helper.HandleError(w, r, err)
		return
	}

	filename := fmt.Sprintf("%d%s", helper.NowWIB().UnixNano(), ext)
	dstPath := filepath.Join(inquiryUploadDir, filename)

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

	helper.RespondCreated(w, "Lampiran berhasil diupload", map[string]string{
		"attachment_url": "/uploads/inquiries/" + filename,
	})
}

func (h *Handler) MarkAllRead(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if err := h.svc.MarkAllRead(r.Context()); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Semua pesan ditandai sudah dibaca", nil)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id := ps.ByName("id")
	if _, err := uuid.Parse(id); err != nil {
		helper.HandleError(w, r, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "ID pesan tidak valid", err))
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		helper.HandleError(w, r, err)
		return
	}
	helper.RespondSuccess(w, "Pesan berhasil dihapus", nil)
}
