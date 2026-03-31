package repository

import (
	"post/entity"
	"post/errorhandler"

	"gorm.io/gorm"
)

type PostRepository interface {
	CreatePost(post *entity.Post, postDetail []entity.PostDetail) error
	GetPostByID(ID string) (*entity.Post, error)
	GetPostDetailByID(ID string) ([]entity.PostDetail, error)
}

type postRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) *postRepository {
	return &postRepository{
		db: db,
	}
}

func (r *postRepository) CreatePost(post *entity.Post, postDetail []entity.PostDetail) error {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(post).Error; err != nil {
			return &errorhandler.InternalServerError{Message: "Gagal menyimpan"}
		}

		if len(postDetail) > 0 {
			if err := tx.Create(&postDetail).Error; err != nil {
				return &errorhandler.InternalServerError{Message: "Gagal menyimpan"}
			}
		}

		return nil
	})

	return err
}

func (r *postRepository) GetPostByID(ID string) (*entity.Post, error) {
	var post entity.Post

	err := r.db.First(&post, "id = ?", ID).Error
	if err != nil {
		return nil, &errorhandler.NotFoundError{Message: "Data tidak ditemukan"}
	}

	return &post, nil
}

func (r *postRepository) GetPostDetailByID(ID string) ([]entity.PostDetail, error) {
	var postDetails []entity.PostDetail

	err := r.db.Where("post_id = ?", ID).Find(&postDetails).Error
	if err != nil {
		return nil, &errorhandler.NotFoundError{Message: "Data tidak ditemukan"}
	}

	return postDetails, nil
}
