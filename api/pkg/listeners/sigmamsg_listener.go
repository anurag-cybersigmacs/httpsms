package listeners

import (
	"context"
	"fmt"

	"github.com/NdoleStudio/httpsms/pkg/events"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	cloudevents "github.com/cloudevents/sdk-go/v2"
)

// SigmaMsgListener handles the events of projects, templates, OTP codes and phone usage
type SigmaMsgListener struct {
	logger                   telemetry.Logger
	tracer                   telemetry.Tracer
	usageService             *services.PhoneUsageService
	projectService           *services.ProjectService
	templateService          *services.MessageTemplateService
	otpService               *services.OTPService
	idempotencyKeyRepository repositories.IdempotencyKeyRepository
}

// NewSigmaMsgListener creates a new instance of SigmaMsgListener
func NewSigmaMsgListener(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	usageService *services.PhoneUsageService,
	projectService *services.ProjectService,
	templateService *services.MessageTemplateService,
	otpService *services.OTPService,
	idempotencyKeyRepository repositories.IdempotencyKeyRepository,
) (l *SigmaMsgListener, routes map[string]events.EventListener) {
	l = &SigmaMsgListener{
		logger:                   logger.WithService(fmt.Sprintf("%T", l)),
		tracer:                   tracer,
		usageService:             usageService,
		projectService:           projectService,
		templateService:          templateService,
		otpService:               otpService,
		idempotencyKeyRepository: idempotencyKeyRepository,
	}

	return l, map[string]events.EventListener{
		events.EventTypeMessagePhoneSent: l.onMessagePhoneSent,
		events.UserAccountDeleted:        l.onUserAccountDeleted,
	}
}

// onMessagePhoneSent checks the daily limit of the phone which sent a message
func (listener *SigmaMsgListener) onMessagePhoneSent(ctx context.Context, event cloudevents.Event) error {
	ctx, span := listener.tracer.Start(ctx)
	defer span.End()

	var payload events.MessagePhoneSentPayload
	if err := event.DataAs(&payload); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot decode [%s] into [%T]", event.Data(), payload))
	}

	if err := listener.usageService.CheckDailyLimit(ctx, event.Source(), payload.UserID, payload.Owner); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot check the daily limit for [%s] event with ID [%s]", event.Type(), event.ID()))
	}
	return nil
}

// onUserAccountDeleted deletes the projects, templates, OTP codes and idempotency keys of a deleted user
func (listener *SigmaMsgListener) onUserAccountDeleted(ctx context.Context, event cloudevents.Event) error {
	ctx, span := listener.tracer.Start(ctx)
	defer span.End()

	var payload events.UserAccountDeletedPayload
	if err := event.DataAs(&payload); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot decode [%s] into [%T]", event.Data(), payload))
	}

	if err := listener.projectService.DeleteAllForUser(ctx, payload.UserID); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete the projects of user [%s]", payload.UserID))
	}
	if err := listener.templateService.DeleteAllForUser(ctx, payload.UserID); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete the templates of user [%s]", payload.UserID))
	}
	if err := listener.otpService.DeleteAllForUser(ctx, payload.UserID); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete the OTP codes of user [%s]", payload.UserID))
	}
	if err := listener.idempotencyKeyRepository.DeleteAllForUser(ctx, payload.UserID); err != nil {
		return listener.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete the idempotency keys of user [%s]", payload.UserID))
	}
	return nil
}
