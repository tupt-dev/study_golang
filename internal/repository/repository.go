package repository

func NewUserRepository() UserRepository {
	return &userRepository{}
}
