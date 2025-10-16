package services

type AuthService interface {
	Login(username, password string) (string, error)
	Register(username, password string) error
}

type authService struct {
}

func (s *authService) Login(username, password string) (string, error) {
	// Authentication logic here
	return "token", nil
}

func (s *authService) Register(username, password string) error {
	// Registration logic here
	return nil
}
