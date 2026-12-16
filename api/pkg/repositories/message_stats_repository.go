package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/NdoleStudio/httpsms/pkg/entities"
)

// MessageStatsGroup is the dimension used to group message counts
type MessageStatsGroup string

const (
	// MessageStatsGroupDay groups message counts by day in the timezone of the filter
	MessageStatsGroupDay = MessageStatsGroup("day")
	// MessageStatsGroupProject groups message counts by project
	MessageStatsGroupProject = MessageStatsGroup("project")
	// MessageStatsGroupPhone groups message counts by the phone number which sent the message
	MessageStatsGroupPhone = MessageStatsGroup("phone")
	// MessageStatsGroupStatus groups message counts by status only
	MessageStatsGroupStatus = MessageStatsGroup("status")
)

// MessageStatsFilter filters the messages which are counted
type MessageStatsFilter struct {
	UserID    entities.UserID
	Types     []entities.MessageType
	From      time.Time
	To        time.Time
	Timezone  string
	ProjectID *uuid.UUID
	Owner     *string
}

// MessageStatsRow is the number of messages with a status in a group
type MessageStatsRow struct {
	Key    string                 `json:"key"`
	Type   entities.MessageType   `json:"type"`
	Status entities.MessageStatus `json:"status"`
	Count  int64                  `json:"count"`
}

// PhoneUsage is the number of messages a phone has sent today and the number which are still waiting to be sent
type PhoneUsage struct {
	Owner     string `json:"owner"`
	SentToday int64  `json:"sent_today"`
	InFlight  int64  `json:"in_flight"`
}

// MessageStatsRepository counts entities.Message for reports and limits
type MessageStatsRepository interface {
	// Group counts messages grouped by a dimension and by status
	Group(ctx context.Context, filter MessageStatsFilter, group MessageStatsGroup) ([]MessageStatsRow, error)

	// PhoneUsage returns the usage of every phone of a user since the start of the day
	PhoneUsage(ctx context.Context, userID entities.UserID, startOfDay time.Time) (map[string]PhoneUsage, error)

	// CountProjectMessagesSince counts the outgoing messages a project has queued since a time
	CountProjectMessagesSince(ctx context.Context, projectID uuid.UUID, since time.Time) (int64, error)

	// CountProjectMessagesByProject counts the outgoing messages of every project of a user since a time
	CountProjectMessagesByProject(ctx context.Context, userID entities.UserID, since time.Time) (map[uuid.UUID]int64, error)
}
