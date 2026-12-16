package handlers

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/middlewares"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/stacktrace"
	"github.com/gofiber/fiber/v3"
)

// projectFromContext returns the project of a request authenticated with a project API key, or nil
func (h *handler) projectFromContext(c fiber.Ctx) *entities.Project {
	if project, ok := c.Locals(middlewares.ContextKeyProject).(*entities.Project); ok {
		return project
	}
	return nil
}

func (h *handler) responseTooManyRequests(c fiber.Ctx, message string, retryAfter time.Duration) error {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	c.Set(fiber.HeaderRetryAfter, strconv.Itoa(seconds))
	return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
		"status":  "error",
		"message": message,
		"data":    fiber.Map{"retry_after": seconds},
	})
}

func (h *handler) responseForbiddenWithMessage(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"status":  "error",
		"message": message,
	})
}

// checkProjectLimits writes a 429 response and returns true when the project cannot send count more messages
func (h *handler) checkProjectLimits(ctx context.Context, c fiber.Ctx, projectService *services.ProjectService, project *entities.Project, count int) (bool, error) {
	if project == nil || projectService == nil {
		return false, nil
	}

	limit, err := projectService.CheckLimits(ctx, project, count)
	if err != nil {
		return true, stacktrace.Propagatef(err, "cannot check the limits of project [%s]", project.ID)
	}
	if limit != nil {
		return true, h.responseTooManyRequests(c, limit.Message, limit.RetryAfter)
	}
	return false, nil
}

// renderContent returns the content of a message. When template is set, the content is created from the template.
// Otherwise the variables, when there are any, are replaced in content.
func (h *handler) renderContent(ctx context.Context, templateService *services.MessageTemplateService, userID entities.UserID, template string, variables map[string]string, content string, maxLength int, keep ...string) (string, url.Values, error) {
	errors := url.Values{}
	if template == "" && len(variables) == 0 {
		return content, errors, nil
	}

	var rendered string
	var err error
	if template == "" {
		rendered, err = services.RenderContent("content", content, variables, keep...)
	} else {
		rendered, err = templateService.Render(ctx, userID, template, variables, keep...)
	}
	switch stacktrace.GetCode(err) {
	case repositories.ErrCodeNotFound:
		errors.Add("template", fmt.Sprintf("there is no template with the name [%s]. Create it on the templates page first", template))
		return "", errors, nil
	case services.ErrCodeTemplateVariablesMissing:
		errors.Add("variables", stacktrace.RootCause(err).Error())
		return "", errors, nil
	}
	if err != nil {
		return "", errors, stacktrace.Propagatef(err, "cannot render template [%s]", template)
	}

	field, name := "template", fmt.Sprintf("template [%s]", template)
	if template == "" {
		field, name = "content", "content"
	}
	if strings.TrimSpace(rendered) == "" {
		errors.Add(field, fmt.Sprintf("the %s is empty after the variables are replaced", name))
	}
	if utf8.RuneCountInString(rendered) > maxLength {
		errors.Add(field, fmt.Sprintf("the message created from the %s has more than %d characters", name, maxLength))
	}
	return rendered, errors, nil
}

// responseRouteError writes the response for an error returned when picking the phones which send messages. It returns false when the error is unexpected.
func (h *handler) responseRouteError(c fiber.Ctx, err error) (bool, error) {
	switch stacktrace.GetCode(err) {
	case services.ErrCodeFromNotAllowed:
		return true, h.responseForbiddenWithMessage(c, stacktrace.RootCause(err).Error())
	case services.ErrCodeNoPhoneAvailable:
		errors := url.Values{}
		errors.Add("from", stacktrace.RootCause(err).Error())
		return true, h.responseUnprocessableEntity(c, errors, "no phone can send this message")
	}
	return false, nil
}
