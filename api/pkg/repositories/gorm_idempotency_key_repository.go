package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// gormIdempotencyKeyRepository is responsible for persisting entities.IdempotencyKey
type gormIdempotencyKeyRepository struct {
	logger telemetry.Logger
	tracer telemetry.Tracer
	db     *gorm.DB
}

// NewGormIdempotencyKeyRepository creates the GORM version of the IdempotencyKeyRepository
func NewGormIdempotencyKeyRepository(logger telemetry.Logger, tracer telemetry.Tracer, db *gorm.DB) IdempotencyKeyRepository {
	return &gormIdempotencyKeyRepository{
		logger: logger.WithService(fmt.Sprintf("%T", &gormIdempotencyKeyRepository{})),
		tracer: tracer,
		db:     db,
	}
}

func (repository *gormIdempotencyKeyRepository) Reserve(ctx context.Context, key *entities.IdempotencyKey) (bool, *entities.IdempotencyKey, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	// an expired key can be used again
	if err := repository.db.WithContext(ctx).Where("id = ?", key.ID).Where("expires_at < ?", time.Now().UTC()).Delete(&entities.IdempotencyKey{}).Error; err != nil {
		return false, nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete the expired idempotency key [%s]", key.ID))
	}

	result := repository.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(key)
	if result.Error != nil {
		return false, nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(result.Error, "cannot store idempotency key [%s]", key.ID))
	}

	if result.RowsAffected == 1 {
		return true, key, nil
	}

	existing := new(entities.IdempotencyKey)
	err := repository.db.WithContext(ctx).Where("id = ?", key.ID).First(existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "idempotency key [%s] was deleted while it was being reserved", key.ID))
	}
	if err != nil {
		return false, nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load idempotency key [%s]", key.ID))
	}
	return false, existing, nil
}

func (repository *gormIdempotencyKeyRepository) Complete(ctx context.Context, key *entities.IdempotencyKey) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	err := repository.db.WithContext(ctx).
		Model(&entities.IdempotencyKey{}).
		Where("id = ?", key.ID).
		UpdateColumns(map[string]any{
			"status_code":   key.StatusCode,
			"response_body": key.ResponseBody,
			"completed":     true,
			"updated_at":    time.Now().UTC(),
		}).Error
	if err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot complete idempotency key [%s]", key.ID))
	}
	return nil
}

func (repository *gormIdempotencyKeyRepository) Release(ctx context.Context, id string) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("id = ?", id).Delete(&entities.IdempotencyKey{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot release idempotency key [%s]", id))
	}
	return nil
}

func (repository *gormIdempotencyKeyRepository) DeleteExpired(ctx context.Context) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("expires_at < ?", time.Now().UTC()).Delete(&entities.IdempotencyKey{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete expired idempotency keys"))
	}
	return nil
}

func (repository *gormIdempotencyKeyRepository) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.IdempotencyKey{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete idempotency keys for user [%s]", userID))
	}
	return nil
}
