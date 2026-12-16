package requests

import (
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
)

// MessageTemplateStore is the payload for creating or updating an entities.MessageTemplate
type MessageTemplateStore struct {
	request
	// Name is used to send the template e.g. order-shipped. It can contain lowercase letters, digits, dots, dashes and underscores.
	Name string `json:"name" example:"order-shipped"`

	// Content is the message with variables in double curly braces e.g. {{name}}
	Content string `json:"content" example:"Hi {{name}}, your order {{order_id}} has shipped."`
}

// Sanitize sets defaults to MessageTemplateStore
func (input *MessageTemplateStore) Sanitize() MessageTemplateStore {
	input.Name = strings.ToLower(strings.TrimSpace(input.Name))
	input.Content = strings.TrimSpace(input.Content)
	return *input
}

// ToStoreParams converts MessageTemplateStore to services.MessageTemplateStoreParams
func (input *MessageTemplateStore) ToStoreParams(user entities.AuthContext) *services.MessageTemplateStoreParams {
	return &services.MessageTemplateStoreParams{
		UserID:  user.ID,
		Name:    input.Name,
		Content: input.Content,
	}
}
