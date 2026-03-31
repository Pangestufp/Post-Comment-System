package entity

import "time"

type Post struct {
	ID        string
	CreatedBy string
	Name      string
	PostText  string
	Status    int
	CreatedAt time.Time
}
