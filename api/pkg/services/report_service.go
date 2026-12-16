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
	"github.com/google/uuid"
)

// ReportCounts is the number of messages per status
type ReportCounts struct {
	Total     int64 `json:"total" example:"120"`
	Queued    int64 `json:"queued" example:"3"`
	Sent      int64 `json:"sent" example:"20"`
	Delivered int64 `json:"delivered" example:"90"`
	Failed    int64 `json:"failed" example:"5"`
	Expired   int64 `json:"expired" example:"2"`
	Received  int64 `json:"received" example:"14"`
}

func (counts *ReportCounts) add(row repositories.MessageStatsRow) {
	if row.Type != entities.MessageTypeMobileTerminated {
		if row.Type == entities.MessageTypeMobileOriginated {
			counts.Received += row.Count
		}
		return
	}

	counts.Total += row.Count
	switch row.Status {
	case entities.MessageStatusSent:
		counts.Sent += row.Count
	case entities.MessageStatusDelivered:
		counts.Delivered += row.Count
	case entities.MessageStatusFailed:
		counts.Failed += row.Count
	case entities.MessageStatusExpired:
		counts.Expired += row.Count
	default:
		counts.Queued += row.Count
	}
}

// ReportDay is the number of messages on a day
type ReportDay struct {
	Date string `json:"date" example:"2024-01-31"`
	ReportCounts
}

// ReportProject is the number of messages sent by a project
type ReportProject struct {
	ProjectID *uuid.UUID `json:"project_id" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	Name      string     `json:"name" example:"Online store"`
	ReportCounts
}

// ReportPhone is the number of messages sent by a phone
type ReportPhone struct {
	PhoneNumber string `json:"phone_number" example:"+18005550199"`
	DailyLimit  uint   `json:"daily_limit" example:"100"`
	SentToday   int64  `json:"sent_today" example:"12"`
	Online      bool   `json:"online" example:"true"`
	ReportCounts
}

// Report summarises the messages of a user between two dates
type Report struct {
	From     time.Time       `json:"from" example:"2024-01-01T00:00:00Z"`
	To       time.Time       `json:"to" example:"2024-01-31T00:00:00Z"`
	Timezone string          `json:"timezone" example:"Asia/Dubai"`
	Summary  ReportCounts    `json:"summary"`
	Days     []ReportDay     `json:"days"`
	Projects []ReportProject `json:"projects"`
	Phones   []ReportPhone   `json:"phones"`
}

// ReportService builds reports of the messages of a user
type ReportService struct {
	logger            telemetry.Logger
	tracer            telemetry.Tracer
	statsRepository   repositories.MessageStatsRepository
	projectRepository repositories.ProjectRepository
	userRepository    repositories.UserRepository
	router            *PhoneRouter
}

// NewReportService creates a new ReportService
func NewReportService(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	statsRepository repositories.MessageStatsRepository,
	projectRepository repositories.ProjectRepository,
	userRepository repositories.UserRepository,
	router *PhoneRouter,
) (s *ReportService) {
	return &ReportService{
		logger:            logger.WithService(fmt.Sprintf("%T", s)),
		tracer:            tracer,
		statsRepository:   statsRepository,
		projectRepository: projectRepository,
		userRepository:    userRepository,
		router:            router,
	}
}

// ReportParams are parameters for building a report
type ReportParams struct {
	UserID    entities.UserID
	Days      int
	ProjectID *uuid.UUID
	Owner     *string
}

// Build a report of the messages of the last days
func (service *ReportService) Build(ctx context.Context, params *ReportParams) (*Report, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	location := userTimezone(ctx, service.userRepository, params.UserID)
	to := startOfDayInTimezone(time.Now(), location).Add(24 * time.Hour)
	from := to.AddDate(0, 0, -params.Days)

	filter := repositories.MessageStatsFilter{
		UserID:    params.UserID,
		Types:     []entities.MessageType{entities.MessageTypeMobileTerminated, entities.MessageTypeMobileOriginated},
		From:      from,
		To:        to,
		Timezone:  location.String(),
		ProjectID: params.ProjectID,
		Owner:     params.Owner,
	}

	report := &Report{From: from, To: to, Timezone: location.String(), Days: []ReportDay{}, Projects: []ReportProject{}, Phones: []ReportPhone{}}

	dayRows, err := service.statsRepository.Group(ctx, filter, repositories.MessageStatsGroupDay)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count messages by day for user [%s]", params.UserID))
	}

	days := map[string]*ReportDay{}
	for day := from; day.Before(to); day = day.Add(24 * time.Hour) {
		date := day.In(location).Format(time.DateOnly)
		days[date] = &ReportDay{Date: date}
	}
	for _, row := range dayRows {
		day, ok := days[row.Key]
		if !ok {
			day = &ReportDay{Date: row.Key}
			days[row.Key] = day
		}
		day.add(row)
		report.Summary.add(row)
	}
	for _, day := range days {
		report.Days = append(report.Days, *day)
	}
	sort.Slice(report.Days, func(i, j int) bool { return report.Days[i].Date < report.Days[j].Date })

	if err = service.addProjects(ctx, filter, report); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count messages by project for user [%s]", params.UserID))
	}

	if err = service.addPhones(ctx, filter, report); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count messages by phone for user [%s]", params.UserID))
	}

	return report, nil
}

func (service *ReportService) addProjects(ctx context.Context, filter repositories.MessageStatsFilter, report *Report) error {
	rows, err := service.statsRepository.Group(ctx, filter, repositories.MessageStatsGroupProject)
	if err != nil {
		return stacktrace.Propagatef(err, "cannot group messages by project")
	}

	projects, err := service.projectRepository.Index(ctx, filter.UserID)
	if err != nil {
		return stacktrace.Propagatef(err, "cannot load projects")
	}

	names := map[string]string{"": "Dashboard and account API key"}
	byKey := map[string]*ReportProject{}
	for _, project := range projects {
		names[project.ID.String()] = project.Name
		if filter.ProjectID == nil || *filter.ProjectID == project.ID {
			id := project.ID
			byKey[id.String()] = &ReportProject{ProjectID: &id, Name: project.Name}
		}
	}

	for _, row := range rows {
		if row.Type != entities.MessageTypeMobileTerminated {
			continue
		}
		item, ok := byKey[row.Key]
		if !ok {
			item = &ReportProject{Name: names[row.Key]}
			if row.Key != "" {
				if id, err := uuid.Parse(row.Key); err == nil {
					item.ProjectID = &id
				}
				if item.Name == "" {
					item.Name = "Deleted project"
				}
			}
			byKey[row.Key] = item
		}
		item.add(row)
	}

	for _, item := range byKey {
		report.Projects = append(report.Projects, *item)
	}
	sort.Slice(report.Projects, func(i, j int) bool {
		if report.Projects[i].Total == report.Projects[j].Total {
			return report.Projects[i].Name < report.Projects[j].Name
		}
		return report.Projects[i].Total > report.Projects[j].Total
	})
	return nil
}

func (service *ReportService) addPhones(ctx context.Context, filter repositories.MessageStatsFilter, report *Report) error {
	rows, err := service.statsRepository.Group(ctx, filter, repositories.MessageStatsGroupPhone)
	if err != nil {
		return stacktrace.Propagatef(err, "cannot group messages by phone")
	}

	byKey := map[string]*ReportPhone{}
	if service.router != nil {
		candidates, err := service.router.Candidates(ctx, filter.UserID, nil, nil)
		if err != nil {
			return stacktrace.Propagatef(err, "cannot load phones")
		}
		for _, candidate := range candidates {
			if filter.Owner != nil && *filter.Owner != candidate.PhoneNumber {
				continue
			}
			byKey[candidate.PhoneNumber] = &ReportPhone{
				PhoneNumber: candidate.PhoneNumber,
				DailyLimit:  candidate.DailyLimit,
				SentToday:   candidate.SentToday,
				Online:      candidate.Online,
			}
		}
	}

	for _, row := range rows {
		item, ok := byKey[row.Key]
		if !ok {
			item = &ReportPhone{PhoneNumber: row.Key}
			byKey[row.Key] = item
		}
		item.add(row)
	}

	for _, item := range byKey {
		report.Phones = append(report.Phones, *item)
	}
	sort.Slice(report.Phones, func(i, j int) bool {
		if report.Phones[i].Total == report.Phones[j].Total {
			return report.Phones[i].PhoneNumber < report.Phones[j].PhoneNumber
		}
		return report.Phones[i].Total > report.Phones[j].Total
	})
	return nil
}
