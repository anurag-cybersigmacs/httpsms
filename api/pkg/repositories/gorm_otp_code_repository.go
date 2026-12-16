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
	"gorm.io/gorm/clause"
)

// gormOTPCodeRepository is responsible for persisting entities.OTPCode
type gormOTPCodeRepository struct {
	logger telemetry.Logger
	tracer telemetry.Tracer
	db     *gorm.DB
}

// NewGormOTPCodeRepository creates the GORM version of the OTPCodeRepository
func NewGormOTPCodeRepository(logger telemetry.Logger, tracer telemetry.Tracer, db *gorm.DB) OTPCodeRepository {
	return &gormOTPCodeRepository{
		logger: logger.WithService(fmt.Sprintf("%T", &gormOTPCodeRepository{})),
		tracer: tracer,
		db:     db,
	}
}

func (repository *gormOTPCodeRepository) Store(ctx context.Context, otp *entities.OTPCode) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Create(otp).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store OTP code with ID [%s]", otp.ID))
	}
	return nil
}

func (repository *gormOTPCodeRepository) Update(ctx context.Context, otp *entities.OTPCode) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Save(otp).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update OTP code with ID [%s]", otp.ID))
	}
	return nil
}

func (repository *gormOTPCodeRepository) Load(ctx context.Context, userID entities.UserID, otpID uuid.UUID) (*entities.OTPCode, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	otp := new(entities.OTPCode)
	err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Where("id = ?", otpID).First(otp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "OTP code with ID [%s] does not exist", otpID))
	}
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load OTP code with ID [%s]", otpID))
	}
	return otp, nil
}

func (repository *gormOTPCodeRepository) LastPending(ctx context.Context, userID entities.UserID, projectID *uuid.UUID, contact string) (*entities.OTPCode, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	otp := new(entities.OTPCode)
	query := repository.db.WithContext(ctx)
	if projectID != nil {
		query = query.Where("project_id = ?", *projectID)
	}
	err := query.
		Where("user_id = ?", userID).
		Where("contact = ?", contact).
		Where("status = ?", entities.OTPStatusPending).
		Order("created_at DESC").
		First(otp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, ErrCodeNotFound, "no pending OTP code for this phone number"))
	}
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load the pending OTP code for user [%s]", userID))
	}
	return otp, nil
}

func (repository *gormOTPCodeRepository) CountSince(ctx context.Context, userID entities.UserID, contact string, since time.Time) (int64, *time.Time, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	result := struct {
		Count  int64
		Latest *time.Time
	}{}
	err := repository.db.WithContext(ctx).
		Model(&entities.OTPCode{}).
		Select("COUNT(*) AS count, MAX(created_at) AS latest").
		Where("user_id = ?", userID).
		Where("contact = ?", contact).
		Where("created_at >= ?", since).
		Scan(&result).Error
	if err != nil {
		return 0, nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count OTP codes for user [%s]", userID))
	}
	return result.Count, result.Latest, nil
}

func (repository *gormOTPCodeRepository) ExpirePending(ctx context.Context, userID entities.UserID, projectID *uuid.UUID, contact string) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	err := repository.withProject(repository.db.WithContext(ctx).Model(&entities.OTPCode{}), projectID).
		Where("user_id = ?", userID).
		Where("contact = ?", contact).
		Where("status = ?", entities.OTPStatusPending).
		UpdateColumns(map[string]any{"status": entities.OTPStatusExpired, "updated_at": time.Now().UTC()}).Error
	if err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot expire pending OTP codes for user [%s]", userID))
	}
	return nil
}

func (repository *gormOTPCodeRepository) IncrementAttempts(ctx context.Context, otp *entities.OTPCode) (*entities.OTPCode, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	updated := new(entities.OTPCode)
	err := repository.db.WithContext(ctx).
		Model(updated).
		Clauses(clause.Returning{}).
		Where("id = ?", otp.ID).
		Where("user_id = ?", otp.UserID).
		UpdateColumns(map[string]any{
			"attempts":   gorm.Expr("attempts + 1"),
			"status":     gorm.Expr("CASE WHEN attempts + 1 >= max_attempts THEN ? ELSE status END", entities.OTPStatusBlocked),
			"updated_at": time.Now().UTC(),
		}).Error
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot add a wrong attempt to OTP code [%s]", otp.ID))
	}
	return updated, nil
}

func (repository *gormOTPCodeRepository) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.OTPCode{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete OTP codes for user [%s]", userID))
	}
	return nil
}

// withProject limits a query to the codes of a project, or to the codes without a project
func (repository *gormOTPCodeRepository) withProject(query *gorm.DB, projectID *uuid.UUID) *gorm.DB {
	if projectID == nil {
		return query.Where("project_id IS NULL")
	}
	return query.Where("project_id = ?", *projectID)
}
