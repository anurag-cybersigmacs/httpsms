package handlers

import (
	"fmt"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/httpsms/pkg/validators"
	"github.com/NdoleStudio/stacktrace"
	"github.com/gofiber/fiber/v3"
)

// ReportHandler handles report http requests
type ReportHandler struct {
	handler
	logger    telemetry.Logger
	tracer    telemetry.Tracer
	validator *validators.ReportHandlerValidator
	service   *services.ReportService
}

// NewReportHandler creates a new ReportHandler
func NewReportHandler(logger telemetry.Logger, tracer telemetry.Tracer, validator *validators.ReportHandlerValidator, service *services.ReportService) (h *ReportHandler) {
	return &ReportHandler{
		logger:    logger.WithService(fmt.Sprintf("%T", h)),
		tracer:    tracer,
		validator: validator,
		service:   service,
	}
}

// RegisterRoutes registers the routes for the ReportHandler
func (h *ReportHandler) RegisterRoutes(router fiber.Router, middlewares ...fiber.Handler) {
	h.register(router, fiber.MethodGet, "/v1/reports", middlewares, h.Index)
}

// Index returns a report of the messages of a user
// @Summary      Get a report of sent and failed messages
// @Description  Get the number of messages per status for each day, project and phone. Days start at midnight in the timezone of your account.
// @Security	 ApiKeyAuth
// @Tags         Reports
// @Produce      json
// @Param        days		query  int  	false	"number of days in the report"		minimum(1)	maximum(90)	default(30)
// @Param        project_id	query  string  	false 	"only count the messages of this project"
// @Param        owner		query  string  	false	"only count the messages of this phone number"
// @Success      200 		{object}	responses.ReportResponse
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /reports [get]
func (h *ReportHandler) Index(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	var request requests.ReportIndex
	if err := c.Bind().Query(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall params [%s] into %T", c.OriginalURL(), request))
		return h.responseBadRequest(c, err)
	}

	request = request.Sanitize()
	if errors := h.validator.ValidateIndex(ctx, request); len(errors) != 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while loading the report")
	}

	report, err := h.service.Build(ctx, request.ToReportParams(h.userFromContext(c)))
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot build report"))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "report fetched successfully", report)
}

func entitiesTemplateVariables(content string) []string {
	return entities.TemplateVariables(content)
}
