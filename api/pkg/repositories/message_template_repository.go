package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/NdoleStudio/httpsms/pkg/entities"
)

// MessageTemplateRepository loads and persists an entities.MessageTemplate
type MessageTemplateRepository interface {
	// Store a new entities.MessageTemplate
	Store(ctx context.Context, template *entities.MessageTemplate) error

	// Update an entities.MessageTemplate
	Update(ctx context.Context, template *entities.MessageTemplate) error

	// Index entities.MessageTemplate of a user
	Index(ctx context.Context, userID entities.UserID) ([]*entities.MessageTemplate, error)

	// Load an entities.MessageTemplate by ID
	Load(ctx context.Context, userID entities.UserID, templateID uuid.UUID) (*entities.MessageTemplate, error)

	// LoadByName loads an entities.MessageTemplate by name
	LoadByName(ctx context.Context, userID entities.UserID, name string) (*entities.MessageTemplate, error)

	// Delete an entities.MessageTemplate
	Delete(ctx context.Context, userID entities.UserID, templateID uuid.UUID) error

	// DeleteAllForUser deletes all entities.MessageTemplate of a user
	DeleteAllForUser(ctx context.Context, userID entities.UserID) error
}
