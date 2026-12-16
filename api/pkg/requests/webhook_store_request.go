package requests

import (
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/google/uuid"
)

// WebhookStore is the payload for creating a new entities.Webhook
type WebhookStore struct {
	request
	SigningKey   string   `json:"signing_key"`
	URL          string   `json:"url"`
	PhoneNumbers []string `json:"phone_numbers" example:"+18005550100,+18005550100"`
	Events       []string `json:"events"`

	// ProjectID is optional. When it is set, the webhook only receives the events of messages sent by this project, from any phone.
	ProjectID string `json:"project_id" example:"32343a19-da5e-4b1b-a767-3298a73703cb" validate:"optional"`
}

// Sanitize sets defaults to WebhookStore
func (input *WebhookStore) Sanitize() WebhookStore {
	input.URL = input.sanitizeURL(input.URL)
	input.SigningKey = strings.TrimSpace(input.SigningKey)
	input.Events = input.removeStringDuplicates(input.Events)
	input.ProjectID = strings.TrimSpace(input.ProjectID)

	var phoneNumbers []string
	for _, address := range input.PhoneNumbers {
		phoneNumbers = append(phoneNumbers, input.sanitizeAddress(address))
	}

	return *input
}

// ToStoreParams converts WebhookStore to services.WebhookStoreParams
func (input *WebhookStore) ToStoreParams(user entities.AuthContext) *services.WebhookStoreParams {
	return &services.WebhookStoreParams{
		UserID:       user.ID,
		SigningKey:   input.SigningKey,
		URL:          input.URL,
		PhoneNumbers: input.PhoneNumbers,
		Events:       input.Events,
		ProjectID:    input.projectID(),
	}
}

func (input *WebhookStore) projectID() *uuid.UUID {
	if input.ProjectID == "" {
		return nil
	}
	id, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return nil
	}
	return &id
}
