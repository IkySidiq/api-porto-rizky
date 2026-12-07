package helper

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrorCategory identifies the origin/type of an error for both developer logs and client responses.
type ErrorCategory string

const (
	ErrCategoryDatabase     ErrorCategory = "DATABASE_ERROR"
	ErrCategoryRuntime      ErrorCategory = "RUNTIME_ERROR"
	ErrCategorySyntax       ErrorCategory = "SYNTAX_ERROR"
	ErrCategoryValidation   ErrorCategory = "VALIDATION_ERROR"
	ErrCategoryBadRequest   ErrorCategory = "BAD_REQUEST"
	ErrCategoryUnauthorized ErrorCategory = "UNAUTHORIZED"
	ErrCategoryForbidden    ErrorCategory = "FORBIDDEN"
	ErrCategoryNotFound     ErrorCategory = "NOT_FOUND"
	ErrCategoryRateLimit    ErrorCategory = "RATE_LIMIT_EXCEEDED"
	ErrCategoryTimeout      ErrorCategory = "TIMEOUT_ERROR"
	ErrCategoryUnknown      ErrorCategory = "UNKNOWN_ERROR"
)

// AppError wraps an error with category, HTTP status code, caller position, and endpoint context.
type AppError struct {
	Category   ErrorCategory
	StatusCode int
	Message    string // Safe message for client
	Detail     any    // Optional validation/extra detail for client
	Err        error  // Underlying error for developer terminal logs
	File       string
	Line       int
	Function   string
	Endpoint   string
	Timestamp  WIBTime
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Category, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Category, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// CapturePosition returns file, line, and function name at the specified stack skip level.
func CapturePosition(skip int) (file string, line int, fn string) {
	pc, f, l, ok := runtime.Caller(skip)
	if !ok {
		return "unknown", 0, "unknown"
	}
	fnName := "unknown"
	if callerFn := runtime.FuncForPC(pc); callerFn != nil {
		fnName = filepath.Base(callerFn.Name())
	}
	return f, l, fnName
}

// NewAppError creates an AppError and captures the caller's file/line position.
func NewAppError(category ErrorCategory, statusCode int, message string, err error) *AppError {
	file, line, fn := CapturePosition(2)
	return &AppError{
		Category:   category,
		StatusCode: statusCode,
		Message:    message,
		Err:        err,
		File:       file,
		Line:       line,
		Function:   fn,
		Timestamp:  NowWIBTime(),
	}
}

// ClassifyError inspects an arbitrary error and maps it to an AppError with accurate
// category (Database, Syntax, Runtime, Timeout, etc.) and HTTP status code.
func ClassifyError(err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.File == "" {
			appErr.File, appErr.Line, appErr.Function = CapturePosition(2)
		}
		if appErr.Timestamp.IsZero() {
			appErr.Timestamp = NowWIBTime()
		}
		return appErr
	}

	file, line, fn := CapturePosition(2)
	base := &AppError{
		Err:       err,
		File:      file,
		Line:      line,
		Function:  fn,
		Timestamp: NowWIBTime(),
	}

	// 1. Database errors (pgx / pgconn / database/sql)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		base.Category = ErrCategoryDatabase
		base.StatusCode = StatusNotFound
		base.Message = "Data tidak ditemukan di database"
		return base
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		base.Category = ErrCategoryDatabase
		base.StatusCode, base.Message = mapPgErrorCode(pgErr)
		return base
	}

	// 2. Syntax / JSON / Type parsing errors
	var syntaxErr *json.SyntaxError
	var unmarshalTypeErr *json.UnmarshalTypeError
	var numErr *strconv.NumError
	if errors.As(err, &syntaxErr) || errors.As(err, &unmarshalTypeErr) || errors.As(err, &numErr) ||
		strings.Contains(err.Error(), "json: unknown field") {
		base.Category = ErrCategorySyntax
		base.StatusCode = StatusBadRequest
		base.Message = "Format atau sintaks request tidak valid"
		return base
	}

	// 3. Context timeout / cancellation
	if errors.Is(err, context.DeadlineExceeded) {
		base.Category = ErrCategoryTimeout
		base.StatusCode = StatusServiceUnavailable
		base.Message = "Permintaan melebihi batas waktu (timeout)"
		return base
	}

	// 4. Default fallback -> Runtime / Internal error
	base.Category = ErrCategoryRuntime
	base.StatusCode = StatusInternalServerError
	base.Message = "Terjadi kesalahan internal pada server"
	return base
}

func mapPgErrorCode(pgErr *pgconn.PgError) (int, string) {
	switch pgErr.Code {
	case "23505": // unique_violation
		return StatusConflict, "Data sudah terdaftar (duplikat)"
	case "23503": // foreign_key_violation
		return StatusBadRequest, "Relasi data tidak valid (foreign key violation)"
	case "23502": // not_null_violation
		return StatusUnprocessableEntity, "Field wajib tidak boleh kosong"
	case "22P02": // invalid_text_representation
		return StatusBadRequest, "Format tipe data query tidak valid"
	case "42P01": // undefined_table
		return StatusInternalServerError, "Kesalahan skema database (tabel tidak ditemukan)"
	case "42703": // undefined_column
		return StatusInternalServerError, "Kesalahan skema database (kolom tidak ditemukan)"
	default:
		return StatusInternalServerError, "Terjadi kesalahan pada database"
	}
}

// LogErrorToTerminal prints detailed developer diagnostics to the terminal:
// timestamp (UTC+7), category, HTTP status, endpoint, exact file:line, function, and raw error.
func LogErrorToTerminal(appErr *AppError) {
	if appErr == nil {
		return
	}
	endpoint := appErr.Endpoint
	if endpoint == "" {
		endpoint = "N/A"
	}
	rawMsg := appErr.Message
	if appErr.Err != nil {
		rawMsg = appErr.Err.Error()
	}

	log.Printf(
		"\n[ERROR] %s | %s (%d %s)\n"+
			"  Endpoint : %s\n"+
			"  Position : %s:%d (%s)\n"+
			"  Message  : %s\n",
		FormatWIB(appErr.Timestamp.Time),
		appErr.Category,
		appErr.StatusCode,
		StatusLabel(appErr.StatusCode),
		endpoint,
		appErr.File,
		appErr.Line,
		appErr.Function,
		rawMsg,
	)
}

// HandleError classifies the error, logs full diagnostics (position + endpoint) to terminal,
// and writes a clear structured JSON error response to the client.
func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}
	appErr := ClassifyError(err)
	if r != nil && appErr.Endpoint == "" {
		appErr.Endpoint = fmt.Sprintf("%s %s", r.Method, r.URL.Path)
	}
	LogErrorToTerminal(appErr)
	RespondError(w, appErr.StatusCode, string(appErr.Category), appErr.Message, appErr.Endpoint, appErr.Detail)
}
