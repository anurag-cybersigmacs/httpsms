package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/NdoleStudio/httpsms/pkg/entities"
)

// ProjectRepository loads and persists an entities.Project
type ProjectRepository interface {
	// Store a new entities.Project
	Store(ctx context.Context, project *entities.Project) error

	// Update an entities.Project
	Update(ctx context.Context, project *entities.Project) error

	// Index entities.Project of a user
	Index(ctx context.Context, userID entities.UserID) ([]*entities.Project, error)

	// Load an entities.Project by ID
	Load(ctx context.Context, userID entities.UserID, projectID uuid.UUID) (*entities.Project, error)

	// LoadByKeyHash loads an entities.Project by the hash of its API key
	LoadByKeyHash(ctx context.Context, keyHash string) (*entities.Project, error)

	// UpdateLastUsed stores when and from which IP address the API key of a project was last used
	UpdateLastUsed(ctx context.Context, projectID uuid.UUID, timestamp time.Time, ip string) error

	// Delete an entities.Project
	Delete(ctx context.Context, userID entities.UserID, projectID uuid.UUID) error

	// DeleteAllForUser deletes all entities.Project of a user
	DeleteAllForUser(ctx context.Context, userID entities.UserID) error
}
