package dto

// LoginRequest is the body for POST /auth/login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse is returned on successful login
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// StubResponse is returned from unimplemented auth endpoints
type StubResponse struct {
	Message string `json:"message"`
	Stub    bool   `json:"stub"`
}
