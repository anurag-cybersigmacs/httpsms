package events

import (
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/google/uuid"
)

// EventTypePhoneDailyLimitWarning is emitted when a phone has used most of the daily SMS limit of its SIM plan
const EventTypePhoneDailyLimitWarning = "phone.daily_limit.warning"

// PhoneDailyLimitWarningPayload is the payload of the EventTypePhoneDailyLimitWarning event
type PhoneDailyLimitWarningPayload struct {
	PhoneID      uuid.UUID       `json:"phone_id"`
	UserID       entities.UserID `json:"user_id"`
	Owner        string          `json:"owner"`
	DailyLimit   uint            `json:"daily_limit"`
	SentToday    uint            `json:"sent_today"`
	AlertPercent uint            `json:"alert_percent"`
	LimitReached bool            `json:"limit_reached"`
	Date         string          `json:"date"`
	Timestamp    time.Time       `json:"timestamp"`
}
