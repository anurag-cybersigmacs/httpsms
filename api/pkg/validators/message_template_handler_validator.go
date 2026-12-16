package validators

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/thedevsaddam/govalidator"
)

var templateNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,99}$`)

// MessageTemplateHandlerValidator validates models used in handlers.MessageTemplateHandler
type MessageTemplateHandlerValidator struct {
	validator
	logger telemetry.Logger
	tracer telemetry.Tracer
}

// NewMessageTemplateHandlerValidator creates a new handlers.MessageTemplateHandler validator
func NewMessageTemplateHandlerValidator(logger telemetry.Logger, tracer telemetry.Tracer) (v *MessageTemplateHandlerValidator) {
	return &MessageTemplateHandlerValidator{
		logger: logger.WithService(fmt.Sprintf("%T", v)),
		tracer: tracer,
	}
}

// ValidateStore validates the requests.MessageTemplateStore request
func (validator *MessageTemplateHandlerValidator) ValidateStore(_ context.Context, request requests.MessageTemplateStore) url.Values {
	v := govalidator.New(govalidator.Options{
		Data: &request,
		Rules: govalidator.MapData{
			"name": []string{
				"required",
				"min:1",
				"max:100",
			},
			"content": []string{
				"required",
				"min:1",
				"max:2048",
			},
		},
	})

	result := v.ValidateStruct()
	if request.Name != "" && !templateNamePattern.MatchString(request.Name) {
		result.Add("name", "the name can only contain lowercase letters, digits, dots, dashes and underscores e.g. order-shipped")
	}
	return result
}
