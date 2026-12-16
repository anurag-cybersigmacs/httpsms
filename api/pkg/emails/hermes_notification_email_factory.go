package emails

import (
	"fmt"
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/events"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/stacktrace"
	"github.com/go-hermes/hermes/v2"
)

type hermesNotificationEmailFactory struct {
	factory
	config    *HermesGeneratorConfig
	generator hermes.Hermes
}

const webhookSendFailedEventPayloadPlaceholder = "__HTTPSMS_WEBHOOK_SEND_FAILED_EVENT_PAYLOAD__"

// NewHermesNotificationEmailFactory creates a new instance of the UserEmailFactory
func NewHermesNotificationEmailFactory(config *HermesGeneratorConfig) NotificationEmailFactory {
	return &hermesNotificationEmailFactory{
		config:    config,
		generator: config.Generator(),
	}
}

func (factory *hermesNotificationEmailFactory) DiscordSendFailed(user *entities.User, payload *events.DiscordSendFailedPayload) (*Email, error) {
	email := hermes.Email{
		Body: hermes.Body{
			Title: "Hello",
			Intros: []string{
				fmt.Sprintf("We ran into an error while fowarding an incoming SMS to your discord server at %s", user.UserTimeString(time.Now())),
			},
			Dictionary: []hermes.Entry{
				{Key: "Discord Channel ID", Value: payload.DiscordChannelID},
				{Key: "Event Name", Value: payload.EventType},
				{Key: "Phone Number", Value: factory.formatPhoneNumber(payload.Owner)},
				{Key: "HTTP Response Code", Value: factory.formatHTTPResponseCode(payload.HTTPResponseStatusCode)},
				{Key: "Error Message / HTTP Response", Value: payload.ErrorMessage},
			},
			Actions: []hermes.Action{
				{
					Instructions: fmt.Sprintf("Usually this error happens because you have revoked permissions for the %s discord app on your discord channel. You can always grant %s permission to post to your discord channel under the settings page.", factory.config.AppName, factory.config.AppName),
					Button: hermes.Button{
						Color:     "#329ef4",
						TextColor: "#FFFFFF",
						Text:      "DISCORD SETTINGS",
						Link:      factory.config.link("/settings/#discord-settings"),
					},
				},
			},
			Signature: "Cheers",
			Outros: []string{
				fmt.Sprintf("You can disable this email notification on %s", factory.config.link("/settings/#email-notifications")),
			},
		},
	}

	html, err := factory.generator.GenerateHTML(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate html email")
	}

	text, err := factory.generator.GeneratePlainText(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate text email")
	}

	return &Email{
		ToEmail: user.Email,
		Subject: "📢 We could not forward an incoming message to your discord server",
		HTML:    html,
		Text:    text,
	}, nil
}

func (factory *hermesNotificationEmailFactory) WebhookSendFailed(user *entities.User, payload *events.WebhookSendFailedPayload) (*Email, error) {
	formattedPayload, formattedPayloadHTML := formatEventPayload(payload.EventPayload)

	email := hermes.Email{
		Body: hermes.Body{
			Title: "Hello",
			Intros: []string{
				fmt.Sprintf("We ran into an error while fowarding a webhook event from %s to your webserver at %s", factory.config.AppName, user.UserTimeString(time.Now())),
			},
			Dictionary: []hermes.Entry{
				{Key: "Server URL", Value: payload.WebhookURL},
				{Key: "Event Name", Value: payload.EventType},
				{Key: "Event ID", Value: payload.EventID},
				{Key: "Phone Number", Value: factory.formatPhoneNumber(payload.Owner)},
				{Key: "HTTP Response Code", Value: factory.formatHTTPResponseCode(payload.HTTPResponseStatusCode)},
				{Key: "Error Message / HTTP Response", Value: payload.ErrorMessage},
				{
					Key:         "Event Payload",
					Value:       webhookSendFailedEventPayloadPlaceholder,
					UnsafeValue: formattedPayloadHTML,
				},
			},
			Actions: []hermes.Action{
				{
					Instructions: fmt.Sprintf("Usually this error happens because your webserver is either offline or inaccessible, you can always configure the webhook endpoint on the %s website under the settings page.", factory.config.AppName),
					Button: hermes.Button{
						Color:     "#329ef4",
						TextColor: "#FFFFFF",
						Text:      "WEBHOOK SETTINGS",
						Link:      factory.config.link("/settings/#webhook-settings"),
					},
				},
			},
			Signature: "Cheers",
			Outros: []string{
				fmt.Sprintf("You can disable this email notification on %s", factory.config.link("/settings/#email-notifications")),
			},
		},
	}

	html, err := factory.generator.GenerateHTML(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate html email")
	}

	eventPayloadEntryIndex := len(email.Body.Dictionary) - 1
	text, err := generateWebhookSendFailedPlainText(func(value string) (string, error) {
		email.Body.Dictionary[eventPayloadEntryIndex].Value = value
		return factory.generator.GeneratePlainText(email)
	}, formattedPayload)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate text email")
	}

	return &Email{
		ToEmail: user.Email,
		Subject: "📢 We could not forward a webhook event to your server",
		HTML:    html,
		Text:    text,
	}, nil
}

func generateWebhookSendFailedPlainText(generate func(string) (string, error), formattedPayload string) (string, error) {
	text, err := generate(webhookSendFailedEventPayloadPlaceholder)
	if err != nil {
		return "", err
	}

	if strings.Contains(text, webhookSendFailedEventPayloadPlaceholder) {
		// Hermes/html2text collapses dictionary whitespace, so restore the payload after plain-text generation.
		return replaceWebhookSendFailedEventPayloadPlaceholder(text, formattedPayload), nil
	}

	// Preserve the real payload if a Hermes change stops carrying the placeholder through unchanged.
	return generate(formattedPayload)
}

func replaceWebhookSendFailedEventPayloadPlaceholder(text string, formattedPayload string) string {
	before, after, found := strings.Cut(text, webhookSendFailedEventPayloadPlaceholder)
	if !found {
		return text
	}

	return before + formattedPayload + after
}

func (factory *hermesNotificationEmailFactory) MessageExpired(user *entities.User, payload *events.MessageSendExpiredPayload) (*Email, error) {
	email := hermes.Email{
		Body: hermes.Body{
			Title: "Hello",
			Intros: []string{
				fmt.Sprintf("The SMS message which you sent to %s has expired at %s and you will need to resend this message.", factory.formatPhoneNumber(payload.Contact), user.UserTimeString(time.Now())),
			},
			Dictionary: []hermes.Entry{
				{Key: "ID", Value: payload.MessageID.String()},
				{Key: "From", Value: factory.formatPhoneNumber(payload.Owner)},
				{Key: "To", Value: factory.formatPhoneNumber(payload.Contact)},
				{Key: "Message", Value: payload.Content},
				{Key: "Encrypted", Value: factory.formatBool(payload.Encrypted)},
			},
			Actions: []hermes.Action{
				{
					Instructions: fmt.Sprintf("Messages usually expire because we couldn't connect with your mobile phone to send the outgoing SMS. You can fix this by making sure your phone is connected to the internet and also connect your phone to the charger all the time since Android may kill the %s app if it has been active for a very long time so save phone battery.", factory.config.AppName),
					Button: hermes.Button{
						Color:     "#329ef4",
						TextColor: "#FFFFFF",
						Text:      "VIEW MESSAGES",
						Link:      factory.config.link("/threads"),
					},
				},
			},
			Signature: "Cheers",
			Outros: []string{
				fmt.Sprintf("You can disable this email notification on %s", factory.config.link("/settings/#email-notifications")),
			},
		},
	}

	html, err := factory.generator.GenerateHTML(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate html email")
	}

	text, err := factory.generator.GeneratePlainText(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate text email")
	}

	return &Email{
		ToEmail: user.Email,
		Subject: fmt.Sprintf("📢 Your SMS message has expired on %s", factory.config.AppName),
		HTML:    html,
		Text:    text,
	}, nil
}

func (factory *hermesNotificationEmailFactory) MessageFailed(user *entities.User, payload *events.MessageSendFailedPayload) (*Email, error) {
	email := hermes.Email{
		Body: hermes.Body{
			Title: "Hello",
			Intros: []string{
				fmt.Sprintf("The SMS message which you sent to %s has failed at %s and you will need to resend this message.", factory.formatPhoneNumber(payload.Contact), user.UserTimeString(time.Now())),
			},
			Dictionary: []hermes.Entry{
				{Key: "ID", Value: payload.ID.String()},
				{Key: "From", Value: factory.formatPhoneNumber(payload.Owner)},
				{Key: "To", Value: factory.formatPhoneNumber(payload.Contact)},
				{Key: "Message", Value: payload.Content},
				{Key: "Encrypted", Value: factory.formatBool(payload.Encrypted)},
				{Key: "Failure Reason", Value: payload.ErrorMessage},
			},
			Actions: []hermes.Action{
				{
					Instructions: fmt.Sprintf("Check the default SMS messaging app on your phone to find out the exact reason why the message failed. Usually messages fail because the %s app phone has been un-installed or it is not active. Logout and login again on the mobile app on your Android phone and retry sending the SMS.", factory.config.AppName),
					Button: hermes.Button{
						Color:     "#329ef4",
						TextColor: "#FFFFFF",
						Text:      "VIEW MESSAGES",
						Link:      factory.config.link("/threads"),
					},
				},
			},
			Signature: "Cheers",
			Outros: []string{
				fmt.Sprintf("You can disable this email notification on %s", factory.config.link("/settings/#email-notifications")),
			},
		},
	}

	html, err := factory.generator.GenerateHTML(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate html email")
	}

	text, err := factory.generator.GeneratePlainText(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate text email")
	}

	return &Email{
		ToEmail: user.Email,
		Subject: fmt.Sprintf("📢 Your SMS message has failed on %s", factory.config.AppName),
		HTML:    html,
		Text:    text,
	}, nil
}

func (factory *hermesNotificationEmailFactory) PhoneDailyLimit(user *entities.User, payload *events.PhoneDailyLimitWarningPayload) (*Email, error) {
	intro := fmt.Sprintf("Your phone %s has sent %s of the %s SMS messages its SIM plan allows today.", factory.formatPhoneNumber(payload.Owner), factory.formatQuantity(payload.SentToday), factory.formatQuantity(payload.DailyLimit))
	subject := "⚠️ Your phone is close to its daily SMS limit"
	if payload.LimitReached {
		intro = fmt.Sprintf("Your phone %s has reached the daily limit of %s SMS messages of its SIM plan.", factory.formatPhoneNumber(payload.Owner), factory.formatQuantity(payload.DailyLimit))
		subject = "⛔ Your phone has reached its daily SMS limit"
	}

	email := hermes.Email{
		Body: hermes.Body{
			Title: "Hello",
			Intros: []string{
				intro,
				fmt.Sprintf("Messages without a from phone number are sent by your other online phones until the limit resets at midnight in your timezone (%s).", user.Timezone),
			},
			Dictionary: []hermes.Entry{
				{Key: "Phone Number", Value: factory.formatPhoneNumber(payload.Owner)},
				{Key: "Sent Today", Value: factory.formatQuantity(payload.SentToday)},
				{Key: "Daily Limit", Value: factory.formatQuantity(payload.DailyLimit)},
				{Key: "Date", Value: payload.Date},
			},
			Actions: []hermes.Action{
				{
					Instructions: "You can change the daily limit of the phone on the settings page.",
					Button: hermes.Button{
						Color:     "#329ef4",
						TextColor: "#FFFFFF",
						Text:      "PHONE SETTINGS",
						Link:      factory.config.link("/settings/#phones"),
					},
				},
			},
			Signature: "Cheers",
			Outros: []string{
				fmt.Sprintf("You can disable this email notification on %s", factory.config.link("/settings/#email-notifications")),
			},
		},
	}

	html, err := factory.generator.GenerateHTML(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate html email")
	}

	text, err := factory.generator.GeneratePlainText(email)
	if err != nil {
		return nil, stacktrace.Propagatef(err, "cannot generate text email")
	}

	return &Email{
		ToEmail: user.Email,
		Subject: subject,
		HTML:    html,
		Text:    text,
	}, nil
}
