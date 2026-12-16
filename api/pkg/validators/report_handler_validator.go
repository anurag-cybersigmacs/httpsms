package validators

import (
	"context"
	"fmt"
	"net/url"

	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/thedevsaddam/govalidator"
)

// ReportHandlerValidator validates models used in handlers.ReportHandler
type ReportHandlerValidator struct {
	validator
	logger telemetry.Logger
	tracer telemetry.Tracer
}

// NewReportHandlerValidator creates a new handlers.ReportHandler validator
func NewReportHandlerValidator(logger telemetry.Logger, tracer telemetry.Tracer) (v *ReportHandlerValidator) {
	return &ReportHandlerValidator{
		logger: logger.WithService(fmt.Sprintf("%T", v)),
		tracer: tracer,
	}
}

// ValidateIndex validates the requests.ReportIndex request
func (validator *ReportHandlerValidator) ValidateIndex(_ context.Context, request requests.ReportIndex) url.Values {
	v := govalidator.New(govalidator.Options{
		Data: &request,
		Rules: govalidator.MapData{
			"days":       []string{"required", "numeric_between:1,90"},
			"project_id": optionalRules(request.ProjectID, "uuid"),
			"owner":      optionalRules(request.Owner, phoneNumberRule),
		},
	})
	return v.ValidateStruct()
}
