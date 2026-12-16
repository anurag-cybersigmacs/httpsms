package entities

import (
	"time"

	"github.com/google/uuid"
)

// OTPStatus is the status of a one-time password
type OTPStatus string

const (
	// OTPStatusPending means the code was sent and can still be verified
	OTPStatusPending = OTPStatus("pending")

	// OTPStatusVerified means the code was verified successfully
	OTPStatusVerified = OTPStatus("verified")

	// OTPStatusExpired means the code can no longer be used because it expired or was replaced by a new code
	OTPStatusExpired = OTPStatus("expired")

	// OTPStatusBlocked means the code can no longer be used because of too many wrong attempts
	OTPStatusBlocked = OTPStatus("blocked")
)

// OTPCode is a one-time password sent by SMS
type OTPCode struct {
	ID          uuid.UUID  `json:"id" gorm:"primaryKey;type:uuid;" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	UserID      UserID     `json:"user_id" gorm:"index:idx_otp_codes__user_id_contact" example:"WB7DRDWrJZRGbYrv2CKGkqbzvqdC"`
	ProjectID   *uuid.UUID `json:"project_id" gorm:"type:uuid" example:"32343a19-da5e-4b1b-a767-3298a73703cb" validate:"optional"`
	Contact     string     `json:"to" gorm:"index:idx_otp_codes__user_id_contact" example:"+18005550100"`
	MessageID   uuid.UUID  `json:"message_id" gorm:"type:uuid" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	CodeHash    string     `json:"-" swaggerignore:"true"`
	Status      OTPStatus  `json:"status" example:"pending"`
	Attempts    uint       `json:"attempts" example:"0"`
	MaxAttempts uint       `json:"max_attempts" example:"5"`
	ExpiresAt   time.Time  `json:"expires_at" example:"2022-06-05T14:31:02.302718+03:00"`
	VerifiedAt  *time.Time `json:"verified_at" example:"2022-06-05T14:27:02.302718+03:00" validate:"optional"`
	CreatedAt   time.Time  `json:"created_at" gorm:"index:idx_otp_codes__user_id_contact" example:"2022-06-05T14:26:02.302718+03:00"`
	UpdatedAt   time.Time  `json:"updated_at" example:"2022-06-05T14:26:10.303278+03:00"`
}

// IsExpired checks if the code can no longer be verified because of its expiry time
func (otp *OTPCode) IsExpired(now time.Time) bool {
	return now.After(otp.ExpiresAt)
}

// AttemptsLeft returns the number of wrong attempts which are still allowed
func (otp *OTPCode) AttemptsLeft() uint {
	if otp.Attempts >= otp.MaxAttempts {
		return 0
	}
	return otp.MaxAttempts - otp.Attempts
}
