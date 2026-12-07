package set

import (
	"API-portofolio-website/internal/features/user"
	"API-portofolio-website/internal/helper"
)

// LoginRequest is the payload for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RefreshRequest is the payload for POST /auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// LoginResponse returns the JWT token pair (UTC+7 expiry) and authenticated user profile.
type LoginResponse struct {
	AccessToken      string         `json:"access_token"`
	RefreshToken     string         `json:"refresh_token"`
	AccessExpiresAt  helper.WIBTime `json:"access_expires_at"`
	RefreshExpiresAt helper.WIBTime `json:"refresh_expires_at"`
	User             *user.User     `json:"user"`
}
