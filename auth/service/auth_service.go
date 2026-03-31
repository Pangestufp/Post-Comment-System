package service

import (
	"auth/dto"
	"auth/entity"
	"auth/errorhandler"
	"auth/helper"
	"auth/repository"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

type AuthService interface {
	Register(req *dto.RegisterRequest) error
	Login(req *dto.LoginRequest) (*dto.LoginResponse, error)
	GetUserByID(ID string) (*dto.UserResponse, error)
	UpdateName(req dto.UpdateNameRequest, ID string) (*dto.UserResponse, error)
}

type authService struct {
	repositoryA repository.AuthRepository
	redis       *redis.Client
	conn        *amqp.Connection
}

func NewAuthService(repositoryA repository.AuthRepository, redis *redis.Client, conn *amqp.Connection) *authService {
	return &authService{
		repositoryA: repositoryA,
		redis:       redis,
		conn:        conn,
	}
}

func (s *authService) Register(req *dto.RegisterRequest) error {
	if emailExist := s.repositoryA.EmailExist(req.Email); emailExist {
		return &errorhandler.BadRequestError{Message: "email already registered"}
	}

	if req.Password != req.PasswordConfirmation {
		return &errorhandler.BadRequestError{Message: "password not match"}
	}

	passwordHash, err := helper.HashPassword(req.Password)

	if err != nil {
		return &errorhandler.InternalServerError{Message: err.Error()}
	}

	user := entity.User{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  passwordHash,
		Username:  req.Username,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Status:    1,
	}

	if err := s.repositoryA.Register(&user); err != nil {
		return &errorhandler.InternalServerError{Message: err.Error()}
	}

	return nil
}

func (s *authService) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {

	user, err := s.repositoryA.GetUserByEmail(req.Email)

	if err != nil {
		return nil, &errorhandler.NotFoundError{Message: "wrong email or password"}
	}

	if err := helper.VerifyPassword(user.Password, req.Password); err != nil {
		return nil, &errorhandler.NotFoundError{Message: "wrong email or password"}
	}

	token, err := helper.GenerateToken(user)

	if err != nil {
		return nil, &errorhandler.InternalServerError{Message: err.Error()}
	}

	res := dto.LoginResponse{
		ID:    user.ID,
		Name:  user.Name,
		Token: token,
	}

	return &res, err
}

func (s *authService) GetUserByID(ID string) (*dto.UserResponse, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:%s", ID)

	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var response dto.UserResponse
		json.Unmarshal([]byte(cached), &response)
		return &response, nil
	}

	user, err := s.repositoryA.GetUserByID(ID)

	if err != nil {
		return nil, &errorhandler.NotFoundError{Message: "Data Not Found"}
	}

	response := dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Username:  user.Username,
		Email:     user.Email,
		Status:    user.Status,
		CreatedAt: helper.FormatTimeRFC3339(user.CreatedAt),
		UpdatedAt: helper.FormatTimeRFC3339(user.UpdatedAt),
	}

	jsonData, _ := json.Marshal(response)
	s.redis.Set(ctx, cacheKey, jsonData, 5*time.Minute)

	return &response, nil
}

func (s *authService) UpdateName(req dto.UpdateNameRequest, ID string) (*dto.UserResponse, error) {

	if err := s.repositoryA.UpdateUserName(req.Name, ID); err != nil {
		return nil, err
	}

	ctx := context.Background()
	cacheKey := fmt.Sprintf("user:%s", ID)
	s.redis.Del(ctx, cacheKey)

	if err := helper.PublishUserUpdated(s.conn, ID, req.Name); err != nil {
		log.Printf("[Auth] Failed to publish: %v", err)
	}

	return s.GetUserByID(ID)
}
