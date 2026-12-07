package set

// CreateUserRequest is the payload for POST /users.
type CreateUserRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	LinkedIn string `json:"linkedin"`
	Telegram string `json:"telegram"`
	AboutMe  string `json:"about_me"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

// UpdateUserRequest is the payload for PUT /users/:id.
type UpdateUserRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	LinkedIn string `json:"linkedin"`
	Telegram     string `json:"telegram"`
	AboutMe      string `json:"about_me"`
	Role         string `json:"role"`
	PasswordHash string `json:"password_hash"`
}
