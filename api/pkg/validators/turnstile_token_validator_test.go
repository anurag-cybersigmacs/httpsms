package validators

import (
	"context"
	"testing"

	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/stretchr/testify/assert"
)

func newMessageSearchValidator(turnstileSecret string) *MessageHandlerValidator {
	logger := &contactValidatorNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	// A nil HTTP client makes any call to Cloudflare panic, proving no request is made.
	tokenValidator := NewTurnstileTokenValidator(logger, tracer, turnstileSecret, nil)
	return NewMessageHandlerValidator(logger, tracer, nil, tokenValidator)
}

func validMessageSearch(token string) requests.MessageSearch {
	return requests.MessageSearch{Skip: "0", Limit: "10", Token: token}
}

func TestTurnstileTokenValidator_WithoutSecretKeyIsDisabledAndAcceptsAnyToken(t *testing.T) {
	validator := NewTurnstileTokenValidator(&contactValidatorNoopLogger{}, telemetry.NewOtelLogger("test", &contactValidatorNoopLogger{}), "", nil)

	assert.False(t, validator.Enabled())
	assert.True(t, validator.ValidateToken(context.Background(), "127.0.0.1", ""))
}

func TestMessageHandlerValidator_ValidateMessageSearch_WithoutTurnstileDoesNotRequireToken(t *testing.T) {
	errors := newMessageSearchValidator("").ValidateMessageSearch(context.Background(), validMessageSearch(""))

	assert.Empty(t, errors)
}

func TestMessageHandlerValidator_ValidateMessageSearch_WithTurnstileRequiresToken(t *testing.T) {
	errors := newMessageSearchValidator("secret-key").ValidateMessageSearch(context.Background(), validMessageSearch(""))

	assert.Contains(t, errors, "token")
}
