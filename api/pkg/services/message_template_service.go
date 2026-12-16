package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
)

// ErrCodeTemplateVariablesMissing is returned when a template is rendered without the values of all its variables
const ErrCodeTemplateVariablesMissing = stacktrace.ErrorCode(2020)

// MessageTemplateService manages entities.MessageTemplate
type MessageTemplateService struct {
	service
	logger     telemetry.Logger
	tracer     telemetry.Tracer
	repository repositories.MessageTemplateRepository
}

// NewMessageTemplateService creates a new MessageTemplateService
func NewMessageTemplateService(logger telemetry.Logger, tracer telemetry.Tracer, repository repositories.MessageTemplateRepository) (s *MessageTemplateService) {
	return &MessageTemplateService{
		logger:     logger.WithService(fmt.Sprintf("%T", s)),
		tracer:     tracer,
		repository: repository,
	}
}

// MessageTemplateStoreParams are parameters for creating or updating an entities.MessageTemplate
type MessageTemplateStoreParams struct {
	UserID  entities.UserID
	Name    string
	Content string
}

// Index returns the templates of a user
func (service *MessageTemplateService) Index(ctx context.Context, userID entities.UserID) ([]*entities.MessageTemplateWithVariables, error) {
	templates, err := service.repository.Index(ctx, userID)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot load the templates of user [%s]", userID)
	}
	result := make([]*entities.MessageTemplateWithVariables, 0, len(templates))
	for _, template := range templates {
		result = append(result, template.WithVariables())
	}
	return result, nil
}

// Load a template by ID
func (service *MessageTemplateService) Load(ctx context.Context, userID entities.UserID, templateID uuid.UUID) (*entities.MessageTemplate, error) {
	return service.repository.Load(ctx, userID, templateID)
}

// Store a new template
func (service *MessageTemplateService) Store(ctx context.Context, params *MessageTemplateStoreParams) (*entities.MessageTemplate, error) {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	template := &entities.MessageTemplate{
		ID:        uuid.New(),
		UserID:    params.UserID,
		Name:      params.Name,
		Content:   params.Content,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := service.repository.Store(ctx, template); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot store template for user [%s]", params.UserID))
	}

	ctxLogger.Info(fmt.Sprintf("created template [%s] for user [%s]", template.ID, template.UserID))
	return template, nil
}

// Update a template
func (service *MessageTemplateService) Update(ctx context.Context, templateID uuid.UUID, params *MessageTemplateStoreParams) (*entities.MessageTemplate, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	template, err := service.repository.Load(ctx, params.UserID, templateID)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load template [%s]", templateID))
	}

	template.Name = params.Name
	template.Content = params.Content
	template.UpdatedAt = time.Now().UTC()

	if err = service.repository.Update(ctx, template); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot update template [%s]", templateID))
	}
	return template, nil
}

// Delete a template
func (service *MessageTemplateService) Delete(ctx context.Context, userID entities.UserID, templateID uuid.UUID) error {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	if _, err := service.repository.Load(ctx, userID, templateID); err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load template [%s]", templateID))
	}
	return service.repository.Delete(ctx, userID, templateID)
}

// DeleteAllForUser deletes all the templates of a user
func (service *MessageTemplateService) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	return service.repository.DeleteAllForUser(ctx, userID)
}

// Render loads a template by name and replaces its variables. Reserved variables such as {{code}} are kept when keep contains them.
func (service *MessageTemplateService) Render(ctx context.Context, userID entities.UserID, name string, variables map[string]string, keep ...string) (string, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	template, err := service.repository.LoadByName(ctx, userID, strings.TrimSpace(name))
	if err != nil {
		return "", service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load template [%s]", name))
	}

	content, err := RenderContent(fmt.Sprintf("template [%s]", template.Name), template.Content, variables, keep...)
	if err != nil {
		return "", service.tracer.WrapErrorSpan(span, err)
	}
	return content, nil
}

// RenderContent replaces the variables in content. The variables named in keep are left in the content so they can be filled in later,
// even when variables has a value for them. It returns an error with ErrCodeTemplateVariablesMissing when a variable has no value.
func RenderContent(name string, content string, variables map[string]string, keep ...string) (string, error) {
	values := make(map[string]string, len(variables)+len(keep))
	for key, value := range variables {
		values[key] = value
	}
	for _, name := range keep {
		values[name] = "{{" + name + "}}"
	}

	rendered, missing := entities.RenderTemplate(content, values)
	if len(missing) > 0 {
		return "", stacktrace.NewErrorWithCodef(ErrCodeTemplateVariablesMissing, "the %s needs values for these variables: %s", name, strings.Join(missing, ", "))
	}
	return rendered, nil
}
