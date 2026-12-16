package requests

import (
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/google/uuid"
)

// OTPSend is the payload for sending a one-time password
type OTPSend struct {
	request
	// To is the phone number which receives the code
	To string `json:"to" example:"+18005550100"`

	// From is optional. When it is empty, an online phone is picked automatically.
	From string `json:"from" example:"+18005550199" validate:"optional"`

	// Content is optional and must contain {{code}}. It can also contain {{minutes}}.
	Content string `json:"content" example:"Your login code is {{code}}. It expires in {{minutes}} minutes." validate:"optional"`

	// Template is the optional name of a template which contains {{code}}
	Template string `json:"template" example:"login-code" validate:"optional"`

	// Variables are the values of the other variables of the template
	Variables map[string]string `json:"variables" validate:"optional"`

	// Length is the number of digits of the code, between 4 and 10. The default is 6.
	Length int `json:"length" example:"6" validate:"optional"`

	// ExpiresIn is the number of seconds the code can be verified, between 30 and 3600. The default is 300.
	ExpiresIn int `json:"expires_in" example:"300" validate:"optional"`

	// MaxAttempts is the number of wrong codes after which the code is blocked, between 1 and 10. The default is 5.
	MaxAttempts uint `json:"max_attempts" example:"5" validate:"optional"`
}

// Sanitize sets defaults to OTPSend
func (input *OTPSend) Sanitize() OTPSend {
	input.To = input.sanitizeAddress(input.To)
	input.From = input.sanitizeAddress(input.From)
	input.Content = strings.TrimSpace(input.Content)
	input.Template = strings.ToLower(strings.TrimSpace(input.Template))
	if input.Length == 0 {
		input.Length = services.OTPDefaultLength
	}
	if input.ExpiresIn == 0 {
		input.ExpiresIn = int(services.OTPDefaultExpiry.Seconds())
	}
	if input.MaxAttempts == 0 {
		input.MaxAttempts = services.OTPDefaultMaxAttempts
	}
	return *input
}

// ToSendParams converts OTPSend to services.OTPSendParams
func (input *OTPSend) ToSendParams(user entities.AuthContext, source string, content string, route services.MessageRoute) *services.OTPSendParams {
	var template *string
	if input.Template != "" {
		template = &input.Template
	}
	requestID := "otp"
	return &services.OTPSendParams{
		Message: services.MessageSendParams{
			Owner:             route.Owner,
			Contact:           input.To,
			Content:           content,
			Source:            source,
			RequestID:         &requestID,
			UserID:            user.ID,
			RequestReceivedAt: time.Now().UTC(),
			ProjectID:         user.ProjectID,
			AutoRouted:        route.AutoRouted,
			Template:          template,
		},
		Length:      input.Length,
		ExpiresIn:   time.Duration(input.ExpiresIn) * time.Second,
		MaxAttempts: input.MaxAttempts,
	}
}

// OTPVerify is the payload for verifying a one-time password
type OTPVerify struct {
	request
	// To is the phone number the code was sent to. It is required when id is empty.
	To string `json:"to" example:"+18005550100" validate:"optional"`

	// ID is the id returned when the code was sent. It is required when to is empty.
	ID string `json:"id" example:"32343a19-da5e-4b1b-a767-3298a73703cb" validate:"optional"`

	// Code is the code the user entered
	Code string `json:"code" example:"123456"`
}

// Sanitize sets defaults to OTPVerify
func (input *OTPVerify) Sanitize() OTPVerify {
	if strings.TrimSpace(input.To) != "" {
		input.To = input.sanitizeAddress(input.To)
	}
	input.ID = strings.TrimSpace(input.ID)
	input.Code = strings.TrimSpace(input.Code)
	return *input
}

// ToVerifyParams converts OTPVerify to services.OTPVerifyParams
func (input *OTPVerify) ToVerifyParams(user entities.AuthContext) *services.OTPVerifyParams {
	var id *uuid.UUID
	if parsed, err := uuid.Parse(input.ID); err == nil {
		id = &parsed
	}
	return &services.OTPVerifyParams{
		UserID:    user.ID,
		ProjectID: user.ProjectID,
		Contact:   input.To,
		OTPID:     id,
		Code:      input.Code,
	}
}
