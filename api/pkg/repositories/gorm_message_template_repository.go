package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ErrCodeAlreadyExists is thrown when an entity with the same unique value already exists
const ErrCodeAlreadyExists = stacktrace.ErrorCode(1001)

// gormMessageTemplateRepository is responsible for persisting entities.MessageTemplate
type gormMessageTemplateRepository struct {
	logger telemetry.Logger
	tracer telemetry.Tracer
	db     *gorm.DB
}

// NewGormMessageTemplateRepository creates the GORM version of the MessageTemplateRepository
func NewGormMessageTemplateRepository(logger telemetry.Logger, tracer telemetry.Tracer, db *gorm.DB) MessageTemplateRepository {
	return &gormMessageTemplateRepository{
		logger: logger.WithService(fmt.Sprintf("%T", &gormMessageTemplateRepository{})),
		tracer: tracer,
		db:     db,
	}
}

func (repository *gormMessageTemplateRepository) Store(ctx context.Context, template *entities.MessageTemplate) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	err := repository.db.WithContext(ctx).Create(template).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeAlreadyExists, "a template with the name [%s] already exists", template.Name))
	}
	if err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store template with ID [%s]", template.ID))
	}
	return nil
}

func (repository *gormMessageTemplateRepository) Update(ctx context.Context, template *entities.MessageTemplate) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	err := repository.db.WithContext(ctx).Save(template).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeAlreadyExists, "a template with the name [%s] already exists", template.Name))
	}
	if err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update template with ID [%s]", template.ID))
	}
	return nil
}

func (repository *gormMessageTemplateRepository) Index(ctx context.Context, userID entities.UserID) ([]*entities.MessageTemplate, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	templates := make([]*entities.MessageTemplate, 0)
	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Order("name ASC").Find(&templates).Error; err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load templates for user [%s]", userID))
	}
	return templates, nil
}

func (repository *gormMessageTemplateRepository) Load(ctx context.Context, userID entities.UserID, templateID uuid.UUID) (*entities.MessageTemplate, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	template := new(entities.MessageTemplate)
	err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Where("id = ?", templateID).First(template).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "template with ID [%s] does not exist", templateID))
	}
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load template with ID [%s]", templateID))
	}
	return template, nil
}

func (repository *gormMessageTemplateRepository) LoadByName(ctx context.Context, userID entities.UserID, name string) (*entities.MessageTemplate, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	template := new(entities.MessageTemplate)
	err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Where("name = ?", name).First(template).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "template with name [%s] does not exist", name))
	}
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load template with name [%s]", name))
	}
	return template, nil
}

func (repository *gormMessageTemplateRepository) Delete(ctx context.Context, userID entities.UserID, templateID uuid.UUID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Where("id = ?", templateID).Delete(&entities.MessageTemplate{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete template with ID [%s]", templateID))
	}
	return nil
}

func (repository *gormMessageTemplateRepository) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.MessageTemplate{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete templates for user [%s]", userID))
	}
	return nil
}
