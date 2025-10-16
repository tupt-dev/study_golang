package handlers

import (
	"ec_backend/internal/handlers/dto"
	"ec_backend/internal/handlers/dto/auth"
	"ec_backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service services.AuthService
}

func (h *AuthHandler) Login(c *gin.Context) {
	var response dto.ResponseDTO
	var loginRequest auth.LoginRequestDTO
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		response.Message = "Invalid request"
		response.Data = err.Error()
		c.JSON(http.StatusBadRequest, response)
		return
	}
	token, err := h.service.Login(loginRequest.Username, loginRequest.Password)
	if err != nil {
		response.Message = "Login failed"
		response.Data = err.Error()
		c.JSON(http.StatusUnauthorized, response)
		return
	}
	var loginResponse auth.LoginResponseDTO
	loginResponse.Token = token
	response.Message = "Login successful"
	response.Data = loginResponse
	c.JSON(http.StatusOK, response)
}
