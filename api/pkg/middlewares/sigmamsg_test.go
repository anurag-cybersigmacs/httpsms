package middlewares

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

type testLogger struct{}

func (l *testLogger) Error(_ error)                           {}
func (l *testLogger) WithService(_ string) telemetry.Logger   { return l }
func (l *testLogger) WithString(_, _ string) telemetry.Logger { return l }
func (l *testLogger) WithSpan(_ trace.Span) telemetry.Logger  { return l }
func (l *testLogger) Trace(_ string)                          {}
func (l *testLogger) Info(_ string)                           {}
func (l *testLogger) Warn(_ error)                            {}
func (l *testLogger) Debug(_ string)                          {}
func (l *testLogger) Fatal(_ error)                           {}
func (l *testLogger) Printf(_ string, _ ...interface{})       {}

func TestSendScopeRoutes(t *testing.T) {
	assert.True(t, isSendScopeRoute(fiber.MethodPost, "/v1/messages/send"))
	assert.True(t, isSendScopeRoute(fiber.MethodPost, "/v1/messages/bulk-send"))
	assert.True(t, isSendScopeRoute(fiber.MethodGet, "/v1/messages/32343a19-da5e-4b1b-a767-3298a73703cb"))
	assert.True(t, isSendScopeRoute(fiber.MethodPost, "/v1/otp/send"))
	assert.True(t, isSendScopeRoute(fiber.MethodPost, "/v1/otp/verify"))
	assert.True(t, isSendScopeRoute(fiber.MethodGet, "/v1/projects/current"))
	assert.True(t, isSendScopeRoute(fiber.MethodGet, "/v1/reports"))

	assert.False(t, isSendScopeRoute(fiber.MethodGet, "/v1/messages/search"))
	assert.False(t, isSendScopeRoute(fiber.MethodGet, "/v1/messages"))
	assert.False(t, isSendScopeRoute(fiber.MethodDelete, "/v1/messages/32343a19-da5e-4b1b-a767-3298a73703cb"))
	assert.False(t, isSendScopeRoute(fiber.MethodGet, "/v1/webhooks"))
	assert.False(t, isSendScopeRoute(fiber.MethodPost, "/v1/templates"))
}

func TestBlockedProjectRoutes(t *testing.T) {
	for _, path := range []string{"/v1/users/me", "/v1/projects", "/v1/projects/32343a19-da5e-4b1b-a767-3298a73703cb", "/v1/phone-api-keys", "/v1/billing/usage"} {
		assert.True(t, blockedProjectRoutes.MatchString(path), path)
	}
	assert.False(t, blockedProjectRoutes.MatchString("/v1/messages/send"))
	assert.True(t, currentProjectRoute.MatchString("/v1/projects/current"))
}

func TestClientIP(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error { return c.SendString(ClientIP(c)) })

	request := func(headers map[string]string) string {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})
		require.NoError(t, err)
		body, _ := io.ReadAll(resp.Body)
		return string(body)
	}

	t.Setenv("CLIENT_IP_HEADER", "")
	assert.Equal(t, "198.51.100.7", request(map[string]string{"X-Forwarded-For": "203.0.113.1, 198.51.100.7"}), "the last address is the one added by the proxy")

	t.Setenv("CLIENT_IP_HEADER", "X-Real-IP")
	assert.Equal(t, "198.51.100.8", request(map[string]string{"X-Real-IP": "198.51.100.8", "X-Forwarded-For": "203.0.113.1"}))
	assert.NotEqual(t, "not-an-ip", request(map[string]string{"X-Real-IP": "not-an-ip"}))
}

type memoryIdempotencyRepository struct {
	repositories.IdempotencyKeyRepository
	mutex sync.Mutex
	keys  map[string]*entities.IdempotencyKey
}

func (repository *memoryIdempotencyRepository) Reserve(_ context.Context, key *entities.IdempotencyKey) (bool, *entities.IdempotencyKey, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if existing, ok := repository.keys[key.ID]; ok {
		copied := *existing
		return false, &copied, nil
	}
	copied := *key
	repository.keys[key.ID] = &copied
	return true, key, nil
}

func (repository *memoryIdempotencyRepository) Complete(_ context.Context, key *entities.IdempotencyKey) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	stored := repository.keys[key.ID]
	stored.StatusCode = key.StatusCode
	stored.ResponseBody = key.ResponseBody
	stored.Completed = true
	return nil
}

func (repository *memoryIdempotencyRepository) Release(_ context.Context, id string) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	delete(repository.keys, id)
	return nil
}

func (repository *memoryIdempotencyRepository) DeleteExpired(context.Context) error { return nil }

func TestIdempotencyReplaysTheFirstResponse(t *testing.T) {
	logger := &testLogger{}
	repository := &memoryIdempotencyRepository{keys: map[string]*entities.IdempotencyKey{}}
	calls := 0

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(ContextKeyAuthUserID, entities.AuthContext{ID: "user", Email: "user@example.com"})
		return c.Next()
	})
	app.Post("/v1/messages/send", Idempotency(logger, telemetry.NewOtelLogger("test", logger), repository), func(c fiber.Ctx) error {
		calls++
		if strings.Contains(string(c.Body()), "fail") {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error"})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "call": calls})
	})

	send := func(key string, body string) (*http.Response, string) {
		req := httptest.NewRequest(http.MethodPost, "/v1/messages/send", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set(HeaderIdempotencyKey, key)
		}
		resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})
		require.NoError(t, err)
		data, _ := io.ReadAll(resp.Body)
		return resp, string(data)
	}

	first, firstBody := send("order-1042", `{"to":"+971500000009"}`)
	assert.Equal(t, http.StatusOK, first.StatusCode)

	second, secondBody := send("order-1042", `{"to":"+971500000009"}`)
	assert.Equal(t, http.StatusOK, second.StatusCode)
	assert.Equal(t, "true", second.Header.Get(HeaderIdempotentReplayed))
	assert.Equal(t, firstBody, secondBody)
	assert.Equal(t, 1, calls, "the message is only sent once")

	conflict, _ := send("order-1042", `{"to":"+971500000010"}`)
	assert.Equal(t, http.StatusUnprocessableEntity, conflict.StatusCode, "a key cannot be reused with another body")

	send("", `{"to":"+971500000009"}`)
	assert.Equal(t, 2, calls, "requests without a key are not deduplicated")

	failed, _ := send("order-1043", `{"fail":true}`)
	assert.Equal(t, http.StatusInternalServerError, failed.StatusCode)
	send("order-1043", `{"fail":true}`)
	assert.Equal(t, 4, calls, "a failed request can be retried with the same key")
}
