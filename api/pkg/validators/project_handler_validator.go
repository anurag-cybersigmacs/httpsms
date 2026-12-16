package validators

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/thedevsaddam/govalidator"
)

// ProjectHandlerValidator validates models used in handlers.ProjectHandler
type ProjectHandlerValidator struct {
	validator
	logger       telemetry.Logger
	tracer       telemetry.Tracer
	phoneService *services.PhoneService
}

// NewProjectHandlerValidator creates a new handlers.ProjectHandler validator
func NewProjectHandlerValidator(logger telemetry.Logger, tracer telemetry.Tracer, phoneService *services.PhoneService) (v *ProjectHandlerValidator) {
	return &ProjectHandlerValidator{
		logger:       logger.WithService(fmt.Sprintf("%T", v)),
		tracer:       tracer,
		phoneService: phoneService,
	}
}

// ValidateStore validates the requests.ProjectStore request
func (validator *ProjectHandlerValidator) ValidateStore(ctx context.Context, userID entities.UserID, request requests.ProjectStore) url.Values {
	ctx, span, ctxLogger := validator.tracer.StartWithLogger(ctx, validator.logger)
	defer span.End()

	v := govalidator.New(govalidator.Options{
		Data: &request,
		Rules: govalidator.MapData{
			"name": []string{
				"required",
				"min:1",
				"max:100",
			},
			"scope": []string{
				"required",
				"in:" + strings.Join([]string{string(entities.ProjectScopeSend), string(entities.ProjectScopeFull)}, ","),
			},
			"allowed_ips": []string{
				"max:50",
			},
			"phone_numbers": []string{
				"max:50",
				multipleContactPhoneNumberRule,
			},
			"rate_limit_per_minute": []string{
				"min:0",
				"max:100000",
			},
			"daily_limit": []string{
				"min:0",
				"max:10000000",
			},
		},
	})

	result := v.ValidateStruct()

	for _, ip := range request.AllowedIPs {
		if strings.Contains(ip, "/") {
			if _, _, err := net.ParseCIDR(ip); err != nil {
				result.Add("allowed_ips", fmt.Sprintf("[%s] is not a valid CIDR range e.g. 10.0.0.0/24", ip))
			}
			continue
		}
		if net.ParseIP(ip) == nil {
			result.Add("allowed_ips", fmt.Sprintf("[%s] is not a valid IP address", ip))
		}
	}

	if len(result) > 0 {
		return result
	}

	for _, phoneNumber := range request.PhoneNumbers {
		_, err := validator.phoneService.Load(ctx, userID, phoneNumber)
		if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
			result.Add("phone_numbers", fmt.Sprintf("the phone number [%s] is not on your account. Install the Android app on the phone first", phoneNumber))
			continue
		}
		if err != nil {
			ctxLogger.Error(stacktrace.Propagatef(err, "cannot load phone [%s] for user [%s]", phoneNumber, userID))
			result.Add("phone_numbers", fmt.Sprintf("could not check the phone number [%s], please try again later", phoneNumber))
		}
	}

	return result
}

// ValidateUpdate validates the requests.ProjectUpdate request
func (validator *ProjectHandlerValidator) ValidateUpdate(ctx context.Context, userID entities.UserID, request requests.ProjectUpdate) url.Values {
	return validator.ValidateStore(ctx, userID, request.ProjectStore)
}
