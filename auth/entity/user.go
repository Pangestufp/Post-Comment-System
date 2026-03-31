package entity

import "time"

type User struct {
	ID        string
	Username  string
	Password  string
	Email     string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	Status    int
}
