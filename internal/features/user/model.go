package user

import "API-portofolio-website/internal/helper"

//* (Di project yang sangat besar, kadang memang dipisah jadi 2 struct: UserModel untuk DB dan UserResponse untuk JSON. Di sini digabung agar tidak perlu bolak-balik menyalin field, cukup sembunyikan PasswordHash dengan json:"-".)
// User represents a row in the PostgreSQL `users` table.
type User struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Username     string         `json:"username"`
	Phone        string         `json:"phone"`
	Email        string         `json:"email"`
	LinkedIn     string         `json:"linkedin"`
	Telegram     string         `json:"telegram"`
	AboutMe      string         `json:"about_me"`
	Role         string         `json:"role"`
	PasswordHash string         `json:"-"`
	CreatedAt    helper.WIBTime `json:"created_at"`
	UpdatedAt    helper.WIBTime `json:"updated_at"`
}
