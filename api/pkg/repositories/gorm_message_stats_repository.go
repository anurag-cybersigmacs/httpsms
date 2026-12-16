package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// gormMessageStatsRepository counts entities.Message with SQL queries
type gormMessageStatsRepository struct {
	logger telemetry.Logger
	tracer telemetry.Tracer
	db     *gorm.DB
}

// NewGormMessageStatsRepository creates the GORM version of the MessageStatsRepository
func NewGormMessageStatsRepository(logger telemetry.Logger, tracer telemetry.Tracer, db *gorm.DB) MessageStatsRepository {
	return &gormMessageStatsRepository{
		logger: logger.WithService(fmt.Sprintf("%T", &gormMessageStatsRepository{})),
		tracer: tracer,
		db:     db,
	}
}

func (repository *gormMessageStatsRepository) Group(ctx context.Context, filter MessageStatsFilter, group MessageStatsGroup) ([]MessageStatsRow, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	timezone := filter.Timezone
	if _, err := time.LoadLocation(timezone); err != nil || timezone == "" {
		timezone = "UTC"
	}

	key := "''"
	args := make([]any, 0)
	switch group {
	case MessageStatsGroupDay:
		key = "to_char(created_at AT TIME ZONE ?, 'YYYY-MM-DD')"
		args = append(args, timezone)
	case MessageStatsGroupProject:
		key = "COALESCE(CAST(project_id AS TEXT), '')"
	case MessageStatsGroupPhone:
		key = "owner"
	case MessageStatsGroupStatus:
		key = "''"
	default:
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.NewErrorf("unknown message stats group [%s]", group))
	}

	query := repository.db.WithContext(ctx).
		Model(&entities.Message{}).
		Select(fmt.Sprintf("%s AS key, type, status, COUNT(*) AS count", key), args...).
		Where("user_id = ?", filter.UserID).
		Where("created_at >= ?", filter.From).
		Where("created_at < ?", filter.To)

	if len(filter.Types) > 0 {
		query = query.Where("type IN ?", filter.Types)
	}
	if filter.ProjectID != nil {
		query = query.Where("project_id = ?", *filter.ProjectID)
	}
	if filter.Owner != nil {
		query = query.Where("owner = ?", *filter.Owner)
	}

	rows := make([]MessageStatsRow, 0)
	if err := query.Group("1, type, status").Order("1 ASC").Scan(&rows).Error; err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot group messages by [%s] for user [%s]", group, filter.UserID))
	}
	return rows, nil
}

func (repository *gormMessageStatsRepository) PhoneUsage(ctx context.Context, userID entities.UserID, startOfDay time.Time) (map[string]PhoneUsage, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	rows := make([]PhoneUsage, 0)
	err := repository.db.WithContext(ctx).
		Model(&entities.Message{}).
		Select(
			"owner, COUNT(*) FILTER (WHERE sent_at >= ?) AS sent_today, COUNT(*) FILTER (WHERE status IN ?) AS in_flight",
			startOfDay,
			[]entities.MessageStatus{entities.MessageStatusPending, entities.MessageStatusScheduled, entities.MessageStatusSending},
		).
		Where("user_id = ?", userID).
		Where("type = ?", entities.MessageTypeMobileTerminated).
		Where("created_at >= ?", startOfDay.Add(-48*time.Hour)).
		Group("owner").
		Scan(&rows).Error
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load the phone usage of user [%s]", userID))
	}

	result := make(map[string]PhoneUsage, len(rows))
	for _, row := range rows {
		result[row.Owner] = row
	}
	return result, nil
}

func (repository *gormMessageStatsRepository) CountProjectMessagesSince(ctx context.Context, projectID uuid.UUID, since time.Time) (int64, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	var count int64
	err := repository.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("project_id = ?", projectID).
		Where("type = ?", entities.MessageTypeMobileTerminated).
		Where("created_at >= ?", since).
		Count(&count).Error
	if err != nil {
		return 0, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the messages of project [%s]", projectID))
	}
	return count, nil
}

func (repository *gormMessageStatsRepository) CountProjectMessagesByProject(ctx context.Context, userID entities.UserID, since time.Time) (map[uuid.UUID]int64, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	rows := make([]struct {
		ProjectID uuid.UUID
		Count     int64
	}, 0)
	err := repository.db.WithContext(ctx).
		Model(&entities.Message{}).
		Select("project_id, COUNT(*) AS count").
		Where("user_id = ?", userID).
		Where("project_id IS NOT NULL").
		Where("type = ?", entities.MessageTypeMobileTerminated).
		Where("created_at >= ?", since).
		Group("project_id").
		Scan(&rows).Error
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the messages of the projects of user [%s]", userID))
	}

	result := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		result[row.ProjectID] = row.Count
	}
	return result, nil
}
