package dto

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type UserDataResponse struct {
	Data UserResponse `json:"data"`
}

type LoginDataResponse struct {
	Data LoginResponse `json:"data"`
}

type RefreshTokenDataResponse struct {
	Data RefreshTokenResponse `json:"data"`
}
