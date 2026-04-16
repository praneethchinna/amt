package repository

import (
	"auth-service/internal/models"

	"gorm.io/gorm"
)

type IUserRepository interface {
	CreateUser(user *models.User) error
	FindByPhoneNumber(phoneNumber string) (*models.User, error)
	DoesPhoneNumberExists(phoneNumber string) (bool, error)
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (repo *UserRepository) CreateUser(user *models.User) error {
	return repo.db.Create(user).Error
}

func (repo *UserRepository) FindByPhoneNumber(phoneNumber string) (*models.User, error) {
	var user models.User
	err := repo.db.Where("phonenumber = ?", phoneNumber).First(&user).Error
	return &user, err
}
func (repo *UserRepository) DoesPhoneNumberExists(phoneNumber string) (bool, error) {
	var user models.User
	err := repo.db.Where("phonenumber = ?", phoneNumber).First(&user).Error
	if err != nil {
		return false, err
	}
	return true, nil
}
