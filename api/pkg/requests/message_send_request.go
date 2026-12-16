package requests

import (
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"

	"github.com/NdoleStudio/httpsms/pkg/services"
)

// MessageSend is the payload for sending and SMS message
type MessageSend struct {
	request
	// From is optional. When it is empty, SigmaMsg picks an online phone and moves the message to another phone if that phone fails.
	From    string `json:"from" example:"+18005550199" validate:"optional"`
	To      string `json:"to" example:"+18005550100"`
	Content string `json:"content" example:"This is a sample text message"`

	// Template is the optional name of a template. When it is set, content is created from the template and variables.
	Template string `json:"template" example:"order-shipped" validate:"optional"`

	// Variables are the values of the variables of the template e.g. {"name": "Ali", "order_id": "1042"}
	Variables map[string]string `json:"variables" validate:"optional"`

	// Attachments are optional. When you provide a list of attachments, the message will be sent out as an MMS
	Attachments []string `json:"attachments" validate:"optional" example:"https://example.com/image.jpg,https://example.com/video.mp4"`

	// Encrypted is an optional parameter used to determine if the content is end-to-end encrypted. Make sure to set the encryption key on the SigmaMsg mobile app
	Encrypted bool `json:"encrypted" example:"false" validate:"optional"`
	// RequestID is an optional parameter used to track a request from the client's perspective
	RequestID string `json:"request_id" example:"153554b5-ae44-44a0-8f4f-7bbac5657ad4" validate:"optional"`
	// SendAt is an optional parameter used to schedule a message to be sent in the future. The time is considered to be in your profile's local timezone and you can queue messages for up to 20 days (480 hours) in the future.
	SendAt *time.Time `json:"send_at" example:"2025-12-19T16:39:57-08:00" validate:"optional"`
}

// Sanitize sets defaults to MessageReceive
func (input *MessageSend) Sanitize() MessageSend {
	input.To = input.sanitizeAddress(input.To)
	input.RequestID = strings.TrimSpace(input.RequestID)
	input.From = input.sanitizeAddress(input.From)
	input.Template = strings.ToLower(strings.TrimSpace(input.Template))
	var attachments []string
	for _, attachment := range input.Attachments {
		if strings.TrimSpace(attachment) != "" {
			attachments = append(attachments, strings.TrimSpace(attachment))
		}
	}
	input.Attachments = attachments
	return *input
}

// ToMessageSendParams converts MessageSend to services.MessageSendParams
func (input *MessageSend) ToMessageSendParams(user entities.AuthContext, source string, content string, route services.MessageRoute) services.MessageSendParams {
	var template *string
	if input.Template != "" {
		template = &input.Template
	}
	return services.MessageSendParams{
		Source:            source,
		Owner:             route.Owner,
		Encrypted:         input.Encrypted,
		RequestID:         input.sanitizeStringPointer(input.RequestID),
		UserID:            user.ID,
		SendAt:            input.SendAt,
		RequestReceivedAt: time.Now().UTC(),
		Contact:           input.sanitizeAddress(input.To),
		Content:           content,
		Attachments:       input.Attachments,
		ProjectID:         user.ProjectID,
		AutoRouted:        route.AutoRouted,
		Template:          template,
	}
}
