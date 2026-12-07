package helper

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/julienschmidt/httprouter"
	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const claimsContextKey contextKey = "auth_claims"

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// TokenClaims holds the authenticated user's identity and role inside JWT.
type TokenClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	SessionID string `json:"session_id,omitempty"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

// SessionValidator checks whether a session ID is still active in the store.
type SessionValidator func(ctx context.Context, sessionID string) (bool, error)

var (
	sessionValidatorMu sync.RWMutex
	sessionValidator   SessionValidator
)

// SetSessionValidator registers (or clears when nil) the active session checker used by AuthRoute.
func SetSessionValidator(v SessionValidator) {
	sessionValidatorMu.Lock()
	defer sessionValidatorMu.Unlock()
	sessionValidator = v
}

func getSessionValidator() SessionValidator {
	sessionValidatorMu.RLock()
	defer sessionValidatorMu.RUnlock()
	return sessionValidator
}

// TokenPair represents an access + refresh token response with UTC+7 expiry timestamps.
type TokenPair struct {
	AccessToken      string  `json:"access_token"`
	RefreshToken     string  `json:"refresh_token"`
	AccessExpiresAt  WIBTime `json:"access_expires_at"`
	RefreshExpiresAt WIBTime `json:"refresh_expires_at"`
}

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(bytes), nil
}

// CheckPassword compares a bcrypt hash with a plaintext password.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateTokenPair creates a signed HS256 access token and refresh token.
func GenerateTokenPair(
	accessSecret, refreshSecret string,
	accessTTL, refreshTTL time.Duration,
	userID, email, role string,
	sessionID ...string,
) (*TokenPair, error) {
	sid := ""
	if len(sessionID) > 0 {
		sid = sessionID[0]
	}

	now := NowWIB()
	accessExp := now.Add(accessTTL)
	refreshExp := now.Add(refreshTTL)

	accessToken, err := signToken(accessSecret, TokenClaims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		SessionID: sid,
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExp),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	refreshToken, err := signToken(refreshSecret, TokenClaims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		SessionID: sid,
		TokenType: TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExp),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  NewWIBTime(accessExp),
		RefreshExpiresAt: NewWIBTime(refreshExp),
	}, nil
}

func signToken(secret string, claims TokenClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// VerifyAccessToken validates an access token with strict HS256 algorithm pinning.
func VerifyAccessToken(secret, tokenStr string) (*TokenClaims, error) {
	return verifyToken(secret, tokenStr, TokenTypeAccess)
}

// VerifyRefreshToken validates a refresh token with strict HS256 algorithm pinning.
func VerifyRefreshToken(secret, tokenStr string) (*TokenClaims, error) {
	return verifyToken(secret, tokenStr, TokenTypeRefresh)
}

func verifyToken(secret, tokenStr, expectedType string) (*TokenClaims, error) {
	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return nil, NewAppError(ErrCategoryUnauthorized, StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa", err)
	}
	if claims.TokenType != expectedType {
		return nil, NewAppError(
			ErrCategoryUnauthorized,
			StatusUnauthorized,
			"Tipe token tidak sesuai",
			errors.New("invalid token_type"),
		)
	}
	return claims, nil
}

// extractTokenFromRequest reads JWT from Authorization Bearer header or HttpOnly access_token cookie.
func extractTokenFromRequest(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if cookie, err := r.Cookie("access_token"); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	return ""
}

// AuthRoute wraps an httprouter.Handle to require a valid JWT access token.
func AuthRoute(accessSecret string, next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		tokenStr := extractTokenFromRequest(r)
		if tokenStr == "" {
			endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
			Unauthorized(w, "Kredensial tidak ditemukan (token diperlukan)", endpoint)
			return
		}

		claims, err := VerifyAccessToken(accessSecret, tokenStr)
		if err != nil {
			HandleError(w, r, err)
			return
		}

		if validator := getSessionValidator(); validator != nil {
			if claims.SessionID == "" {
				endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
				Unauthorized(w, "Sesi login tidak ditemukan, silakan login ulang", endpoint)
				return
			}
			active, err := validator(r.Context(), claims.SessionID)
			if err != nil {
				HandleError(w, r, err)
				return
			}
			if !active {
				endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
				Unauthorized(w, "Sesi telah berakhir atau dikeluarkan oleh login di perangkat lain", endpoint)
				return
			}
		}

		ctx := context.WithValue(r.Context(), claimsContextKey, claims)
		next(w, r.WithContext(ctx), ps)
	}
}

// RequireRole wraps an authenticated httprouter.Handle and checks if the user's role
// matches one of the allowed roles (e.g. "owner"). Returns 403 Forbidden otherwise.
func RequireRole(allowedRoles ...string) func(httprouter.Handle) httprouter.Handle {
	return func(next httprouter.Handle) httprouter.Handle {
		return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
			claims, ok := GetClaimsFromContext(r.Context())
			if !ok {
				endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
				Unauthorized(w, "Kredensial tidak ditemukan", endpoint)
				return
			}

			for _, role := range allowedRoles {
				if strings.EqualFold(claims.Role, role) {
					next(w, r, ps)
					return
				}
			}

			endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
			Forbidden(w, "Akses ditolak: role Anda tidak memiliki izin", endpoint)
		}
	}
}

// GetClaimsFromContext retrieves authenticated TokenClaims from request context.
func GetClaimsFromContext(ctx context.Context) (*TokenClaims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*TokenClaims)
	return claims, ok
}
