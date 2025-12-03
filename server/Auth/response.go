package auth

type AuthResponse struct {
	Token string `json:"token"`
	User  any    `json:"user,omitempty"`
}
