package auth

import "time"

// LoginRequest contains the credentials required to authenticate a user.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse contains the authenticated user's session information.
type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserDTO   `json:"user"`
}

// UserDTO contains safe user information for API responses.
type UserDTO struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	Phone        string   `json:"phone"`
	Timezone     string   `json:"timezone"`
	Language     string   `json:"language"`
	ProfileImage string   `json:"profile_image"`
	Roles        []string `json:"roles"`
	Active       bool     `json:"active"`
}

// UpdateProfileRequest contains the fields users may edit on their own profile.
// Email, account status, password, and roles are intentionally excluded.
type UpdateProfileRequest struct {
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Timezone     string `json:"timezone"`
	Language     string `json:"language"`
	ProfileImage string `json:"profile_image"`
}

// SessionDTO represents the current authenticated session.
type SessionDTO struct {
	ID        int       `json:"id"`
	User      UserDTO   `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SessionInfoDTO exposes safe metadata for one active login session.
type SessionInfoDTO struct {
	ID        int       `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"`
}

// ChangePasswordRequest contains the current and new passwords.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}
