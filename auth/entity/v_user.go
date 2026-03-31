package entity

import "time"

type VUser struct {
	ID        string
	Username  string
	Email     string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	Status    int
}
