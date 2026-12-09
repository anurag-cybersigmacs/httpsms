package services

import (
	"context"
	"testing"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type billingUsageRepositoryStub struct {
	repositories.BillingUsageRepository
	usage           *entities.BillingUsage
	getCurrentCalls int
}

func (repository *billingUsageRepositoryStub) GetCurrent(_ context.Context, _ entities.UserID) (*entities.BillingUsage, error) {
	repository.getCurrentCalls++
	return repository.usage, nil
}

// billingCacheStub reports every key as present, so the limit exceeded email is treated as already sent.
type billingCacheStub struct{}

func (billingCacheStub) Set(_ context.Context, _ string, _ string, _ time.Duration) error {
	return nil
}

func (billingCacheStub) Get(_ context.Context, _ string) (string, error) {
	return "", nil
}

func newBillingServiceForTest(limitsEnabled bool, users repositories.UserRepository, usages repositories.BillingUsageRepository) *BillingService {
	logger := newRecordingLogger()
	return NewBillingService(
		logger,
		telemetry.NewOtelLogger("test", logger),
		billingCacheStub{},
		nil,
		nil,
		usages,
		users,
		limitsEnabled,
	)
}

func TestBillingService_IsEntitledWithCount_LimitsDisabledAllowsUnlimitedMessages(t *testing.T) {
	users := &entitlementUserRepository{user: &entities.User{ID: "user-id", SubscriptionName: entities.SubscriptionNameFree}}
	usages := &billingUsageRepositoryStub{usage: &entities.BillingUsage{SentMessages: 1_000_000}}
	service := newBillingServiceForTest(false, users, usages)

	message := service.IsEntitledWithCount(context.Background(), "user-id", 50_000)

	assert.Nil(t, message)
	assert.Zero(t, users.loadCalls)
	assert.Zero(t, usages.getCurrentCalls)
}

func TestBillingService_IsEntitledWithCount_LimitsEnabledBlocksFreeUserOverLimit(t *testing.T) {
	users := &entitlementUserRepository{user: &entities.User{ID: "user-id", SubscriptionName: entities.SubscriptionNameFree}}
	usages := &billingUsageRepositoryStub{usage: &entities.BillingUsage{SentMessages: 200}}
	service := newBillingServiceForTest(true, users, usages)

	message := service.IsEntitledWithCount(context.Background(), "user-id", 1)

	require.NotNil(t, message)
	assert.Contains(t, *message, "exceeded your limit of [200] messages")
}

func TestBillingService_SendUsageAlert_LimitsDisabledDoesNotLoadUsage(t *testing.T) {
	users := &entitlementUserRepository{user: &entities.User{ID: "user-id", SubscriptionName: entities.SubscriptionNameFree}}
	usages := &billingUsageRepositoryStub{usage: &entities.BillingUsage{SentMessages: 160}}
	service := newBillingServiceForTest(false, users, usages)

	service.sendUsageAlert(context.Background(), "user-id")

	assert.Zero(t, users.loadCalls)
	assert.Zero(t, usages.getCurrentCalls)
}
