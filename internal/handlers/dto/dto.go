package dto

type ResponseDTO struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}
