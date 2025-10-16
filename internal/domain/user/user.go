package user

import "time"

type User struct {
	ID        string
	Name      string
	Email     string
	Birthdate time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
