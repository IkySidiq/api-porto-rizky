package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"API-portofolio-website/internal/helper"
	"API-portofolio-website/internal/router"
)

const (
	testAccessSecret  = "test-access-secret-minimum-32-chars"
	testRefreshSecret = "test-refresh-secret-minimum-32-chars"
)

func newTestServer(ctx context.Context) http.Handler {
	limiter := helper.NewRateLimiter(ctx, 100, 100)
	return router.New(router.Dependencies{
		DB:               nil,
		RateLimiter:      limiter,
		JWTAccessSecret:  testAccessSecret,
		JWTRefreshSecret: testRefreshSecret,
		JWTAccessTTL:     15 * time.Minute,
		JWTRefreshTTL:    24 * time.Hour,
	})
}

func TestHealthEndpoint(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != helper.StatusOK {
		t.Fatalf("GET /health status = %d, want 200", rec.Code)
	}

	var body helper.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal /health: %v", err)
	}
	if !body.Success {
		t.Fatalf("expected success=true, got false")
	}
	if !strings.HasSuffix(helper.FormatWIB(body.Timestamp.Time), "+07:00") {
		t.Fatalf("expected UTC+7 timestamp, got %s", helper.FormatWIB(body.Timestamp.Time))
	}
}

func TestNotFoundAndMethodNotAllowed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)

	// 404 Not Found
	req404 := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec404 := httptest.NewRecorder()
	srv.ServeHTTP(rec404, req404)
	if rec404.Code != helper.StatusNotFound {
		t.Fatalf("GET /does-not-exist status = %d, want 404", rec404.Code)
	}

	// 405 Method Not Allowed
	req405 := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec405 := httptest.NewRecorder()
	srv.ServeHTTP(rec405, req405)
	if rec405.Code != helper.StatusMethodNotAllowed {
		t.Fatalf("POST /health status = %d, want 405", rec405.Code)
	}
}

func TestAuthAndOwnerRBACRoutes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)

	// 1. Protected route without token -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	recUnauth := httptest.NewRecorder()
	srv.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != helper.StatusUnauthorized {
		t.Fatalf("GET /auth/me without token = %d, want 401", recUnauth.Code)
	}

	// 2. Logged-in regular user trying to POST /experiences -> allowed past auth (400 validation)
	userPair, err := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000002", "user@example.com", "user")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}
	reqUser := httptest.NewRequest(http.MethodPost, "/experiences", strings.NewReader(`{"company_name":"PT ABC","start_date":"2025-01-01"}`))
	reqUser.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recUser := httptest.NewRecorder()
	srv.ServeHTTP(recUser, reqUser)
	if recUser.Code != helper.StatusBadRequest {
		t.Fatalf("POST /experiences as logged-in user = %d, want 400", recUser.Code)
	}

	// 3. Owner with invalid/missing required fields -> 400 Bad Request
	ownerPair, err := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner")
	if err != nil {
		t.Fatalf("GenerateTokenPair owner: %v", err)
	}
	reqValidation := httptest.NewRequest(http.MethodPost, "/experiences", strings.NewReader(`{"company_name":""}`))
	reqValidation.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recValidation := httptest.NewRecorder()
	srv.ServeHTTP(recValidation, reqValidation)
	if recValidation.Code != helper.StatusBadRequest {
		t.Fatalf("POST /experiences with empty required fields = %d, want 400", recValidation.Code)
	}
}

func TestAllAuthEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)

	// POST /auth/login - empty body -> 400 SYNTAX_ERROR
	reqBad := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	recBad := httptest.NewRecorder()
	srv.ServeHTTP(recBad, reqBad)
	if recBad.Code != helper.StatusBadRequest {
		t.Fatalf("POST /auth/login empty body = %d, want 400", recBad.Code)
	}

	// POST /auth/login - missing fields -> 422
	reqVal := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":""}`))
	recVal := httptest.NewRecorder()
	srv.ServeHTTP(recVal, reqVal)
	if recVal.Code != helper.StatusUnprocessableEntity {
		t.Fatalf("POST /auth/login validation = %d, want 422", recVal.Code)
	}

	// POST /auth/refresh - invalid token -> 401
	reqRef := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"invalid"}`))
	recRef := httptest.NewRecorder()
	srv.ServeHTTP(recRef, reqRef)
	if recRef.Code != helper.StatusUnauthorized {
		t.Fatalf("POST /auth/refresh invalid = %d, want 401", recRef.Code)
	}

	// POST /auth/logout -> 200
	reqOut := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	recOut := httptest.NewRecorder()
	srv.ServeHTTP(recOut, reqOut)
	if recOut.Code != helper.StatusOK {
		t.Fatalf("POST /auth/logout = %d, want 200", recOut.Code)
	}
}

func TestAllUserEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	ownerPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner")
	userPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000002", "user@example.com", "user")

	// GET /users without token -> 401
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != helper.StatusUnauthorized {
		t.Fatalf("GET /users without token = %d, want 401", rec.Code)
	}

	// GET /users/abc with token -> 400
	reqID := httptest.NewRequest(http.MethodGet, "/users/abc", nil)
	reqID.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recID := httptest.NewRecorder()
	srv.ServeHTTP(recID, reqID)
	if recID.Code != helper.StatusBadRequest {
		t.Fatalf("GET /users/abc = %d, want 400", recID.Code)
	}

	// POST /users as logged-in user -> allowed past auth (422 validation)
	reqCreateUser := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{}`))
	reqCreateUser.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recCreateUser := httptest.NewRecorder()
	srv.ServeHTTP(recCreateUser, reqCreateUser)
	if recCreateUser.Code != helper.StatusUnprocessableEntity {
		t.Fatalf("POST /users logged-in user = %d, want 422", recCreateUser.Code)
	}

	// POST /users as owner with empty fields -> 422
	reqCreateVal := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":""}`))
	reqCreateVal.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recCreateVal := httptest.NewRecorder()
	srv.ServeHTTP(recCreateVal, reqCreateVal)
	if recCreateVal.Code != helper.StatusUnprocessableEntity {
		t.Fatalf("POST /users validation = %d, want 422", recCreateVal.Code)
	}

	// PUT /users/abc as owner -> 400
	reqPut := httptest.NewRequest(http.MethodPut, "/users/abc", strings.NewReader(`{}`))
	reqPut.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recPut := httptest.NewRecorder()
	srv.ServeHTTP(recPut, reqPut)
	if recPut.Code != helper.StatusBadRequest {
		t.Fatalf("PUT /users/abc = %d, want 400", recPut.Code)
	}

	// DELETE /users/abc as owner -> 400
	reqDel := httptest.NewRequest(http.MethodDelete, "/users/abc", nil)
	reqDel.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recDel := httptest.NewRecorder()
	srv.ServeHTTP(recDel, reqDel)
	if recDel.Code != helper.StatusBadRequest {
		t.Fatalf("DELETE /users/abc = %d, want 400", recDel.Code)
	}
}

func TestAllExperienceEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	ownerPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner")

	// GET /experiences is public (not 401/403; returns 503 when DB is nil in unit test)
	reqList := httptest.NewRequest(http.MethodGet, "/experiences", nil)
	recList := httptest.NewRecorder()
	srv.ServeHTTP(recList, reqList)
	if recList.Code != helper.StatusServiceUnavailable {
		t.Fatalf("GET /experiences without DB = %d, want 503", recList.Code)
	}

	// GET /experiences/abc -> slug lookup (503 no DB in test)
	reqGet := httptest.NewRequest(http.MethodGet, "/experiences/abc", nil)
	recGet := httptest.NewRecorder()
	srv.ServeHTTP(recGet, reqGet)
	if recGet.Code != helper.StatusServiceUnavailable {
		t.Fatalf("GET /experiences/abc = %d, want 503", recGet.Code)
	}

	// PUT /experiences/abc as owner -> 400
	reqPut := httptest.NewRequest(http.MethodPut, "/experiences/abc", strings.NewReader(`{}`))
	reqPut.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recPut := httptest.NewRecorder()
	srv.ServeHTTP(recPut, reqPut)
	if recPut.Code != helper.StatusBadRequest {
		t.Fatalf("PUT /experiences/abc = %d, want 400", recPut.Code)
	}

	// DELETE /experiences/abc as owner -> 400
	reqDel := httptest.NewRequest(http.MethodDelete, "/experiences/abc", nil)
	reqDel.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recDel := httptest.NewRecorder()
	srv.ServeHTTP(recDel, reqDel)
	if recDel.Code != helper.StatusBadRequest {
		t.Fatalf("DELETE /experiences/abc = %d, want 400", recDel.Code)
	}

	// POST /experiences/upload without file -> 400
	reqUp := httptest.NewRequest(http.MethodPost, "/experiences/upload", nil)
	reqUp.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recUp := httptest.NewRecorder()
	srv.ServeHTTP(recUp, reqUp)
	if recUp.Code != helper.StatusBadRequest {
		t.Fatalf("POST /experiences/upload without file = %d, want 400", recUp.Code)
	}
}

func TestAllInquiryEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	ownerPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner")
	userPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000002", "user@example.com", "user")

	// POST /inquiries (public) with missing required fields -> 400
	reqCreate := httptest.NewRequest(http.MethodPost, "/inquiries", strings.NewReader(`{"sender_name":""}`))
	recCreate := httptest.NewRecorder()
	srv.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != helper.StatusBadRequest {
		t.Fatalf("POST /inquiries empty = %d, want 400", recCreate.Code)
	}

	// POST /inquiries/upload (public) without file -> 400
	reqUp := httptest.NewRequest(http.MethodPost, "/inquiries/upload", nil)
	recUp := httptest.NewRecorder()
	srv.ServeHTTP(recUp, reqUp)
	if recUp.Code != helper.StatusBadRequest {
		t.Fatalf("POST /inquiries/upload without file = %d, want 400", recUp.Code)
	}

	// GET /inquiries-unread-count without token -> 401
	reqUnread := httptest.NewRequest(http.MethodGet, "/inquiries-unread-count", nil)
	recUnread := httptest.NewRecorder()
	srv.ServeHTTP(recUnread, reqUnread)
	if recUnread.Code != helper.StatusUnauthorized {
		t.Fatalf("GET /inquiries-unread-count without token = %d, want 401", recUnread.Code)
	}

	// GET /inquiries as logged-in user -> allowed past auth (503 no DB in test)
	reqList := httptest.NewRequest(http.MethodGet, "/inquiries", nil)
	reqList.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recList := httptest.NewRecorder()
	srv.ServeHTTP(recList, reqList)
	if recList.Code != helper.StatusServiceUnavailable {
		t.Fatalf("GET /inquiries logged-in user = %d, want 503", recList.Code)
	}

	// GET /inquiries/abc as owner -> 400
	reqDetail := httptest.NewRequest(http.MethodGet, "/inquiries/abc", nil)
	reqDetail.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recDetail := httptest.NewRecorder()
	srv.ServeHTTP(recDetail, reqDetail)
	if recDetail.Code != helper.StatusBadRequest {
		t.Fatalf("GET /inquiries/abc = %d, want 400", recDetail.Code)
	}

	// PATCH /inquiries/read-all as logged-in user -> allowed past auth (503 no DB in test)
	reqReadAll := httptest.NewRequest(http.MethodPatch, "/inquiries/read-all", nil)
	reqReadAll.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recReadAll := httptest.NewRecorder()
	srv.ServeHTTP(recReadAll, reqReadAll)
	if recReadAll.Code != helper.StatusServiceUnavailable {
		t.Fatalf("PATCH /inquiries/read-all logged-in user = %d, want 503", recReadAll.Code)
	}

	// DELETE /inquiries/abc as owner -> 400
	reqDel := httptest.NewRequest(http.MethodDelete, "/inquiries/abc", nil)
	reqDel.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recDel := httptest.NewRecorder()
	srv.ServeHTTP(recDel, reqDel)
	if recDel.Code != helper.StatusBadRequest {
		t.Fatalf("DELETE /inquiries/abc = %d, want 400", recDel.Code)
	}
}

func TestProfilePhotoAndMarqueeEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	ownerPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner")
	userPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000002", "user@example.com", "user")

	// POST /profile-photo as logged-in user -> allowed past auth (503 no DB in test)
	reqPhotoUser := httptest.NewRequest(http.MethodPost, "/profile-photo", strings.NewReader(`{"photo_url":"/uploads/profile/a.jpg"}`))
	reqPhotoUser.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recPhotoUser := httptest.NewRecorder()
	srv.ServeHTTP(recPhotoUser, reqPhotoUser)
	if recPhotoUser.Code != helper.StatusServiceUnavailable {
		t.Fatalf("POST /profile-photo logged-in user = %d, want 503", recPhotoUser.Code)
	}

	// PUT /profile-photo with invalid photo_url -> 400
	reqPhotoBad := httptest.NewRequest(http.MethodPut, "/profile-photo", strings.NewReader(`{"photo_url":"invalid-path.jpg"}`))
	reqPhotoBad.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recPhotoBad := httptest.NewRecorder()
	srv.ServeHTTP(recPhotoBad, reqPhotoBad)
	if recPhotoBad.Code != helper.StatusBadRequest {
		t.Fatalf("PUT /profile-photo invalid url = %d, want 400", recPhotoBad.Code)
	}

	// DELETE /profile-photo without token -> 401
	reqPhotoDelUnauth := httptest.NewRequest(http.MethodDelete, "/profile-photo", nil)
	recPhotoDelUnauth := httptest.NewRecorder()
	srv.ServeHTTP(recPhotoDelUnauth, reqPhotoDelUnauth)
	if recPhotoDelUnauth.Code != helper.StatusUnauthorized {
		t.Fatalf("DELETE /profile-photo unauth = %d, want 401", recPhotoDelUnauth.Code)
	}

	// POST /marquee with empty items as owner -> 400
	reqMarqueeBad := httptest.NewRequest(http.MethodPost, "/marquee", strings.NewReader(`{"items":["   "]}`))
	reqMarqueeBad.Header.Set("Authorization", "Bearer "+ownerPair.AccessToken)
	recMarqueeBad := httptest.NewRecorder()
	srv.ServeHTTP(recMarqueeBad, reqMarqueeBad)
	if recMarqueeBad.Code != helper.StatusBadRequest {
		t.Fatalf("POST /marquee empty items = %d, want 400", recMarqueeBad.Code)
	}

	// DELETE /marquee as logged-in user -> allowed past auth (503 no DB in test)
	reqMarqueeDelUser := httptest.NewRequest(http.MethodDelete, "/marquee", nil)
	reqMarqueeDelUser.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recMarqueeDelUser := httptest.NewRecorder()
	srv.ServeHTTP(recMarqueeDelUser, reqMarqueeDelUser)
	if recMarqueeDelUser.Code != helper.StatusServiceUnavailable {
		t.Fatalf("DELETE /marquee logged-in user = %d, want 503", recMarqueeDelUser.Code)
	}
}

func TestTechnologyEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	userPair, _ := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000002", "user@example.com", "user")

	// GET /technologies/abc -> 400
	reqGetBad := httptest.NewRequest(http.MethodGet, "/technologies/abc", nil)
	recGetBad := httptest.NewRecorder()
	srv.ServeHTTP(recGetBad, reqGetBad)
	if recGetBad.Code != helper.StatusBadRequest {
		t.Fatalf("GET /technologies/abc = %d, want 400", recGetBad.Code)
	}

	// POST /technologies without token -> 401
	reqUnauth := httptest.NewRequest(http.MethodPost, "/technologies", strings.NewReader(`{"name":"Programming Language","data":["Golang"]}`))
	recUnauth := httptest.NewRecorder()
	srv.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != helper.StatusUnauthorized {
		t.Fatalf("POST /technologies unauth = %d, want 401", recUnauth.Code)
	}

	// POST /technologies with empty data -> 400
	reqBad := httptest.NewRequest(http.MethodPost, "/technologies", strings.NewReader(`{"name":"Programming Language","data":[]}`))
	reqBad.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recBad := httptest.NewRecorder()
	srv.ServeHTTP(recBad, reqBad)
	if recBad.Code != helper.StatusBadRequest {
		t.Fatalf("POST /technologies empty data = %d, want 400", recBad.Code)
	}

	// PUT /technologies/abc -> 400
	reqPutBad := httptest.NewRequest(http.MethodPut, "/technologies/abc", strings.NewReader(`{"name":"Programming Language","data":["Golang"]}`))
	reqPutBad.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recPutBad := httptest.NewRecorder()
	srv.ServeHTTP(recPutBad, reqPutBad)
	if recPutBad.Code != helper.StatusBadRequest {
		t.Fatalf("PUT /technologies/abc = %d, want 400", recPutBad.Code)
	}

	// DELETE /technologies/abc -> 400
	reqDelBad := httptest.NewRequest(http.MethodDelete, "/technologies/abc", nil)
	reqDelBad.Header.Set("Authorization", "Bearer "+userPair.AccessToken)
	recDelBad := httptest.NewRecorder()
	srv.ServeHTTP(recDelBad, reqDelBad)
	if recDelBad.Code != helper.StatusBadRequest {
		t.Fatalf("DELETE /technologies/abc = %d, want 400", recDelBad.Code)
	}
}

func TestSessionValidationForceLogout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTestServer(ctx)
	defer helper.SetSessionValidator(nil)

	// Simulate an evicted session (only "session-2" and "session-3" are active; "session-1" was kicked out)
	helper.SetSessionValidator(func(_ context.Context, sessionID string) (bool, error) {
		return sessionID == "session-2" || sessionID == "session-3", nil
	})

	evictedPair, err := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner", "session-1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	reqEvicted := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	reqEvicted.Header.Set("Authorization", "Bearer "+evictedPair.AccessToken)
	recEvicted := httptest.NewRecorder()
	srv.ServeHTTP(recEvicted, reqEvicted)
	if recEvicted.Code != helper.StatusUnauthorized {
		t.Fatalf("GET /auth/me with evicted session = %d, want 401", recEvicted.Code)
	}

	activePair, err := helper.GenerateTokenPair(testAccessSecret, testRefreshSecret, 15*time.Minute, 24*time.Hour, "01937480-0000-7000-8000-000000000001", "rpurnamasidiq@gmail.com", "owner", "session-2")
	if err != nil {
		t.Fatalf("GenerateTokenPair active: %v", err)
	}

	reqActive := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	reqActive.Header.Set("Authorization", "Bearer "+activePair.AccessToken)
	recActive := httptest.NewRecorder()
	srv.ServeHTTP(recActive, reqActive)
	// Passes auth middleware and hits nil DB -> 503
	if recActive.Code != helper.StatusServiceUnavailable {
		t.Fatalf("GET /auth/me with active session = %d, want 503", recActive.Code)
	}
}
