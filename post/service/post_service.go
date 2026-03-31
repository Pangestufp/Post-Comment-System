package service

import (
	"post/dto"
	"post/entity"
	"post/helper"
	"post/repository"
	"time"

	"github.com/google/uuid"
)

type PostService interface {
	CreatePost(req dto.PostRequest, fileNames []string, userID string, name string) error
	GetPostByID(ID string) (*dto.PostResponse, error)
}

type postService struct {
	repositoryP repository.PostRepository
}

func NewPostService(repositoryP repository.PostRepository) *postService {
	return &postService{
		repositoryP: repositoryP,
	}
}

func (s *postService) CreatePost(req dto.PostRequest, fileNames []string, userID string, name string) error {

	post := entity.Post{
		ID:        uuid.New().String(),
		CreatedBy: userID,
		Name:      name,
		PostText:  req.PostText,
		Status:    1,
		CreatedAt: time.Now(),
	}

	postDetail := []entity.PostDetail{}

	for _, fileName := range fileNames {

		postDetail = append(postDetail, entity.PostDetail{
			ID:       uuid.New().String(),
			PostID:   post.ID,
			FileName: fileName,
			Status:   1,
		})
	}

	if err := s.repositoryP.CreatePost(&post, postDetail); err != nil {
		return err
	}

	return nil
}

func (s *postService) GetPostByID(ID string) (*dto.PostResponse, error) {
	post, err := s.repositoryP.GetPostByID(ID)

	if err != nil {
		return nil, err
	}

	res := dto.PostResponse{
		ID:        post.ID,
		CreatedBy: post.CreatedBy,
		Name:      post.Name,
		PostText:  post.PostText,
		Status:    post.Status,
		CreatedAt: helper.FormatTimeRFC3339(post.CreatedAt),
	}

	postDetail, err := s.repositoryP.GetPostDetailByID(ID)

	postDetailRes := []*dto.PostDetailResponse{}

	if err == nil && len(postDetail) > 0 {
		for _, detail := range postDetail {

			path, err := helper.GeneratePresignedURL(detail.FileName)

			if err != nil {
				path = err.Error()
			}
			postDetailRes = append(postDetailRes, &dto.PostDetailResponse{
				ID:     detail.ID,
				Path:   path,
				Status: detail.Status,
			})
		}
	}

	res.PostDetail = postDetailRes

	return &res, nil
}
