package service

import (
	"comment/dto"
	"comment/entity"
	"comment/repository"
	"time"

	"github.com/google/uuid"
)

type CommentService interface {
	CreateComment(req dto.CommentRequest, postID string, userID string, name string) error
	GetCommentByPostID(ID string) ([]dto.CommentResponse, error)
}

type commentService struct {
	repositoryC repository.CommentRepository
}

func NewCommentService(repositoryC repository.CommentRepository) *commentService {
	return &commentService{
		repositoryC: repositoryC,
	}
}

func (s *commentService) CreateComment(req dto.CommentRequest, postID string, userID string, name string) error {
	post := entity.Comment{
		ID:          uuid.New().String(),
		PostID:      postID,
		UserID:      userID,
		Name:        name,
		CommentText: req.CommentText,
		CreatedAt:   time.Now(),
	}

	if err := s.repositoryC.CreateComment(&post); err != nil {
		return err
	}

	return nil
}

func (s *commentService) GetCommentByPostID(ID string) ([]dto.CommentResponse, error) {
	comments, err := s.repositoryC.GetCommentByPostID(ID)

	if err != nil {
		return nil, err
	}

	res := []dto.CommentResponse{}
	for _, data := range comments {
		res = append(res, dto.CommentResponse{
			ID:          data.ID,
			UserID:      data.UserID,
			Name:        data.Name,
			CommentText: data.Name,
		})
	}

	return res, nil
}
