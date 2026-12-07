package helper

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/julienschmidt/httprouter"
)

func TestWIBTimeJSON(t *testing.T) {
	utcTime := time.Date(2026, 11, 28, 7, 0, 0, 0, time.UTC)
	wib := NewWIBTime(utcTime)

	b, err := json.Marshal(wib)
	if err != nil {
		t.Fatalf("marshal WIBTime: %v", err)
	}
	got := string(b)
	want := `"2026-11-28T14:00:00+07:00"`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantCat    ErrorCategory
		wantStatus int
	}{
		{
			name:       "pg unique violation",
			err:        &pgconn.PgError{Code: "23505", Message: "duplicate key"},
			wantCat:    ErrCategoryDatabase,
			wantStatus: StatusConflict,
		},
		{
			name:       "pg not null violation",
			err:        &pgconn.PgError{Code: "23502", Message: "null value"},
			wantCat:    ErrCategoryDatabase,
			wantStatus: StatusUnprocessableEntity,
		},
		{
			name:       "pgx no rows",
			err:        pgx.ErrNoRows,
			wantCat:    ErrCategoryDatabase,
			wantStatus: StatusNotFound,
		},
		{
			name:       "json syntax error",
			err:        &json.SyntaxError{Offset: 4},
			wantCat:    ErrCategorySyntax,
			wantStatus: StatusBadRequest,
		},
		{
			name:       "generic runtime error",
			err:        errors.New("unexpected nil"),
			wantCat:    ErrCategoryRuntime,
			wantStatus: StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			appErr := ClassifyError(tc.err)
			if appErr.Category != tc.wantCat {
				t.Errorf("category = %s, want %s", appErr.Category, tc.wantCat)
			}
			if appErr.StatusCode != tc.wantStatus {
				t.Errorf("status = %d, want %d", appErr.StatusCode, tc.wantStatus)
			}
			if appErr.File == "" || appErr.Line == 0 {
				t.Errorf("expected file and line position to be captured, got %s:%d", appErr.File, appErr.Line)
			}
		})
	}
}

func TestThrottleHandler(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	limiter := NewRateLimiter(ctx, 1, 2)
	handler := ThrottleHandler(limiter, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		RespondSuccess(w, "ok", nil)
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != StatusOK {
			t.Fatalf("request %d: got status %d, want 200", i+1, rec.Code)
		}
	}

	// 3rd immediate request should be throttled (429)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != StatusTooManyRequests {
		t.Fatalf("3rd request: got status %d, want 429", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "RATE_LIMIT_EXCEEDED") {
		t.Fatalf("expected RATE_LIMIT_EXCEEDED in body, got %s", rec.Body.String())
	}
}

func TestRecoverHandler(t *testing.T) {
	handler := RecoverHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	req := httptest.NewRequest(http.MethodGet, "/panic-test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != StatusInternalServerError {
		t.Fatalf("got status %d, want 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "RUNTIME_ERROR") {
		t.Fatalf("expected RUNTIME_ERROR in body, got %s", rec.Body.String())
	}
}

func TestPasswordHashAndCheck(t *testing.T) {
	pw := "OwnerPassword123!"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !CheckPassword(hash, pw) {
		t.Fatal("expected CheckPassword to return true")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatal("expected CheckPassword to return false for wrong password")
	}
}

func TestJWTTokenPairAndRoleMiddleware(t *testing.T) {
	accessSecret := "test-access-secret-minimum-32-chars"
	refreshSecret := "test-refresh-secret-minimum-32-chars"

	pair, err := GenerateTokenPair(accessSecret, refreshSecret, 15*time.Minute, 24*time.Hour, "1", "owner@example.com", "owner")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	claims, err := VerifyAccessToken(accessSecret, pair.AccessToken)
	if err != nil {
		t.Fatalf("VerifyAccessToken: %v", err)
	}
	if claims.Role != "owner" || claims.UserID != "1" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// Refresh token must not be accepted as access token
	if _, err := VerifyAccessToken(accessSecret, pair.RefreshToken); err == nil {
		t.Fatal("expected VerifyAccessToken to reject refresh token")
	}

	// Verify refresh token works with refresh secret
	if _, err := VerifyRefreshToken(refreshSecret, pair.RefreshToken); err != nil {
		t.Fatalf("VerifyRefreshToken: %v", err)
	}

	// Test AuthRoute + RequireRole("owner") -> 200 OK
	ownerOnly := AuthRoute(accessSecret, RequireRole("owner")(func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		RespondSuccess(w, "owner ok", nil)
	}))

	req := httptest.NewRequest(http.MethodGet, "/owner-only", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()
	ownerOnly(rec, req, nil)
	if rec.Code != StatusOK {
		t.Fatalf("owner request: got %d, want 200", rec.Code)
	}

	// Non-owner token -> 403 Forbidden
	userPair, _ := GenerateTokenPair(accessSecret, refreshSecret, 15*time.Minute, 24*time.Hour, "2", "user@example.com", "user")
	reqUser := httptest.NewRequest(http.MethodGet, "/owner-only", nil)
	reqUser.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recUser := httptest.NewRecorder()
	ownerOnly(recUser, reqUser, nil)
	if recUser.Code != StatusForbidden {
		t.Fatalf("non-owner request: got %d, want 403", recUser.Code)
	}
}
