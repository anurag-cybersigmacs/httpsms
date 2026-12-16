package validators

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/thedevsaddam/govalidator"
)

// OTPHandlerValidator validates models used in handlers.OTPHandler
type OTPHandlerValidator struct {
	validator
	logger telemetry.Logger
	tracer telemetry.Tracer
}

// NewOTPHandlerValidator creates a new handlers.OTPHandler validator
func NewOTPHandlerValidator(logger telemetry.Logger, tracer telemetry.Tracer) (v *OTPHandlerValidator) {
	return &OTPHandlerValidator{
		logger: logger.WithService(fmt.Sprintf("%T", v)),
		tracer: tracer,
	}
}

// ValidateSend validates the requests.OTPSend request
func (validator *OTPHandlerValidator) ValidateSend(_ context.Context, request requests.OTPSend) url.Values {
	v := govalidator.New(govalidator.Options{
		Data: &request,
		Rules: govalidator.MapData{
			"to": []string{
				"required",
				contactPhoneNumberRule,
			},
			"from": optionalRules(request.From, phoneNumberRule),
			"content": []string{
				"max:2048",
			},
			"template": []string{
				"max:100",
			},
			"length": []string{
				"numeric_between:4,10",
			},
			"expires_in": []string{
				"numeric_between:30,3600",
			},
			"max_attempts": []string{
				"numeric_between:1,10",
			},
		},
	})

	result := v.ValidateStruct()
	if request.Content != "" && request.Template != "" {
		result.Add("content", "send either content or template, not both")
	}
	if request.Content != "" && !strings.Contains(strings.ReplaceAll(request.Content, " ", ""), "{{code}}") {
		result.Add("content", "the content must contain {{code}} where the code is placed")
	}
	return result
}

// ValidateVerify validates the requests.OTPVerify request
func (validator *OTPHandlerValidator) ValidateVerify(_ context.Context, request requests.OTPVerify) url.Values {
	v := govalidator.New(govalidator.Options{
		Data: &request,
		Rules: govalidator.MapData{
			"to":   optionalRules(request.To, contactPhoneNumberRule),
			"id":   optionalRules(request.ID, "uuid"),
			"code": []string{"required", "min:4", "max:10"},
		},
	})

	result := v.ValidateStruct()
	if request.To == "" && request.ID == "" {
		result.Add("to", "send the phone number the code was sent to in [to], or the [id] of the code")
	}
	return result
}
