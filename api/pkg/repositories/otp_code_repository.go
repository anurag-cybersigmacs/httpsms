package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/NdoleStudio/httpsms/pkg/entities"
)

// OTPCodeRepository loads and persists an entities.OTPCode
type OTPCodeRepository interface {
	// Store a new entities.OTPCode
	Store(ctx context.Context, otp *entities.OTPCode) error

	// Update an entities.OTPCode
	Update(ctx context.Context, otp *entities.OTPCode) error

	// Load an entities.OTPCode by ID
	Load(ctx context.Context, userID entities.UserID, otpID uuid.UUID) (*entities.OTPCode, error)

	// LastPending loads the newest pending entities.OTPCode sent to a phone number. A nil projectID loads the codes of every project.
	LastPending(ctx context.Context, userID entities.UserID, projectID *uuid.UUID, contact string) (*entities.OTPCode, error)

	// CountSince counts the codes sent to a phone number since a time
	CountSince(ctx context.Context, userID entities.UserID, contact string, since time.Time) (int64, *time.Time, error)

	// ExpirePending marks every pending code of a project sent to a phone number as expired. A nil projectID expires the codes without a project.
	ExpirePending(ctx context.Context, userID entities.UserID, projectID *uuid.UUID, contact string) error

	// IncrementAttempts atomically adds a wrong attempt and returns the updated entities.OTPCode
	IncrementAttempts(ctx context.Context, otp *entities.OTPCode) (*entities.OTPCode, error)

	// DeleteAllForUser deletes all entities.OTPCode of a user
	DeleteAllForUser(ctx context.Context, userID entities.UserID) error
}
