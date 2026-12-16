package requests

import (
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"

	"github.com/NdoleStudio/httpsms/pkg/services"
)

// MessageBulkSend is the payload for sending bulk SMS messages
type MessageBulkSend struct {
	request
	// From is optional. When it is empty, SigmaMsg spreads the messages over your online phones.
	From    string   `json:"from" example:"+18005550199" validate:"optional"`
	To      []string `json:"to" example:"+18005550100,+18005550100"`
	Content string   `json:"content" example:"This is a sample text message"`

	// Template is the optional name of a template. When it is set, content is created from the template and variables.
	Template string `json:"template" example:"order-shipped" validate:"optional"`

	// Variables are the values of the variables of the template. The same values are used for every recipient.
	Variables map[string]string `json:"variables" validate:"optional"`

	// Attachments are optional. When you provide a list of attachments, the message will be sent out as an MMS
	Attachments []string `json:"attachments" validate:"optional"`

	// Encrypted is used to determine if the content is end-to-end encrypted. Make sure to set the encryption key on the SigmaMsg mobile app
	Encrypted bool `json:"encrypted" example:"false" validate:"optional"`

	// RequestID is an optional parameter used to track a request from the client's perspective
	RequestID string `json:"request_id" example:"153554b5-ae44-44a0-8f4f-7bbac5657ad4" validate:"optional"`
}

// Sanitize sets defaults to MessageReceive
func (input *MessageBulkSend) Sanitize() MessageBulkSend {
	var to []string
	for _, address := range input.To {
		to = append(to, input.sanitizeAddress(address))
	}

	var attachments []string
	for _, attachment := range input.Attachments {
		if strings.TrimSpace(attachment) != "" {
			attachments = append(attachments, strings.TrimSpace(attachment))
		}
	}

	input.Attachments = attachments
	input.To = to
	input.From = input.sanitizeAddress(input.From)
	input.Template = strings.ToLower(strings.TrimSpace(input.Template))
	return *input
}

// ToMessageSendParams converts MessageBulkSend to services.MessageSendParams. routes has one route for each recipient.
func (input *MessageBulkSend) ToMessageSendParams(user entities.AuthContext, source string, content string, routes []services.MessageRoute) []services.MessageSendParams {
	var template *string
	if input.Template != "" {
		template = &input.Template
	}

	var result []services.MessageSendParams
	for index, to := range input.To {
		route := routes[index]
		result = append(result, services.MessageSendParams{
			Source:            source,
			Owner:             route.Owner,
			Encrypted:         input.Encrypted,
			RequestID:         input.sanitizeStringPointer(input.RequestID),
			UserID:            user.ID,
			RequestReceivedAt: time.Now().UTC(),
			Contact:           to,
			Content:           content,
			Attachments:       input.Attachments,
			Index:             route.Index,
			ProjectID:         user.ProjectID,
			AutoRouted:        route.AutoRouted,
			Template:          template,
		})
	}

	return result
}
