package requests

import (
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
)

// ProjectStore is the payload for creating a new entities.Project
type ProjectStore struct {
	request
	Name string `json:"name" example:"Online store"`

	// Scope is send (default) or full. A send key can only send messages and OTP codes and read its own messages.
	Scope string `json:"scope" example:"send" validate:"optional"`

	// AllowedIPs are the IP addresses or CIDR ranges which can use the API key. Leave empty to allow every IP address.
	AllowedIPs []string `json:"allowed_ips" example:"203.0.113.10,10.0.0.0/24" validate:"optional"`

	// PhoneNumbers are the phones the project can send from. Leave empty to allow every phone on the account.
	PhoneNumbers []string `json:"phone_numbers" example:"+18005550199" validate:"optional"`

	// RateLimitPerMinute is the maximum number of messages per minute. 0 means no limit.
	RateLimitPerMinute uint `json:"rate_limit_per_minute" example:"60" validate:"optional"`

	// DailyLimit is the maximum number of messages per day. 0 means no limit.
	DailyLimit uint `json:"daily_limit" example:"1000" validate:"optional"`
}

// Sanitize sets defaults to ProjectStore
func (input *ProjectStore) Sanitize() ProjectStore {
	input.Name = strings.TrimSpace(input.Name)
	input.Scope = strings.ToLower(strings.TrimSpace(input.Scope))
	if input.Scope == "" {
		input.Scope = string(entities.ProjectScopeSend)
	}
	input.AllowedIPs = sanitizeUniqueStrings(input.AllowedIPs, strings.TrimSpace)
	input.PhoneNumbers = sanitizeUniqueStrings(input.PhoneNumbers, input.sanitizeAddress)
	if input.AllowedIPs == nil {
		input.AllowedIPs = []string{}
	}
	if input.PhoneNumbers == nil {
		input.PhoneNumbers = []string{}
	}
	return *input
}

// ToStoreParams converts ProjectStore to services.ProjectStoreParams
func (input *ProjectStore) ToStoreParams(user entities.AuthContext) *services.ProjectStoreParams {
	return &services.ProjectStoreParams{
		UserID:             user.ID,
		Name:               input.Name,
		Scope:              entities.ProjectScope(input.Scope),
		AllowedIPs:         input.AllowedIPs,
		PhoneNumbers:       input.PhoneNumbers,
		RateLimitPerMinute: input.RateLimitPerMinute,
		DailyLimit:         input.DailyLimit,
	}
}

// ProjectUpdate is the payload for updating an entities.Project
type ProjectUpdate struct {
	ProjectStore
	// IsActive disables (false) or enables (true) the API key of the project
	IsActive *bool `json:"is_active" example:"true" validate:"optional"`
}

// Sanitize sets defaults to ProjectUpdate
func (input *ProjectUpdate) Sanitize() ProjectUpdate {
	input.ProjectStore.Sanitize()
	return *input
}

// ToUpdateParams converts ProjectUpdate to services.ProjectStoreParams
func (input *ProjectUpdate) ToUpdateParams(user entities.AuthContext) *services.ProjectStoreParams {
	params := input.ToStoreParams(user)
	params.IsActive = input.IsActive
	return params
}
