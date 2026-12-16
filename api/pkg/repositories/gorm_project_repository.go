package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// gormProjectRepository is responsible for persisting entities.Project
type gormProjectRepository struct {
	logger telemetry.Logger
	tracer telemetry.Tracer
	db     *gorm.DB
}

// NewGormProjectRepository creates the GORM version of the ProjectRepository
func NewGormProjectRepository(logger telemetry.Logger, tracer telemetry.Tracer, db *gorm.DB) ProjectRepository {
	return &gormProjectRepository{
		logger: logger.WithService(fmt.Sprintf("%T", &gormProjectRepository{})),
		tracer: tracer,
		db:     db,
	}
}

func (repository *gormProjectRepository) Store(ctx context.Context, project *entities.Project) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Create(project).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store project with ID [%s]", project.ID))
	}
	return nil
}

func (repository *gormProjectRepository) Update(ctx context.Context, project *entities.Project) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Save(project).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update project with ID [%s]", project.ID))
	}
	return nil
}

func (repository *gormProjectRepository) Index(ctx context.Context, userID entities.UserID) ([]*entities.Project, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	projects := make([]*entities.Project, 0)
	err := repository.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&projects).Error
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load projects for user [%s]", userID))
	}
	return projects, nil
}

func (repository *gormProjectRepository) Load(ctx context.Context, userID entities.UserID, projectID uuid.UUID) (*entities.Project, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	project := new(entities.Project)
	err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Where("id = ?", projectID).First(project).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "project with ID [%s] for user [%s] does not exist", projectID, userID))
	}
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load project with ID [%s] for user [%s]", projectID, userID))
	}
	return project, nil
}

func (repository *gormProjectRepository) LoadByKeyHash(ctx context.Context, keyHash string) (*entities.Project, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	project := new(entities.Project)
	err := repository.db.WithContext(ctx).Where("key_hash = ?", keyHash).First(project).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "project with the given API key does not exist"))
	}
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load project by API key"))
	}
	return project, nil
}

func (repository *gormProjectRepository) UpdateLastUsed(ctx context.Context, projectID uuid.UUID, timestamp time.Time, ip string) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	err := repository.db.WithContext(ctx).
		Model(&entities.Project{}).
		Where("id = ?", projectID).
		UpdateColumns(map[string]any{"last_used_at": timestamp, "last_used_ip": ip}).Error
	if err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update the last used time of project [%s]", projectID))
	}
	return nil
}

func (repository *gormProjectRepository) Delete(ctx context.Context, userID entities.UserID, projectID uuid.UUID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	err := repository.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("id = ?", projectID).
		Delete(&entities.Project{}).Error
	if err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete project with ID [%s] for user [%s]", projectID, userID))
	}
	return nil
}

func (repository *gormProjectRepository) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.Project{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete projects for user [%s]", userID))
	}
	return nil
}
