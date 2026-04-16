package models

// LoginRequest represents the payload for initiating a login with a mobile number.

// OTPLoginRequest represents the payload for verifying login using an OTP.
type OTPLoginRequest struct {
	MobileNumber string `json:"mobile_number" validate:"required"`
	OTP          string `json:"otp" validate:"required"`
}

// auth-service/
// │
// ├── cmd/
// │   └── server/
// │       └── main.go          # Entry point
// │
// ├── internal/                # Private app code (important)
// │   ├── config/              # Env/config loading
// │   ├── database/            # DB connection
// │   ├── models/              # DB structs (User, Session)
// │   ├── repository/          # DB queries (data layer)
// │   ├── service/             # Business logic
// │   ├── handler/             # HTTP handlers (controllers)
// │   ├── middleware/          # Auth, logging, CORS
// │   ├── utils/               # Helpers (JWT, hashing)
// │   └── routes/              # Route definitions
// │
// ├── pkg/                     # Reusable (optional, public)
// │
// ├── migrations/              # SQL files
// │
// ├── go.mod
// ├── go.sum
// └── .env
