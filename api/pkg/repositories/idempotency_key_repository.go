package repositories

import (
	"context"

	"github.com/NdoleStudio/httpsms/pkg/entities"
)

// IdempotencyKeyRepository loads and persists an entities.IdempotencyKey
type IdempotencyKeyRepository interface {
	// Reserve stores a new entities.IdempotencyKey. It returns false and the stored key when the key already exists.
	Reserve(ctx context.Context, key *entities.IdempotencyKey) (bool, *entities.IdempotencyKey, error)

	// Complete stores the response of a request
	Complete(ctx context.Context, key *entities.IdempotencyKey) error

	// Release deletes a key so that the request can be retried
	Release(ctx context.Context, id string) error

	// DeleteExpired deletes keys which have expired
	DeleteExpired(ctx context.Context) error

	// DeleteAllForUser deletes all entities.IdempotencyKey of a user
	DeleteAllForUser(ctx context.Context, userID entities.UserID) error
}
