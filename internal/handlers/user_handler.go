package handlers

import (
	"ec_backend/internal/handlers/dto"
	userDTO "ec_backend/internal/handlers/dto/user"
	"ec_backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service services.UserService
}

func NewUserHandler(service services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(c *gin.Context) {
	var body userDTO.UserRegisterRequestDTO
	var response dto.ResponseDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Message = err.Error()
		c.JSON(http.StatusBadRequest, response)
		return
	}

	params := services.CreateUserParams{
		Username: body.Username,
		Email:    body.Email,
		Birthday: body.Birthday,
		Password: body.Password,
	}

	user, err := h.service.CreateUser(params)

	if err != nil {
		response.Message = err.Error()
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	c.JSON(http.StatusCreated, user)
}
