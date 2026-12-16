package handlers

import (
	"fmt"

	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/responses"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/httpsms/pkg/validators"
	"github.com/NdoleStudio/stacktrace"
	"github.com/davecgh/go-spew/spew"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// ProjectHandler handles project http requests
type ProjectHandler struct {
	handler
	logger         telemetry.Logger
	tracer         telemetry.Tracer
	validator      *validators.ProjectHandlerValidator
	service        *services.ProjectService
	messageService *services.MessageService
}

// NewProjectHandler creates a new ProjectHandler
func NewProjectHandler(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	validator *validators.ProjectHandlerValidator,
	service *services.ProjectService,
	messageService *services.MessageService,
) (h *ProjectHandler) {
	return &ProjectHandler{
		logger:         logger.WithService(fmt.Sprintf("%T", h)),
		tracer:         tracer,
		validator:      validator,
		service:        service,
		messageService: messageService,
	}
}

// RegisterRoutes registers the routes for the ProjectHandler
func (h *ProjectHandler) RegisterRoutes(router fiber.Router, middlewares ...fiber.Handler) {
	h.register(router, fiber.MethodGet, "/v1/projects", middlewares, h.Index)
	h.register(router, fiber.MethodPost, "/v1/projects", middlewares, h.Store)
	h.register(router, fiber.MethodGet, "/v1/projects/current", middlewares, h.Current)
	h.register(router, fiber.MethodGet, "/v1/projects/:projectID", middlewares, h.Show)
	h.register(router, fiber.MethodPut, "/v1/projects/:projectID", middlewares, h.Update)
	h.register(router, fiber.MethodPost, "/v1/projects/:projectID/rotate-key", middlewares, h.RotateKey)
	h.register(router, fiber.MethodDelete, "/v1/projects/:projectID", middlewares, h.Delete)
}

// Index returns the projects of a user
// @Summary      Get the projects of a user
// @Description  Get the projects of a user with the number of messages each project has sent today. The API keys are never returned here.
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Produce      json
// @Success      200 		{object}	responses.ProjectsResponse
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects [get]
func (h *ProjectHandler) Index(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	projects, err := h.service.Index(ctx, h.userIDFomContext(c))
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load the projects of user [%s]", h.userIDFomContext(c)))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, fmt.Sprintf("fetched %d %s", len(projects), h.pluralize("project", len(projects))), projects)
}

// Store creates a new project
// @Summary      Create a project
// @Description  Create a project with its own API key. The API key is only returned in this response, so store it in a safe place.
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Accept       json
// @Produce      json
// @Param        payload   	body 		requests.ProjectStore  			true 	"Payload of the new project"
// @Success      201 		{object}	responses.ProjectWithAPIKeyResponse
// @Failure      400		{object}	responses.BadRequest
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects [post]
func (h *ProjectHandler) Store(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	var request requests.ProjectStore
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}

	if errors := h.validator.ValidateStore(ctx, h.userIDFomContext(c), request.Sanitize()); len(errors) != 0 {
		ctxLogger.Warn(stacktrace.NewErrorf("validation errors [%s], while creating a project [%+#v]", spew.Sdump(errors), request))
		return h.responseUnprocessableEntity(c, errors, "validation errors while creating the project")
	}

	project, err := h.service.Create(ctx, request.ToStoreParams(h.userFromContext(c)))
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot create project for user [%s]", h.userIDFomContext(c)))
		return h.responseInternalServerError(c)
	}

	return h.responseCreated(c, "project created successfully. Copy the API key now, it will not be shown again", project)
}

// Current returns the project of the API key used in the request
// @Summary      Get the project of the API key
// @Description  Get the project of the project API key in the request, its usage today and the phones it can send from. Use it to check that an API key works.
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Produce      json
// @Success      200 		{object}	responses.CurrentProjectResponse
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects/current [get]
func (h *ProjectHandler) Current(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	auth := h.userFromContext(c)
	if !auth.IsProject() {
		return h.responseNotFound(c, "this request does not use a project API key")
	}

	project, err := h.service.Load(ctx, auth.ID, *auth.ProjectID)
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load project [%s]", *auth.ProjectID))
		return h.responseInternalServerError(c)
	}

	phones, err := h.messageService.PhoneCandidates(ctx, auth.ID, project.PhoneNumbers)
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load the phones of project [%s]", project.ID))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "project fetched successfully", &responses.CurrentProject{Project: project, Phones: phones})
}

// Show returns a project
// @Summary      Get a project
// @Description  Get a project with the number of messages it has sent today
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Produce      json
// @Param 		 projectID 	path		string 							true 	"ID of the project" 	default(32343a19-da5e-4b1b-a767-3298a73703ca)
// @Success      200 		{object}	responses.ProjectResponse
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects/{projectID} [get]
func (h *ProjectHandler) Show(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	projectID, ok, response := h.projectID(c)
	if !ok {
		return response
	}

	project, err := h.service.Load(ctx, h.userIDFomContext(c), projectID)
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("cannot find project with ID [%s]", projectID))
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load project [%s]", projectID))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "project fetched successfully", project)
}

// Update a project
// @Summary      Update a project
// @Description  Update the name, scope, allowed IPs, phone pool and limits of a project. Set is_active to false to disable its API key.
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Accept       json
// @Produce      json
// @Param 		 projectID 	path		string 							true 	"ID of the project" 	default(32343a19-da5e-4b1b-a767-3298a73703ca)
// @Param        payload   	body 		requests.ProjectUpdate  		true 	"Payload of the project"
// @Success      200 		{object}	responses.ProjectResponse
// @Failure      400		{object}	responses.BadRequest
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects/{projectID} [put]
func (h *ProjectHandler) Update(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	projectID, ok, response := h.projectID(c)
	if !ok {
		return response
	}

	var request requests.ProjectUpdate
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}

	if errors := h.validator.ValidateUpdate(ctx, h.userIDFomContext(c), request.Sanitize()); len(errors) != 0 {
		ctxLogger.Warn(stacktrace.NewErrorf("validation errors [%s], while updating project [%s]", spew.Sdump(errors), projectID))
		return h.responseUnprocessableEntity(c, errors, "validation errors while updating the project")
	}

	if _, err := h.service.Update(ctx, projectID, request.ToUpdateParams(h.userFromContext(c))); err != nil {
		if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
			return h.responseNotFound(c, fmt.Sprintf("cannot find project with ID [%s]", projectID))
		}
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot update project [%s]", projectID))
		return h.responseInternalServerError(c)
	}

	project, err := h.service.Load(ctx, h.userIDFomContext(c), projectID)
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load project [%s]", projectID))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "project updated successfully", project)
}

// RotateKey replaces the API key of a project
// @Summary      Create a new API key for a project
// @Description  Replace the API key of a project. The old API key stops working immediately. The new API key is only returned in this response.
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Produce      json
// @Param 		 projectID 	path		string 							true 	"ID of the project" 	default(32343a19-da5e-4b1b-a767-3298a73703ca)
// @Success      200 		{object}	responses.ProjectWithAPIKeyResponse
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects/{projectID}/rotate-key [post]
func (h *ProjectHandler) RotateKey(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	projectID, ok, response := h.projectID(c)
	if !ok {
		return response
	}

	project, err := h.service.RotateKey(ctx, h.userIDFomContext(c), projectID)
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("cannot find project with ID [%s]", projectID))
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot rotate the API key of project [%s]", projectID))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "a new API key was created. Copy it now, it will not be shown again", project)
}

// Delete a project
// @Summary      Delete a project
// @Description  Delete a project. Its API key stops working immediately. Messages sent by the project are kept.
// @Security	 ApiKeyAuth
// @Tags         Projects
// @Produce      json
// @Param 		 projectID 	path		string 							true 	"ID of the project" 	default(32343a19-da5e-4b1b-a767-3298a73703ca)
// @Success      204 		{object}	responses.NoContent
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /projects/{projectID} [delete]
func (h *ProjectHandler) Delete(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	projectID, ok, response := h.projectID(c)
	if !ok {
		return response
	}

	err := h.service.Delete(ctx, h.userIDFomContext(c), projectID)
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("cannot find project with ID [%s]", projectID))
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot delete project [%s]", projectID))
		return h.responseInternalServerError(c)
	}

	return h.responseNoContent(c, "project deleted successfully")
}

func (h *ProjectHandler) projectID(c fiber.Ctx) (uuid.UUID, bool, error) {
	value := c.Params("projectID")
	if errors := h.validator.ValidateUUID(value, "projectID"); len(errors) != 0 {
		return uuid.Nil, false, h.responseUnprocessableEntity(c, errors, "validation errors while loading the project")
	}
	return uuid.MustParse(value), true, nil
}
