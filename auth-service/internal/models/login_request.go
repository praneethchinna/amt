package models

type LoginRequest struct {
	MobileNumber string `json:"mobile_number" validate:"required"`
}
