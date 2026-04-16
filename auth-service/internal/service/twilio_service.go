package service

import (
	"auth-service/internal/config"
	"auth-service/internal/repository"
	"fmt"

	"github.com/twilio/twilio-go"
	verify "github.com/twilio/twilio-go/rest/verify/v2"
)

type TwilioService struct {
	client     *twilio.RestClient
	serviceSID string
	userRepo   repository.IUserRepository
}

func NewTwilioService(cfg *config.Config, userRepo repository.IUserRepository) *TwilioService {
	// Initialize the Twilio client using Account SID and Auth Token
	// twilio.NewRestClientWithParams automatically picks up TWILIO_ACCOUNT_SID and TWILIO_AUTH_TOKEN
	// but we can pass them explicitly to be safe since we are using custom names in the logic
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username:   cfg.TwilioAccountSID,
		Password:   cfg.TwilioAuthToken,
		AccountSid: cfg.TwilioAccountSID,
	})

	return &TwilioService{
		client:     client,
		serviceSID: cfg.TwilioServiceSID,
		userRepo:   userRepo,
	}
}

func (s *TwilioService) SendOTP(mobileNumber string) error {
	// Check if user exists first
	exists, err := s.userRepo.DoesPhoneNumberExists(mobileNumber)
	if err != nil {
		return fmt.Errorf("failed to check if phone number exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("user with phone number %s does not exist", mobileNumber)
	}

	params := &verify.CreateVerificationParams{}
	params.SetTo("+91" + mobileNumber)
	params.SetChannel("sms")

	_, err = s.client.VerifyV2.CreateVerification(s.serviceSID, params)
	if err != nil {
		return fmt.Errorf("failed to send OTP via Twilio: %w", err)
	}
	return nil
}

func (s *TwilioService) VerifyOTP(mobileNumber string, otp string) (bool, error) {
	params := &verify.CreateVerificationCheckParams{}
	params.SetTo("+91" + mobileNumber)
	params.SetCode(otp)

	resp, err := s.client.VerifyV2.CreateVerificationCheck(s.serviceSID, params)
	if err != nil {
		return false, fmt.Errorf("failed to verify OTP via Twilio: %w", err)
	}

	if resp.Status != nil && *resp.Status == "approved" {
		return true, nil
	}
	return false, nil
}
