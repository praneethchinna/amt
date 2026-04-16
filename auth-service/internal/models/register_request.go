package models

import "mime/multipart"

// RegisterRequest represents the payload for user registration.
// We use 'form' tags so the framework can bind multipart/form-data.
type RegisterRequest struct {
	FirstName    string                `form:"first_name" validate:"required"`
	LastName     string                `form:"last_name" validate:"required"`
	Email        string                `form:"email" validate:"required,email"`
	PhoneNumber  string                `form:"phone_number" validate:"required"`
	ProfilePhoto *multipart.FileHeader `form:"profile_photo"` // Expects a file upload
}
