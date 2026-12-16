package middlewares

import (
	"net"
	"os"
	"regexp"
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/gofiber/fiber/v3"
)

// ContextKeyProject is the context key used to store the entities.Project of a request authenticated with a project API key
const ContextKeyProject = "auth.project"

type projectRoute struct {
	method string
	path   *regexp.Regexp
}

var (
	// sendScopeRoutes are the only routes a project API key with the "send" scope can call
	sendScopeRoutes = []projectRoute{
		{fiber.MethodPost, regexp.MustCompile(`^/v1/messages/send$`)},
		{fiber.MethodPost, regexp.MustCompile(`^/v1/messages/bulk-send$`)},
		{fiber.MethodGet, regexp.MustCompile(`^/v1/messages/[0-9a-fA-F-]{36}$`)},
		{fiber.MethodPost, regexp.MustCompile(`^/v1/otp/send$`)},
		{fiber.MethodPost, regexp.MustCompile(`^/v1/otp/verify$`)},
		{fiber.MethodGet, regexp.MustCompile(`^/v1/templates$`)},
		{fiber.MethodGet, regexp.MustCompile(`^/v1/projects/current$`)},
		{fiber.MethodGet, regexp.MustCompile(`^/v1/reports$`)},
	}

	// blockedProjectRoutes are the account management routes which no project API key can call
	blockedProjectRoutes = regexp.MustCompile(`^/v1/(users|projects|phone-api-keys|billing|lemonsqueezy)(/|$)`)
	currentProjectRoute  = regexp.MustCompile(`^/v1/projects/current$`)
)

// ProjectAPIKeyAuth authenticates a request with a project API key in the X-API-Key header and enforces the IP allowlist and the scope of the key
func ProjectAPIKeyAuth(logger telemetry.Logger, tracer telemetry.Tracer, service *services.ProjectService) fiber.Handler {
	logger = logger.WithService("middlewares.ProjectAPIKeyAuth")

	return func(c fiber.Ctx) error {
		ctx, span, ctxLogger := tracer.StartFromFiberCtxWithLogger(c, logger, "middlewares.ProjectAPIKeyAuth")
		defer span.End()

		apiKey := strings.TrimSpace(c.Get(authHeaderAPIKey))
		if !strings.HasPrefix(apiKey, entities.ProjectAPIKeyPrefix) {
			return c.Next()
		}

		ip := ClientIP(c)
		result, err := service.Authenticate(ctx, apiKey, ip)
		switch stacktrace.GetCode(err) {
		case repositories.ErrCodeNotFound:
			ctxLogger.Warn(stacktrace.Propagatef(err, "unknown project API key"))
			return c.Next()
		case services.ErrCodeProjectDisabled:
			return projectForbidden(c, "This API key has been disabled", "Enable the project on the projects page or use another API key")
		case services.ErrCodeProjectIPNotAllowed:
			return projectForbidden(c, "This API key cannot be used from your IP address", "The request came from ["+ip+"]. Add this IP address to the allowed IPs of the project")
		}
		if err != nil {
			ctxLogger.Error(stacktrace.Propagatef(err, "cannot authenticate project API key"))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "We ran into an internal error while handling the request.",
			})
		}

		path := strings.TrimRight(c.Path(), "/")
		if blockedProjectRoutes.MatchString(path) && !currentProjectRoute.MatchString(path) {
			return projectForbidden(c, "Project API keys cannot manage the account", "Use the dashboard to manage projects, users and API keys")
		}

		if result.Project.Scope != entities.ProjectScopeFull && !isSendScopeRoute(c.Method(), path) {
			return projectForbidden(c, "This API key can only send messages", "The API key has the [send] scope. It can send messages and OTP codes and read the status and the report of its own messages")
		}

		c.Locals(ContextKeyAuthUserID, result.Auth)
		c.Locals(ContextKeyProject, result.Project)
		return c.Next()
	}
}

func isSendScopeRoute(method string, path string) bool {
	if method == fiber.MethodOptions || method == fiber.MethodHead {
		return true
	}
	for _, route := range sendScopeRoutes {
		if route.method == method && route.path.MatchString(path) {
			return true
		}
	}
	return false
}

func projectForbidden(c fiber.Ctx, message string, data string) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"status":  "error",
		"message": message,
		"data":    data,
	})
}

// ClientIP returns the IP address of the client which sent the request.
// The API runs behind a reverse proxy, so the IP address is read from the header in CLIENT_IP_HEADER (default X-Forwarded-For).
// For X-Forwarded-For the last address is used because it is the one added by the reverse proxy.
func ClientIP(c fiber.Ctx) string {
	header := strings.TrimSpace(os.Getenv("CLIENT_IP_HEADER"))
	if header == "" {
		header = fiber.HeaderXForwardedFor
	}
	if strings.EqualFold(header, "none") {
		return c.IP()
	}

	value := strings.TrimSpace(c.Get(header))
	if value == "" {
		return c.IP()
	}

	if strings.EqualFold(header, fiber.HeaderXForwardedFor) {
		parts := strings.Split(value, ",")
		value = strings.TrimSpace(parts[len(parts)-1])
	}

	if net.ParseIP(value) == nil {
		return c.IP()
	}
	return value
}
