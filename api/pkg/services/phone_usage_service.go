package services

import (
	"context"
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/cache"
	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/events"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
)

// PhoneUsageService tracks how many messages each phone sends per day and warns before a SIM plan runs out
type PhoneUsageService struct {
	service
	logger          telemetry.Logger
	tracer          telemetry.Tracer
	phoneRepository repositories.PhoneRepository
	statsRepository repositories.MessageStatsRepository
	userRepository  repositories.UserRepository
	cache           cache.Cache
	dispatcher      *EventDispatcher
}

// NewPhoneUsageService creates a new PhoneUsageService
func NewPhoneUsageService(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	phoneRepository repositories.PhoneRepository,
	statsRepository repositories.MessageStatsRepository,
	userRepository repositories.UserRepository,
	cache cache.Cache,
	dispatcher *EventDispatcher,
) (s *PhoneUsageService) {
	return &PhoneUsageService{
		logger:          logger.WithService(fmt.Sprintf("%T", s)),
		tracer:          tracer,
		phoneRepository: phoneRepository,
		statsRepository: statsRepository,
		userRepository:  userRepository,
		cache:           cache,
		dispatcher:      dispatcher,
	}
}

// DailyLimitLevel returns "reached" when a phone has used its daily limit, "warning" when it has used the alert percentage and "" otherwise
func DailyLimitLevel(sentToday int64, dailyLimit uint, alertPercent uint) string {
	if dailyLimit == 0 {
		return ""
	}
	if sentToday >= int64(dailyLimit) {
		return "reached"
	}
	if alertPercent > 0 && alertPercent < 100 && sentToday*100 >= int64(dailyLimit)*int64(alertPercent) {
		return "warning"
	}
	return ""
}

// CheckDailyLimit dispatches the events.EventTypePhoneDailyLimitWarning event once a day when a phone is close to or at its daily limit
func (service *PhoneUsageService) CheckDailyLimit(ctx context.Context, source string, userID entities.UserID, owner string) error {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	phone, err := service.phoneRepository.Load(ctx, userID, owner)
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return nil
	}
	if err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load phone [%s] of user [%s]", owner, userID))
	}

	if phone.DailyLimit == 0 {
		return nil
	}

	location := userTimezone(ctx, service.userRepository, userID)
	startOfDay := startOfDayInTimezone(time.Now(), location)
	usage, err := service.statsRepository.PhoneUsage(ctx, userID, startOfDay)
	if err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load the usage of phone [%s]", phone.ID))
	}

	sentToday := usage[phone.PhoneNumber].SentToday
	level := DailyLimitLevel(sentToday, phone.DailyLimit, phone.DailyLimitAlertPercent)
	if level == "" {
		return nil
	}

	date := startOfDay.In(location).Format(time.DateOnly)
	cacheKey := fmt.Sprintf("phone-daily-limit:%s:%s:%s", phone.ID, date, level)
	if _, err = service.cache.Get(ctx, cacheKey); err == nil {
		return nil
	}
	if err = service.cache.Set(ctx, cacheKey, level, 26*time.Hour); err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot store the daily limit alert of phone [%s]", phone.ID))
	}

	event, err := service.createEvent(events.EventTypePhoneDailyLimitWarning, source, &events.PhoneDailyLimitWarningPayload{
		PhoneID:      phone.ID,
		UserID:       phone.UserID,
		Owner:        phone.PhoneNumber,
		DailyLimit:   phone.DailyLimit,
		SentToday:    uint(sentToday),
		AlertPercent: phone.DailyLimitAlertPercent,
		LimitReached: level == "reached",
		Date:         date,
		Timestamp:    time.Now().UTC(),
	})
	if err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot create [%s] event for phone [%s]", events.EventTypePhoneDailyLimitWarning, phone.ID))
	}

	if err = service.dispatcher.Dispatch(ctx, event); err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot dispatch [%s] event for phone [%s]", event.Type(), phone.ID))
	}

	ctxLogger.Info(fmt.Sprintf("phone [%s] has sent [%d] of [%d] messages today", phone.ID, sentToday, phone.DailyLimit))
	return nil
}
