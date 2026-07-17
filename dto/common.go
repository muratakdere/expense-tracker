package dto

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type UserDataResponse struct {
	Data UserResponse `json:"data"`
}

type LoginDataResponse struct {
	Data LoginResponse `json:"data"`
}
