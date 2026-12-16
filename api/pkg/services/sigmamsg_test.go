package services

import (
	"context"
	"testing"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type routerPhoneRepository struct {
	repositories.PhoneRepository
	phones []entities.Phone
}

func (repository *routerPhoneRepository) Index(context.Context, entities.UserID, repositories.IndexParams) (*[]entities.Phone, error) {
	phones := append([]entities.Phone{}, repository.phones...)
	return &phones, nil
}

type routerHeartbeatRepository struct {
	repositories.HeartbeatRepository
	last map[string]time.Time
}

func (repository *routerHeartbeatRepository) Last(_ context.Context, _ entities.UserID, owner string) (*entities.Heartbeat, error) {
	timestamp, ok := repository.last[owner]
	if !ok {
		return nil, stacktrace.NewErrorWithCodef(repositories.ErrCodeNotFound, "no heartbeat")
	}
	return &entities.Heartbeat{Owner: owner, Timestamp: timestamp}, nil
}

type routerStatsRepository struct {
	repositories.MessageStatsRepository
	usage map[string]repositories.PhoneUsage
}

func (repository *routerStatsRepository) PhoneUsage(context.Context, entities.UserID, time.Time) (map[string]repositories.PhoneUsage, error) {
	return repository.usage, nil
}

func routerPhone(number string, dailyLimit uint) entities.Phone {
	token := "fcm-token"
	return entities.Phone{ID: uuid.New(), PhoneNumber: number, FcmToken: &token, DailyLimit: dailyLimit, SIM: entities.SIM1}
}

func newTestRouter(phones []entities.Phone, heartbeats map[string]time.Time, usage map[string]repositories.PhoneUsage) *PhoneRouter {
	logger := &noopLogger{}
	return NewPhoneRouter(
		logger,
		telemetry.NewOtelLogger("test", logger),
		&routerPhoneRepository{phones: phones},
		&routerHeartbeatRepository{last: heartbeats},
		&routerStatsRepository{usage: usage},
		nil,
	)
}

func phoneNumbers(phones []*entities.Phone) []string {
	result := make([]string, 0, len(phones))
	for _, phone := range phones {
		result = append(result, phone.PhoneNumber)
	}
	return result
}

func TestPhoneRouterSpreadsMessagesOverOnlinePhones(t *testing.T) {
	now := time.Now().UTC()
	router := newTestRouter(
		[]entities.Phone{routerPhone("+971500000001", 0), routerPhone("+971500000002", 0), routerPhone("+971500000003", 0)},
		map[string]time.Time{"+971500000001": now, "+971500000002": now.Add(-5 * time.Minute), "+971500000003": now.Add(-3 * time.Hour)},
		map[string]repositories.PhoneUsage{"+971500000001": {InFlight: 2}},
	)

	phones, err := router.Assign(context.Background(), "user", nil, nil, 4)
	require.NoError(t, err)

	// the offline phone is skipped and the busy phone gets messages only once the other phone has the same load
	assert.Equal(t, []string{"+971500000002", "+971500000002", "+971500000001", "+971500000002"}, phoneNumbers(phones))
}

func TestPhoneRouterSkipsPhonesAtTheirDailyLimit(t *testing.T) {
	now := time.Now().UTC()
	router := newTestRouter(
		[]entities.Phone{routerPhone("+971500000001", 10), routerPhone("+971500000002", 3)},
		map[string]time.Time{"+971500000001": now, "+971500000002": now},
		map[string]repositories.PhoneUsage{"+971500000001": {SentToday: 10}, "+971500000002": {SentToday: 1}},
	)

	phones, err := router.Assign(context.Background(), "user", nil, nil, 2)
	require.NoError(t, err)
	assert.Equal(t, []string{"+971500000002", "+971500000002"}, phoneNumbers(phones))

	_, err = router.Assign(context.Background(), "user", nil, nil, 3)
	assert.Equal(t, ErrCodeNoPhoneAvailable, stacktrace.GetCode(err))
}

func TestPhoneRouterUsesPoolAndExclusions(t *testing.T) {
	now := time.Now().UTC()
	router := newTestRouter(
		[]entities.Phone{routerPhone("+971500000001", 0), routerPhone("+971500000002", 0), routerPhone("+971500000003", 0)},
		map[string]time.Time{"+971500000001": now, "+971500000002": now, "+971500000003": now},
		map[string]repositories.PhoneUsage{},
	)

	phones, err := router.Assign(context.Background(), "user", []string{"+971500000002", "+971500000003"}, []string{"+971500000002"}, 2)
	require.NoError(t, err)
	assert.Equal(t, []string{"+971500000003", "+971500000003"}, phoneNumbers(phones))

	_, err = router.Assign(context.Background(), "user", []string{"+971500000002"}, []string{"+971500000002"}, 1)
	assert.Equal(t, ErrCodeNoPhoneAvailable, stacktrace.GetCode(err))
}

func TestPhoneRouterQueuesOnLastSeenPhoneWhenAllPhonesAreOffline(t *testing.T) {
	now := time.Now().UTC()
	router := newTestRouter(
		[]entities.Phone{routerPhone("+971500000001", 0), routerPhone("+971500000002", 0)},
		map[string]time.Time{"+971500000001": now.Add(-5 * time.Hour), "+971500000002": now.Add(-2 * time.Hour)},
		map[string]repositories.PhoneUsage{},
	)

	phones, err := router.Assign(context.Background(), "user", nil, nil, 1)
	require.NoError(t, err)
	assert.Equal(t, []string{"+971500000002"}, phoneNumbers(phones))
}

func TestDailyLimitLevel(t *testing.T) {
	assert.Equal(t, "", DailyLimitLevel(50, 0, 80))
	assert.Equal(t, "", DailyLimitLevel(79, 100, 80))
	assert.Equal(t, "warning", DailyLimitLevel(80, 100, 80))
	assert.Equal(t, "reached", DailyLimitLevel(100, 100, 80))
	assert.Equal(t, "", DailyLimitLevel(99, 100, 0))
	assert.Equal(t, "reached", DailyLimitLevel(120, 100, 0))
}

type otpTestRepository struct {
	repositories.OTPCodeRepository
	otp *entities.OTPCode
}

func (repository *otpTestRepository) LastPending(context.Context, entities.UserID, *uuid.UUID, string) (*entities.OTPCode, error) {
	if repository.otp == nil || repository.otp.Status != entities.OTPStatusPending {
		return nil, stacktrace.NewErrorWithCodef(repositories.ErrCodeNotFound, "not found")
	}
	copied := *repository.otp
	return &copied, nil
}

func (repository *otpTestRepository) Update(_ context.Context, otp *entities.OTPCode) error {
	copied := *otp
	repository.otp = &copied
	return nil
}

func (repository *otpTestRepository) IncrementAttempts(context.Context, *entities.OTPCode) (*entities.OTPCode, error) {
	repository.otp.Attempts++
	if repository.otp.Attempts >= repository.otp.MaxAttempts {
		repository.otp.Status = entities.OTPStatusBlocked
	}
	copied := *repository.otp
	return &copied, nil
}

func (repository *otpTestRepository) CountSince(context.Context, entities.UserID, string, time.Time) (int64, *time.Time, error) {
	if repository.otp == nil {
		return 0, nil, nil
	}
	return 1, &repository.otp.CreatedAt, nil
}

func newTestOTPService(otp *entities.OTPCode) (*OTPService, *otpTestRepository) {
	logger := &noopLogger{}
	repository := &otpTestRepository{otp: otp}
	return NewOTPService(logger, telemetry.NewOtelLogger("test", logger), repository, nil), repository
}

func pendingOTP(service *OTPService, code string, expiresIn time.Duration) *entities.OTPCode {
	otp := &entities.OTPCode{
		ID:          uuid.New(),
		UserID:      "user",
		Contact:     "+971500000009",
		Status:      entities.OTPStatusPending,
		MaxAttempts: 3,
		ExpiresAt:   time.Now().UTC().Add(expiresIn),
		CreatedAt:   time.Now().UTC(),
	}
	otp.CodeHash = service.hash(otp.ID, code)
	return otp
}

func TestOTPVerifyCorrectCodeOnlyOnce(t *testing.T) {
	service, repository := newTestOTPService(nil)
	repository.otp = pendingOTP(service, "123456", time.Minute)

	result, err := service.Verify(context.Background(), &OTPVerifyParams{UserID: "user", Contact: "+971500000009", Code: "123456"})
	require.NoError(t, err)
	assert.True(t, result.Verified)
	assert.Equal(t, entities.OTPStatusVerified, repository.otp.Status)

	_, err = service.Verify(context.Background(), &OTPVerifyParams{UserID: "user", Contact: "+971500000009", Code: "123456"})
	assert.Equal(t, repositories.ErrCodeNotFound, stacktrace.GetCode(err), "a verified code cannot be used again")
}

func TestOTPVerifyBlocksAfterTooManyWrongCodes(t *testing.T) {
	service, repository := newTestOTPService(nil)
	repository.otp = pendingOTP(service, "123456", time.Minute)

	for attempt := 1; attempt <= 2; attempt++ {
		result, err := service.Verify(context.Background(), &OTPVerifyParams{UserID: "user", Contact: "+971500000009", Code: "000000"})
		require.NoError(t, err)
		assert.False(t, result.Verified)
		assert.Equal(t, uint(3-attempt), result.AttemptsLeft)
	}

	result, err := service.Verify(context.Background(), &OTPVerifyParams{UserID: "user", Contact: "+971500000009", Code: "000000"})
	require.NoError(t, err)
	assert.False(t, result.Verified)
	assert.Equal(t, entities.OTPStatusBlocked, result.Status)

	_, err = service.Verify(context.Background(), &OTPVerifyParams{UserID: "user", Contact: "+971500000009", Code: "123456"})
	assert.Equal(t, repositories.ErrCodeNotFound, stacktrace.GetCode(err), "a blocked code cannot be verified even with the right code")
}

func TestOTPVerifyExpiredCode(t *testing.T) {
	service, repository := newTestOTPService(nil)
	repository.otp = pendingOTP(service, "123456", -time.Second)

	result, err := service.Verify(context.Background(), &OTPVerifyParams{UserID: "user", Contact: "+971500000009", Code: "123456"})
	require.NoError(t, err)
	assert.False(t, result.Verified)
	assert.Equal(t, entities.OTPStatusExpired, result.Status)
}

func TestOTPResendCooldown(t *testing.T) {
	service, repository := newTestOTPService(nil)
	repository.otp = pendingOTP(service, "123456", time.Minute)

	limit, err := service.CheckResendLimits(context.Background(), "user", "+971500000009")
	require.NoError(t, err)
	require.NotNil(t, limit)
	assert.LessOrEqual(t, limit.RetryAfter, OTPResendCooldown)

	repository.otp.CreatedAt = time.Now().UTC().Add(-2 * time.Minute)
	limit, err = service.CheckResendLimits(context.Background(), "user", "+971500000009")
	require.NoError(t, err)
	assert.Nil(t, limit)
}

func TestOTPGenerateCode(t *testing.T) {
	service, _ := newTestOTPService(nil)
	code, err := service.generateCode(8)
	require.NoError(t, err)
	assert.Len(t, code, 8)
	assert.Regexp(t, `^[0-9]{8}$`, code)
}

func TestStartOfDayInTimezone(t *testing.T) {
	dubai, err := time.LoadLocation("Asia/Dubai")
	require.NoError(t, err)

	now := time.Date(2026, 12, 16, 22, 30, 0, 0, time.UTC) // 02:30 on 17 December in Dubai
	assert.Equal(t, time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC), startOfDayInTimezone(now, dubai))
}

func TestRenderContentKeepsReservedVariables(t *testing.T) {
	content, err := RenderContent("content", "Code {{code}} for {{ app }}", map[string]string{"app": "Shop", "code": "1111"}, "code")
	assert.NoError(t, err)
	assert.Equal(t, "Code {{code}} for Shop", content)

	_, err = RenderContent("content", "Hi {{name}}", map[string]string{"other": "x"}, "code")
	assert.Equal(t, ErrCodeTemplateVariablesMissing, stacktrace.GetCode(err))
}
