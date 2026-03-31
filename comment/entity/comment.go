package entity

import "time"

type Comment struct {
	ID          string
	PostID      string
	UserID      string
	Name        string
	CommentText string
	CreatedAt   time.Time
}
