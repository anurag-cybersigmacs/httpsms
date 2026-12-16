package handlers

import (
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/responses"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/httpsms/pkg/validators"
	"github.com/NdoleStudio/stacktrace"
	"github.com/davecgh/go-spew/spew"
	"github.com/gofiber/fiber/v3"
)

// OTPHandler handles one-time password http requests
type OTPHandler struct {
	handler
	logger          telemetry.Logger
	tracer          telemetry.Tracer
	validator       *validators.OTPHandlerValidator
	service         *services.OTPService
	messageService  *services.MessageService
	projectService  *services.ProjectService
	templateService *services.MessageTemplateService
	billingService  *services.BillingService
	idempotency     fiber.Handler
}

// NewOTPHandler creates a new OTPHandler
func NewOTPHandler(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	validator *validators.OTPHandlerValidator,
	service *services.OTPService,
	messageService *services.MessageService,
	projectService *services.ProjectService,
	templateService *services.MessageTemplateService,
	billingService *services.BillingService,
	idempotency fiber.Handler,
) (h *OTPHandler) {
	return &OTPHandler{
		logger:          logger.WithService(fmt.Sprintf("%T", h)),
		tracer:          tracer,
		validator:       validator,
		service:         service,
		messageService:  messageService,
		projectService:  projectService,
		templateService: templateService,
		billingService:  billingService,
		idempotency:     idempotency,
	}
}

// RegisterRoutes registers the routes for the OTPHandler
func (h *OTPHandler) RegisterRoutes(router fiber.Router, middlewares ...fiber.Handler) {
	sendMiddlewares := middlewares
	if h.idempotency != nil {
		sendMiddlewares = append(append([]fiber.Handler{}, middlewares...), h.idempotency)
	}
	h.register(router, fiber.MethodPost, "/v1/otp/send", sendMiddlewares, h.Send)
	h.register(router, fiber.MethodPost, "/v1/otp/verify", middlewares, h.Verify)
}

// Send a one-time password
// @Summary      Send a one-time password (OTP)
// @Description  Send a numeric code by SMS. The code expires after expires_in seconds (default 300) and is blocked after max_attempts wrong codes (default 5). Only one code can be sent to the same phone number every 60 seconds and at most 5 codes per hour. Sending a new code makes the older codes for the phone number stop working.
// @Security	 ApiKeyAuth
// @Tags         OTP
// @Accept       json
// @Produce      json
// @Param        Idempotency-Key	header	string	false	"A unique key for this request. A retried request with the same key returns the first response and does not send another code."
// @Param        payload   	body 		requests.OTPSend  			true 	"Payload of the code"
// @Success      200 		{object}	responses.OTPSentResponse
// @Failure      400		{object}	responses.BadRequest
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 403  		{object}	responses.Forbidden
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      429  		{object}  	responses.TooManyRequests
// @Failure      500		{object}	responses.InternalServerError
// @Router       /otp/send [post]
func (h *OTPHandler) Send(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	var request requests.OTPSend
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}

	request = request.Sanitize()
	if errors := h.validator.ValidateSend(ctx, request); len(errors) != 0 {
		ctxLogger.Warn(stacktrace.NewErrorf("validation errors [%s], while sending an OTP", spew.Sdump(errors)))
		return h.responseUnprocessableEntity(c, errors, "validation errors while sending the code")
	}

	auth := h.userFromContext(c)
	if msg := h.billingService.IsEntitled(ctx, auth.ID); msg != nil {
		return h.responsePaymentRequired(c, *msg)
	}

	project := h.projectFromContext(c)
	if limited, err := h.checkProjectLimits(ctx, c, h.projectService, project, 1); limited {
		if err != nil {
			ctxLogger.Error(err)
			return h.responseInternalServerError(c)
		}
		return nil
	}

	limit, err := h.service.CheckResendLimits(ctx, auth.ID, request.To)
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot check the OTP limits"))
		return h.responseInternalServerError(c)
	}
	if limit != nil {
		return h.responseTooManyRequests(c, limit.Message, limit.RetryAfter)
	}

	content := request.Content
	if content == "" {
		content = services.OTPDefaultContent
	}
	content, errors, err := h.renderContent(ctx, h.templateService, auth.ID, request.Template, request.Variables, content, 2048, "code", "minutes", "seconds")
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot create the content of the OTP"))
		return h.responseInternalServerError(c)
	}
	if len(errors) == 0 && request.Template != "" && !containsCodeVariable(content) {
		errors.Add("template", fmt.Sprintf("the template [%s] must contain {{code}}", request.Template))
	}
	if len(errors) > 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while sending the code")
	}

	routes, err := h.messageService.Route(ctx, auth.ID, project, request.From, 1)
	if handled, response := h.responseRouteError(c, err); handled {
		return response
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot pick the phone which sends the OTP"))
		return h.responseInternalServerError(c)
	}

	otp, message, err := h.service.Send(ctx, request.ToSendParams(auth, c.OriginalURL(), content, routes[0]))
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot send OTP"))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, "the code has been added to the queue", &responses.OTPSent{
		ID:        otp.ID.String(),
		To:        otp.Contact,
		ExpiresAt: otp.ExpiresAt.Format(time.RFC3339),
		Message:   message,
	})
}

// Verify a one-time password
// @Summary      Verify a one-time password (OTP)
// @Description  Check the code a user entered. The response has verified=true when the code is correct. A code can only be verified once.
// @Security	 ApiKeyAuth
// @Tags         OTP
// @Accept       json
// @Produce      json
// @Param        payload   	body 		requests.OTPVerify  		true 	"The phone number (or the id of the code) and the code"
// @Success      200 		{object}	responses.OTPVerifyResponse
// @Failure      400		{object}	responses.BadRequest
// @Failure 	 401    	{object}	responses.Unauthorized
// @Failure 	 404		{object}	responses.NotFound
// @Failure      422		{object}	responses.UnprocessableEntity
// @Failure      500		{object}	responses.InternalServerError
// @Router       /otp/verify [post]
func (h *OTPHandler) Verify(c fiber.Ctx) error {
	ctx, span, ctxLogger := h.tracer.StartFromFiberCtxWithLogger(c, h.logger)
	defer span.End()

	var request requests.OTPVerify
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}

	request = request.Sanitize()
	if errors := h.validator.ValidateVerify(ctx, request); len(errors) != 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while verifying the code")
	}

	result, err := h.service.Verify(ctx, request.ToVerifyParams(h.userFromContext(c)))
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, "there is no code to verify for this phone number. Send a new code")
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot verify OTP"))
		return h.responseInternalServerError(c)
	}

	return h.responseOK(c, result.Message, result)
}

func containsCodeVariable(content string) bool {
	for _, name := range entitiesTemplateVariables(content) {
		if name == "code" {
			return true
		}
	}
	return false
}
