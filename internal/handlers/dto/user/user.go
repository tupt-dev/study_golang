package user

type UserRegisterRequestDTO struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Birthday string `json:"birthday" binding:"required,datetime=2006-01-02"`
}

type UserRegisterResponseDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Birthday string `json:"birthday"`
}
