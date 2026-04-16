package service

import (
	"auth-service/internal/models"
	"auth-service/internal/repository"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) FindByPhoneNumber(phoneNumber string) (*models.User, error) {
	return s.userRepo.FindByPhoneNumber(phoneNumber)
}

func (s *UserService) SignUp(req models.RegisterRequest) error {

	path, err := saveToLocal(req.ProfilePhoto)
	if err != nil {
		return err
	}

	user := models.User{
		PhoneNumber:  req.PhoneNumber,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		ProfilePhoto: path,
	}

	err = s.userRepo.CreateUser(&user)
	if err != nil {
		return err
	}

	return nil

}

func saveToLocal(profilePhoto *multipart.FileHeader) (string, error) {
	// 1. Initialize variables for the path
	var savedPath string

	if profilePhoto != nil {
		// 2. Open the uploaded multipart file
		src, err := profilePhoto.Open()
		if err != nil {
			return "", fmt.Errorf("failed to open profile photo: %w", err) // Adjust return statement to match your method's signature
		}
		defer src.Close()

		// 3. Ensure the local uploads directory exists
		uploadDir := "uploads/profiles"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create upload directory: %w", err)
		}

		// 4. Generate a unique filename (timestamp + original name) to avoid collisions
		fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(profilePhoto.Filename))
		savedPath = filepath.Join(uploadDir, fileName)

		// 5. Create the destination file on disk
		dst, err := os.Create(savedPath)
		if err != nil {
			return "", fmt.Errorf("failed to create local file: %w", err)
		}
		defer dst.Close()

		// 6. Copy the uploaded file contents directly into the new local file
		if _, err = io.Copy(dst, src); err != nil {
			return "", fmt.Errorf("failed to save profile photo: %w", err)
		}
	}

	// You can now return `savedPath` or store it in your database!

	return savedPath, nil

}
