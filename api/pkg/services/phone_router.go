package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
)

const (
	// ErrCodeNoPhoneAvailable is returned when there is no phone which can send an auto-routed message
	ErrCodeNoPhoneAvailable = stacktrace.ErrorCode(2010)

	// phoneOnlineWindow is how recent the last heartbeat of a phone must be for the phone to be considered online.
	// The Android app sends a heartbeat about every 15 minutes.
	phoneOnlineWindow = 35 * time.Minute

	maxRoutablePhones = 200
)

// PhoneCandidate is a phone which can send auto-routed messages, with its current load
type PhoneCandidate struct {
	Phone         *entities.Phone `json:"-"`
	PhoneNumber   string          `json:"phone_number" example:"+18005550199"`
	Online        bool            `json:"online" example:"true"`
	LastHeartbeat *time.Time      `json:"last_heartbeat" example:"2022-06-05T14:26:02.302718+03:00"`
	SentToday     int64           `json:"sent_today" example:"12"`
	InFlight      int64           `json:"in_flight" example:"1"`
	DailyLimit    uint            `json:"daily_limit" example:"100"`
	assigned      int64
}

// remaining returns how many more messages the phone can send today, or -1 when there is no limit
func (candidate *PhoneCandidate) remaining() int64 {
	if candidate.DailyLimit == 0 {
		return -1
	}
	left := int64(candidate.DailyLimit) - candidate.SentToday - candidate.InFlight - candidate.assigned
	if left < 0 {
		return 0
	}
	return left
}

func (candidate *PhoneCandidate) load() int64 {
	return candidate.InFlight + candidate.assigned
}

// PhoneRouter picks the phone which sends a message when the request has no "from" phone number.
// It prefers online phones, skips phones which have reached the daily limit of their SIM plan and
// spreads messages over the phones with the lowest number of messages waiting to be sent.
type PhoneRouter struct {
	logger              telemetry.Logger
	tracer              telemetry.Tracer
	phoneRepository     repositories.PhoneRepository
	heartbeatRepository repositories.HeartbeatRepository
	statsRepository     repositories.MessageStatsRepository
	userRepository      repositories.UserRepository
}

// NewPhoneRouter creates a new PhoneRouter
func NewPhoneRouter(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	phoneRepository repositories.PhoneRepository,
	heartbeatRepository repositories.HeartbeatRepository,
	statsRepository repositories.MessageStatsRepository,
	userRepository repositories.UserRepository,
) (router *PhoneRouter) {
	return &PhoneRouter{
		logger:              logger.WithService(fmt.Sprintf("%T", router)),
		tracer:              tracer,
		phoneRepository:     phoneRepository,
		heartbeatRepository: heartbeatRepository,
		statsRepository:     statsRepository,
		userRepository:      userRepository,
	}
}

// Candidates returns the phones of a user which can send auto-routed messages.
// pool limits the phones to a list of phone numbers and exclude removes phone numbers.
func (router *PhoneRouter) Candidates(ctx context.Context, userID entities.UserID, pool []string, exclude []string) ([]*PhoneCandidate, error) {
	ctx, span := router.tracer.Start(ctx)
	defer span.End()

	phones, err := router.phoneRepository.Index(ctx, userID, repositories.IndexParams{Limit: maxRoutablePhones})
	if err != nil {
		return nil, router.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load the phones of user [%s]", userID))
	}

	usage, err := router.statsRepository.PhoneUsage(ctx, userID, startOfDayInTimezone(time.Now(), userTimezone(ctx, router.userRepository, userID)))
	if err != nil {
		return nil, router.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load the phone usage of user [%s]", userID))
	}

	allowed := toSet(pool)
	excluded := toSet(exclude)
	now := time.Now().UTC()

	candidates := make([]*PhoneCandidate, 0, len(*phones))
	for index := range *phones {
		phone := &(*phones)[index]
		if phone.FcmToken == nil || *phone.FcmToken == "" {
			continue
		}
		if len(allowed) > 0 && !allowed[phone.PhoneNumber] {
			continue
		}
		if excluded[phone.PhoneNumber] {
			continue
		}

		candidate := &PhoneCandidate{
			Phone:       phone,
			PhoneNumber: phone.PhoneNumber,
			SentToday:   usage[phone.PhoneNumber].SentToday,
			InFlight:    usage[phone.PhoneNumber].InFlight,
			DailyLimit:  phone.DailyLimit,
		}

		if heartbeat, err := router.heartbeatRepository.Last(ctx, userID, phone.PhoneNumber); err == nil && heartbeat != nil {
			timestamp := heartbeat.Timestamp
			candidate.LastHeartbeat = &timestamp
			candidate.Online = now.Sub(timestamp) <= phoneOnlineWindow
		}

		candidates = append(candidates, candidate)
	}

	return candidates, nil
}

// Assign picks a phone for each of count messages. It returns an error with ErrCodeNoPhoneAvailable when no phone can send the messages.
func (router *PhoneRouter) Assign(ctx context.Context, userID entities.UserID, pool []string, exclude []string, count int) ([]*entities.Phone, error) {
	ctx, span, ctxLogger := router.tracer.StartWithLogger(ctx, router.logger)
	defer span.End()

	candidates, err := router.Candidates(ctx, userID, pool, exclude)
	if err != nil {
		return nil, router.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load the phones which can send messages for user [%s]", userID))
	}

	if len(candidates) == 0 {
		if len(pool) > 0 {
			return nil, router.tracer.WrapErrorSpan(span, stacktrace.NewErrorWithCodef(ErrCodeNoPhoneAvailable, "none of the phones of this project can send messages. Install the app on a phone in the pool [%v]", pool))
		}
		return nil, router.tracer.WrapErrorSpan(span, stacktrace.NewErrorWithCodef(ErrCodeNoPhoneAvailable, "there is no phone which can send messages. Install the Android app on your phone and sign in"))
	}

	online := make([]*PhoneCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.Online {
			online = append(online, candidate)
		}
	}

	// When no phone has sent a recent heartbeat, queue the message on the phone which was seen last.
	// The message is sent when the phone comes back online.
	if len(online) == 0 {
		sort.SliceStable(candidates, func(i, j int) bool {
			return heartbeatTime(candidates[i]).After(heartbeatTime(candidates[j]))
		})
		online = candidates
		ctxLogger.Warn(stacktrace.NewErrorf("no phone of user [%s] has sent a heartbeat in the last [%s]", userID, phoneOnlineWindow))
	}

	result := make([]*entities.Phone, 0, count)
	for i := 0; i < count; i++ {
		best := router.pick(online)
		if best == nil {
			return nil, router.tracer.WrapErrorSpan(span, stacktrace.NewErrorWithCodef(ErrCodeNoPhoneAvailable, "all the phones have reached the daily SMS limit of their SIM plan. %d of %d messages could be assigned", i, count))
		}
		best.assigned++
		result = append(result, best.Phone)
	}

	return result, nil
}

func (router *PhoneRouter) pick(candidates []*PhoneCandidate) *PhoneCandidate {
	var best *PhoneCandidate
	for _, candidate := range candidates {
		if candidate.remaining() == 0 {
			continue
		}
		if best == nil ||
			candidate.load() < best.load() ||
			(candidate.load() == best.load() && candidate.SentToday+candidate.assigned < best.SentToday+best.assigned) {
			best = candidate
		}
	}
	return best
}

func heartbeatTime(candidate *PhoneCandidate) time.Time {
	if candidate.LastHeartbeat == nil {
		return time.Time{}
	}
	return *candidate.LastHeartbeat
}

func toSet(values []string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}
