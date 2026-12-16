package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
	"github.com/lib/pq"
	ttlCache "github.com/patrickmn/go-cache"
)

const (
	// ErrCodeProjectDisabled is returned when the API key of a project has been disabled
	ErrCodeProjectDisabled = stacktrace.ErrorCode(2001)

	// ErrCodeProjectIPNotAllowed is returned when the API key of a project is used from an IP address which is not allowed
	ErrCodeProjectIPNotAllowed = stacktrace.ErrorCode(2002)

	// ErrCodeProjectRateLimited is returned when a project has queued too many messages in the last minute
	ErrCodeProjectRateLimited = stacktrace.ErrorCode(2003)

	// ErrCodeProjectDailyLimit is returned when a project has queued too many messages today
	ErrCodeProjectDailyLimit = stacktrace.ErrorCode(2004)

	projectCacheTTL          = 30 * time.Second
	projectLastUsedInterval  = time.Minute
	projectAPIKeyRandomBytes = 48
)

// ProjectAuthResult is the project and the auth context of a request authenticated with a project API key
type ProjectAuthResult struct {
	Project *entities.Project
	Auth    entities.AuthContext
}

// ProjectLimitError is returned when a project has reached one of its limits
type ProjectLimitError struct {
	Message    string
	RetryAfter time.Duration
}

// ProjectWithUsage is a project together with the number of messages it has queued today
type ProjectWithUsage struct {
	entities.Project
	MessagesToday int64 `json:"messages_today" example:"25"`
}

// ProjectService manages entities.Project and the API keys of projects
type ProjectService struct {
	service
	logger          telemetry.Logger
	tracer          telemetry.Tracer
	repository      repositories.ProjectRepository
	userRepository  repositories.UserRepository
	statsRepository repositories.MessageStatsRepository
	cache           *ttlCache.Cache
	lastUsed        sync.Map
}

// NewProjectService creates a new ProjectService
func NewProjectService(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	repository repositories.ProjectRepository,
	userRepository repositories.UserRepository,
	statsRepository repositories.MessageStatsRepository,
) (s *ProjectService) {
	return &ProjectService{
		logger:          logger.WithService(fmt.Sprintf("%T", s)),
		tracer:          tracer,
		repository:      repository,
		userRepository:  userRepository,
		statsRepository: statsRepository,
		cache:           ttlCache.New(projectCacheTTL, 2*projectCacheTTL),
	}
}

// ProjectStoreParams are parameters for creating or updating an entities.Project
type ProjectStoreParams struct {
	UserID             entities.UserID
	Name               string
	Scope              entities.ProjectScope
	AllowedIPs         []string
	PhoneNumbers       []string
	RateLimitPerMinute uint
	DailyLimit         uint
	IsActive           *bool
}

// Create a new entities.Project with a new API key
func (service *ProjectService) Create(ctx context.Context, params *ProjectStoreParams) (*entities.ProjectWithAPIKey, error) {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	apiKey, keyHash, err := service.generateAPIKey()
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot generate an API key for a new project"))
	}

	project := &entities.Project{
		ID:                 uuid.New(),
		UserID:             params.UserID,
		Name:               params.Name,
		KeyHash:            keyHash,
		KeyPrefix:          service.keyPrefix(apiKey),
		Scope:              params.Scope,
		AllowedIPs:         pq.StringArray(params.AllowedIPs),
		PhoneNumbers:       pq.StringArray(params.PhoneNumbers),
		RateLimitPerMinute: params.RateLimitPerMinute,
		DailyLimit:         params.DailyLimit,
		IsActive:           true,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}

	if err = service.repository.Store(ctx, project); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store project for user [%s]", params.UserID))
	}

	ctxLogger.Info(fmt.Sprintf("created project [%s] for user [%s]", project.ID, project.UserID))
	return &entities.ProjectWithAPIKey{Project: *project, APIKey: apiKey}, nil
}

// Index returns the projects of a user with the number of messages each project has queued today
func (service *ProjectService) Index(ctx context.Context, userID entities.UserID) ([]*ProjectWithUsage, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	projects, err := service.repository.Index(ctx, userID)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load projects for user [%s]", userID))
	}

	counts, err := service.statsRepository.CountProjectMessagesByProject(ctx, userID, service.startOfDay(ctx, userID))
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the messages of the projects of user [%s]", userID))
	}

	result := make([]*ProjectWithUsage, 0, len(projects))
	for _, project := range projects {
		result = append(result, &ProjectWithUsage{Project: *project, MessagesToday: counts[project.ID]})
	}
	return result, nil
}

// Load an entities.Project with its usage today
func (service *ProjectService) Load(ctx context.Context, userID entities.UserID, projectID uuid.UUID) (*ProjectWithUsage, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	project, err := service.repository.Load(ctx, userID, projectID)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load project [%s] for user [%s]", projectID, userID))
	}

	count, err := service.statsRepository.CountProjectMessagesSince(ctx, project.ID, service.startOfDay(ctx, userID))
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the messages of project [%s]", projectID))
	}

	return &ProjectWithUsage{Project: *project, MessagesToday: count}, nil
}

// Update an entities.Project
func (service *ProjectService) Update(ctx context.Context, projectID uuid.UUID, params *ProjectStoreParams) (*entities.Project, error) {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	project, err := service.repository.Load(ctx, params.UserID, projectID)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load project [%s] for user [%s]", projectID, params.UserID))
	}

	project.Name = params.Name
	project.Scope = params.Scope
	project.AllowedIPs = pq.StringArray(params.AllowedIPs)
	project.PhoneNumbers = pq.StringArray(params.PhoneNumbers)
	project.RateLimitPerMinute = params.RateLimitPerMinute
	project.DailyLimit = params.DailyLimit
	if params.IsActive != nil {
		project.IsActive = *params.IsActive
	}
	project.UpdatedAt = time.Now().UTC()

	if err = service.repository.Update(ctx, project); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update project [%s]", projectID))
	}

	service.cache.Delete(project.KeyHash)
	ctxLogger.Info(fmt.Sprintf("updated project [%s] for user [%s]", project.ID, project.UserID))
	return project, nil
}

// RotateKey replaces the API key of a project. The old API key stops working immediately.
func (service *ProjectService) RotateKey(ctx context.Context, userID entities.UserID, projectID uuid.UUID) (*entities.ProjectWithAPIKey, error) {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	project, err := service.repository.Load(ctx, userID, projectID)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load project [%s] for user [%s]", projectID, userID))
	}

	apiKey, keyHash, err := service.generateAPIKey()
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot generate an API key for project [%s]", projectID))
	}

	oldHash := project.KeyHash
	project.KeyHash = keyHash
	project.KeyPrefix = service.keyPrefix(apiKey)
	project.UpdatedAt = time.Now().UTC()

	if err = service.repository.Update(ctx, project); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update the API key of project [%s]", projectID))
	}

	service.cache.Delete(oldHash)
	ctxLogger.Info(fmt.Sprintf("rotated the API key of project [%s] for user [%s]", project.ID, project.UserID))
	return &entities.ProjectWithAPIKey{Project: *project, APIKey: apiKey}, nil
}

// Delete an entities.Project. Its API key stops working immediately.
func (service *ProjectService) Delete(ctx context.Context, userID entities.UserID, projectID uuid.UUID) error {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	project, err := service.repository.Load(ctx, userID, projectID)
	if err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load project [%s] for user [%s]", projectID, userID))
	}

	if err = service.repository.Delete(ctx, userID, projectID); err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete project [%s]", projectID))
	}

	service.cache.Delete(project.KeyHash)
	ctxLogger.Info(fmt.Sprintf("deleted project [%s] for user [%s]", project.ID, project.UserID))
	return nil
}

// DeleteAllForUser deletes all the projects of a user
func (service *ProjectService) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	if err := service.repository.DeleteAllForUser(ctx, userID); err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete the projects of user [%s]", userID))
	}
	service.cache.Flush()
	return nil
}

type cachedProject struct {
	project *entities.Project
	email   string
}

// Authenticate loads the project of an API key and checks that the key can be used from an IP address
func (service *ProjectService) Authenticate(ctx context.Context, apiKey string, ip string) (*ProjectAuthResult, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	keyHash := service.hashAPIKey(apiKey)

	var cached *cachedProject
	if value, found := service.cache.Get(keyHash); found {
		cached = value.(*cachedProject)
	}

	if cached == nil {
		project, err := service.repository.LoadByKeyHash(ctx, keyHash)
		if err != nil {
			return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load project by API key"))
		}

		user, err := service.userRepository.Load(ctx, project.UserID)
		if err != nil {
			return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load user [%s] of project [%s]", project.UserID, project.ID))
		}

		cached = &cachedProject{project: project, email: user.Email}
		service.cache.SetDefault(keyHash, cached)
	}

	project := cached.project
	if !project.IsActive {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.NewErrorWithCodef(ErrCodeProjectDisabled, "the API key of project [%s] is disabled", project.ID))
	}

	if !project.IsIPAllowed(ip) {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.NewErrorWithCodef(ErrCodeProjectIPNotAllowed, "the API key of project [%s] cannot be used from IP address [%s]", project.ID, ip))
	}

	service.markUsed(project, ip)

	projectID := project.ID
	return &ProjectAuthResult{
		Project: project,
		Auth: entities.AuthContext{
			ID:           project.UserID,
			Email:        cached.email,
			ProjectID:    &projectID,
			ProjectScope: project.Scope,
		},
	}, nil
}

// LoadForAuth loads the project of an authenticated request without counting its usage
func (service *ProjectService) LoadForAuth(ctx context.Context, auth entities.AuthContext) (*entities.Project, error) {
	if auth.ProjectID == nil {
		return nil, nil
	}
	return service.repository.Load(ctx, auth.ID, *auth.ProjectID)
}

// CheckLimits checks that a project can queue a number of messages without going over its limits
func (service *ProjectService) CheckLimits(ctx context.Context, project *entities.Project, count int) (*ProjectLimitError, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	if project == nil {
		return nil, nil
	}

	now := time.Now().UTC()
	if project.RateLimitPerMinute > 0 {
		if count > int(project.RateLimitPerMinute) {
			return &ProjectLimitError{
				Message:    fmt.Sprintf("this request has %d messages but the project can only send %d messages per minute", count, project.RateLimitPerMinute),
				RetryAfter: time.Minute,
			}, nil
		}

		sent, err := service.statsRepository.CountProjectMessagesSince(ctx, project.ID, now.Add(-time.Minute))
		if err != nil {
			return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the messages of project [%s] in the last minute", project.ID))
		}
		if sent+int64(count) > int64(project.RateLimitPerMinute) {
			return &ProjectLimitError{
				Message:    fmt.Sprintf("the project can send %d messages per minute and %d have been sent in the last minute", project.RateLimitPerMinute, sent),
				RetryAfter: time.Minute,
			}, nil
		}
	}

	if project.DailyLimit > 0 {
		startOfDay := service.startOfDay(ctx, project.UserID)
		sent, err := service.statsRepository.CountProjectMessagesSince(ctx, project.ID, startOfDay)
		if err != nil {
			return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the messages of project [%s] today", project.ID))
		}
		if sent+int64(count) > int64(project.DailyLimit) {
			return &ProjectLimitError{
				Message:    fmt.Sprintf("the project can send %d messages per day and %d have been sent today", project.DailyLimit, sent),
				RetryAfter: startOfDay.Add(24 * time.Hour).Sub(now),
			}, nil
		}
	}

	return nil, nil
}

func (service *ProjectService) markUsed(project *entities.Project, ip string) {
	now := time.Now().UTC()
	if value, ok := service.lastUsed.Load(project.ID); ok && now.Sub(value.(time.Time)) < projectLastUsedInterval {
		return
	}
	service.lastUsed.Store(project.ID, now)

	go func(projectID uuid.UUID) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := service.repository.UpdateLastUsed(ctx, projectID, now, ip); err != nil {
			service.logger.Error(stacktrace.Propagatef(err, "cannot store the last used time of project [%s]", projectID))
		}
	}(project.ID)
}

// startOfDay returns the start of the current day in the timezone of the user
func (service *ProjectService) startOfDay(ctx context.Context, userID entities.UserID) time.Time {
	return startOfDayInTimezone(time.Now(), userTimezone(ctx, service.userRepository, userID))
}

func (service *ProjectService) generateAPIKey() (string, string, error) {
	b := make([]byte, projectAPIKeyRandomBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", stacktrace.Propagatef(err, "cannot generate [%d] random bytes", projectAPIKeyRandomBytes)
	}
	apiKey := entities.ProjectAPIKeyPrefix + base64.RawURLEncoding.EncodeToString(b)
	return apiKey, service.hashAPIKey(apiKey), nil
}

func (service *ProjectService) hashAPIKey(apiKey string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(apiKey)))
	return hex.EncodeToString(sum[:])
}

func (service *ProjectService) keyPrefix(apiKey string) string {
	if len(apiKey) <= 11 {
		return apiKey
	}
	return apiKey[:11]
}

var timezoneCache = ttlCache.New(10*time.Minute, 20*time.Minute)

// userTimezone returns the timezone of a user, or UTC when it cannot be loaded
func userTimezone(ctx context.Context, userRepository repositories.UserRepository, userID entities.UserID) *time.Location {
	if value, found := timezoneCache.Get(userID.String()); found {
		return value.(*time.Location)
	}

	location := time.UTC
	if userRepository != nil {
		if user, err := userRepository.Load(ctx, userID); err == nil && user.Timezone != "" {
			if loaded, err := time.LoadLocation(user.Timezone); err == nil {
				location = loaded
			}
		}
	}

	timezoneCache.SetDefault(userID.String(), location)
	return location
}

// startOfDayInTimezone returns midnight of the day of a time in a timezone
func startOfDayInTimezone(now time.Time, location *time.Location) time.Time {
	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location).UTC()
}
