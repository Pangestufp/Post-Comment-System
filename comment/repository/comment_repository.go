package repository

import (
	"comment/entity"
	"comment/errorhandler"

	"gorm.io/gorm"
)

type CommentRepository interface {
	CreateComment(comment *entity.Comment) error
	GetCommentByPostID(ID string) ([]entity.Comment, error)
}

type commentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *commentRepository {
	return &commentRepository{
		db: db,
	}
}

func (r *commentRepository) CreateComment(comment *entity.Comment) error {
	err := r.db.Create(comment).Error

	return err
}

func (r *commentRepository) GetCommentByPostID(ID string) ([]entity.Comment, error) {
	var comments []entity.Comment

	err := r.db.Where("post_id = ?", ID).Find(&comments).Error
	if err != nil {
		return nil, &errorhandler.NotFoundError{Message: "Data tidak ditemukan"}
	}

	return comments, nil
}
