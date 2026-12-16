package handlers

import (
	"fmt"

	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/httpsms/pkg/validators"
	"github.com/NdoleStudio/stacktrace"
	"github.com/davecgh/go-spew/spew"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// MessageTemplateHandler handles message template http requests
type MessageTemplateHandler struct {
	handler
	logger    telemetry.Logger
	tracer    telemetry.Tracer
	validator *validators.MessageTemplateHandlerValidator
	service   *services.MessageTemplateService
}

// NewMessageTemplateHandler creates a new MessageTemplateHandler
func NewMessageTemplateHandler(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	validator *validators.MessageTemplateHandlerValidator,
	service *services.MessageTemplateService,
) (h *MessageTemplateHandler) {
	return &MessageTemplateHandler{
		logger:    logger.WithService(fmt.Sprintf("%T", h)),
		tracer:    tracer,
		validator: validator,
		service:   service,
	}
}

// RegisterRoutes registers the routes for the MessageTemplateHandler
func (h *MessageTemplateHandler) RegisterRoutes(router fiber.Router, middlewares ...fiber.Handler) {
	h.register(router, fiber.MethodGet, "/v1/templates", middlewares, h.Index)
	h.register(router, fiber.MethodPost, "/v1/templates", middlewares, h.Store)
	h.register(router, fiber.MethodPut, "/v1/templates/:templateID", middlewares, h.Update)
	h.register(router, fiber.MethodDelete, "/v1/templates/:templateID", middlewares, h.Delete)
}

// Index returns the templates of a user
// @Summary      Get message templates
// @Description  Get the message templates of a user with the names of their variables
// @Security	 ApiKeyAuth
// @Tags         Templates
// @Produce      json
// @Success      200 		{object}	responses.MessageTemplatesResponse
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure      500		{object}	responses.InternalServerError
// @Router       /templates [get]
func (h *MessageTemplateHandler) Index(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	templates, err := h.service.Index(ctx, h.userIDFomContext(c))
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load templates"))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, fmt.Sprintf("fetched %d %s", len(templates), h.pluralize("template", len(templates))), templates)
}

// Store creates a new template
// @Summary      Create a message template
// @Description  Create a message template. Put variables in double curly braces e.g. "Hi {{name}}, your order {{order_id}} has shipped." Send it with the template name and the variables in POST /messages/send.
// @Security	 ApiKeyAuth
// @Tags         Templates
// @Accept       json
// @Produce      json
// @Param        payload   	body 		requests.MessageTemplateStore  	true 	"Payload of the template"
// @Success      201 		{object}	responses.MessageTemplateResponse
// @Failure      400		{object}	responses.BadRequest
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /templates [post]
func (h *MessageTemplateHandler) Store(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	var request requests.MessageTemplateStore
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}

	if errors := h.validator.ValidateStore(ctx, request.Sanitize()); len(errors) != 0 {
		ctxLogger.Warn(stacktrace.NewErrorf("validation errors [%s], while creating template", spew.Sdump(errors)))
		return h.responseUnprocessableEntity(c, errors, "validation errors while creating the template")
	}

	template, err := h.service.Store(ctx, request.ToStoreParams(h.userFromContext(c)))
	if stacktrace.GetCode(err) == repositories.ErrCodeAlreadyExists {
		return h.responseUnprocessableEntity(c, map[string][]string{"name": {fmt.Sprintf("a template with the name [%s] already exists", request.Name)}}, "validation errors while creating the template")
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot create template"))
		return h.responseInternalServerError(c)
	}

	return h.responseCreated(c, "template created successfully", template.WithVariables())
}

// Update a template
// @Summary      Update a message template
// @Description  Update the name and content of a message template
// @Security	 ApiKeyAuth
// @Tags         Templates
// @Accept       json
// @Produce      json
// @Param 		 templateID path		string 							true 	"ID of the template" 	default(32343a19-da5e-4b1b-a767-3298a73703ca)
// @Param        payload   	body 		requests.MessageTemplateStore  	true 	"Payload of the template"
// @Success      200 		{object}	responses.MessageTemplateResponse
// @Failure      400		{object}	responses.BadRequest
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /templates/{templateID} [put]
func (h *MessageTemplateHandler) Update(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	templateID := c.Params("templateID")
	if errors := h.validator.ValidateUUID(templateID, "templateID"); len(errors) != 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while updating the template")
	}

	var request requests.MessageTemplateStore
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}

	if errors := h.validator.ValidateStore(ctx, request.Sanitize()); len(errors) != 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while updating the template")
	}

	template, err := h.service.Update(ctx, uuid.MustParse(templateID), request.ToStoreParams(h.userFromContext(c)))
	switch stacktrace.GetCode(err) {
	case repositories.ErrCodeNotFound:
		return h.responseNotFound(c, fmt.Sprintf("cannot find template with ID [%s]", templateID))
	case repositories.ErrCodeAlreadyExists:
		return h.responseUnprocessableEntity(c, map[string][]string{"name": {fmt.Sprintf("a template with the name [%s] already exists", request.Name)}}, "validation errors while updating the template")
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot update template [%s]", templateID))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "template updated successfully", template.WithVariables())
}

// Delete a template
// @Summary      Delete a message template
// @Description  Delete a message template
// @Security	 ApiKeyAuth
// @Tags         Templates
// @Produce      json
// @Param 		 templateID path		string 							true 	"ID of the template" 	default(32343a19-da5e-4b1b-a767-3298a73703ca)
// @Success      204 		{object}	responses.NoContent
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /templates/{templateID} [delete]
func (h *MessageTemplateHandler) Delete(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	templateID := c.Params("templateID")
	if errors := h.validator.ValidateUUID(templateID, "templateID"); len(errors) != 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while deleting the template")
	}

	err := h.service.Delete(ctx, h.userIDFomContext(c), uuid.MustParse(templateID))
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("cannot find template with ID [%s]", templateID))
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot delete template [%s]", templateID))
		return h.responseInternalServerError(c)
	}

	return h.responseNoContent(c, "template deleted successfully")
}
