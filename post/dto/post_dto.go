package dto

import (
	"mime/multipart"
)

type PostRequest struct {
	PostText string                  `form:"post_text"`
	Pictures []*multipart.FileHeader `form:"pictures"`
}

type PostResponse struct {
	ID         string                `json:"id"`
	CreatedBy  string                `json:"created_by"`
	Name       string                `json:"name"`
	PostText   string                `json:"post_text"`
	Status     int                   `json:"status"`
	CreatedAt  string                `json:"created_at"`
	PostDetail []*PostDetailResponse `json:"post_content,omitempty"`
}

type PostDetailResponse struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Status int    `json:"status"`
}
