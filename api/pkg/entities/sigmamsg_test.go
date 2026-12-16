package entities

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestProjectIsIPAllowed(t *testing.T) {
	project := &Project{}
	assert.True(t, project.IsIPAllowed("203.0.113.10"), "an empty allowlist allows every IP address")

	project.AllowedIPs = []string{"203.0.113.10", "10.0.0.0/24", "2001:db8::/32"}
	assert.True(t, project.IsIPAllowed("203.0.113.10"))
	assert.True(t, project.IsIPAllowed("10.0.0.77"))
	assert.True(t, project.IsIPAllowed("2001:db8::1"))
	assert.False(t, project.IsIPAllowed("10.0.1.1"))
	assert.False(t, project.IsIPAllowed("203.0.113.11"))
	assert.False(t, project.IsIPAllowed("not-an-ip"))
}

func TestProjectCanSendFrom(t *testing.T) {
	project := &Project{}
	assert.True(t, project.CanSendFrom("+18005550199"))

	project.PhoneNumbers = []string{"+18005550199"}
	assert.True(t, project.CanSendFrom("+18005550199"))
	assert.False(t, project.CanSendFrom("+18005550100"))
}

func TestRenderTemplate(t *testing.T) {
	content, missing := RenderTemplate("Hi {{name}}, order {{ order_id }} has shipped. Bye {{name}}", map[string]string{"name": "Ali", "order_id": "1042"})
	assert.Equal(t, "Hi Ali, order 1042 has shipped. Bye Ali", content)
	assert.Empty(t, missing)

	content, missing = RenderTemplate("Code {{code}} for {{name}} {{city}}", map[string]string{"name": "Sara"})
	assert.Equal(t, "Code {{code}} for Sara {{city}}", content)
	assert.Equal(t, []string{"city", "code"}, missing)
}

func TestTemplateVariables(t *testing.T) {
	assert.Equal(t, []string{"name", "order_id"}, TemplateVariables("{{order_id}} {{ name }} {{order_id}}"))
	assert.Empty(t, TemplateVariables("no variables"))
}

func TestMessageReroute(t *testing.T) {
	reason := "SIM has no balance"
	failedAt := time.Now().UTC()
	message := &Message{
		Owner:            "+18005550199",
		SIM:              SIM1,
		Status:           MessageStatusFailed,
		FailureReason:    &reason,
		FailedAt:         &failedAt,
		SendAttemptCount: 2,
		MaxSendAttempts:  2,
		AutoRouted:       true,
		RoutedOwners:     []string{"+18005550199"},
	}

	message.Reroute("+18005550100", SIM2, 3, time.Now().UTC())

	assert.Equal(t, "+18005550100", message.Owner)
	assert.Equal(t, SIM2, message.SIM)
	assert.Equal(t, MessageStatus(MessageStatusPending), message.Status)
	assert.Nil(t, message.FailureReason)
	assert.Nil(t, message.FailedAt)
	assert.Equal(t, uint(5), message.MaxSendAttempts)
	assert.True(t, message.CanBeRescheduled())
	assert.Equal(t, []string{"+18005550199", "+18005550100"}, []string(message.RoutedOwners))
	assert.True(t, message.HasBeenRoutedTo("+18005550199"))
}

func TestOTPCodeAttemptsLeft(t *testing.T) {
	otp := &OTPCode{MaxAttempts: 5, Attempts: 2, ExpiresAt: time.Now().Add(time.Minute)}
	assert.Equal(t, uint(3), otp.AttemptsLeft())
	assert.False(t, otp.IsExpired(time.Now()))

	otp.Attempts = 7
	assert.Equal(t, uint(0), otp.AttemptsLeft())
	assert.True(t, otp.IsExpired(time.Now().Add(2*time.Minute)))
}
