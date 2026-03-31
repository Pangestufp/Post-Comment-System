package dto

type Paginate struct {
	Total  int    `json:"total"`
	LastID string `json:"last_id"`
}
