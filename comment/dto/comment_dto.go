package dto

type CommentRequest struct {
	CommentText string `json:"comment_text"`
}

type CommentResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	CommentText string `json:"comment_text"`
}
