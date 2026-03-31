package repository

import (
	"auth/entity"
	"auth/errorhandler"

	"gorm.io/gorm"
)

type AuthRepository interface {
	EmailExist(email string) bool
	Register(req *entity.User) error
	GetUserByEmail(email string) (*entity.User, error)
	GetUserByID(ID string) (*entity.VUser, error)
	UpdateUserName(newName, ID string) error
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *authRepository {
	return &authRepository{
		db: db,
	}
}

func (r *authRepository) EmailExist(email string) bool {
	var user entity.VUser

	err := r.db.First(&user, "email = ? and status = 1", email).Error

	return err == nil
}

func (r *authRepository) Register(user *entity.User) error {
	err := r.db.Create(&user).Error

	return err
}

func (r *authRepository) GetUserByEmail(email string) (*entity.User, error) {
	var user entity.User

	err := r.db.First(&user, "email = ?", email).Error

	return &user, err
}

func (r *authRepository) GetUserByID(ID string) (*entity.VUser, error) {
	var user entity.VUser

	err := r.db.First(&user, "id = ?", ID).Error

	return &user, err
}

func (r *authRepository) UpdateUserName(newName, ID string) error {
	result := r.db.Model(&entity.User{}).
		Where("id = ?", ID).
		Updates(map[string]interface{}{
			"name": newName,
		})

	if result.Error != nil {
		return &errorhandler.InternalServerError{Message: result.Error.Error()}
	}

	if result.RowsAffected == 0 {
		return &errorhandler.InternalServerError{Message: "No Row Effect"}
	}

	return nil
}
