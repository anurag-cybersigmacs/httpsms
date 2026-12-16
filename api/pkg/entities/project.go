package entities

import (
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// ProjectScope determines which endpoints a project API key can call
type ProjectScope string

const (
	// ProjectScopeSend allows a project to send messages, send and verify OTP codes and read its own messages
	ProjectScopeSend = ProjectScope("send")

	// ProjectScopeFull allows a project to call every endpoint except the account and project management endpoints
	ProjectScopeFull = ProjectScope("full")
)

// ProjectAPIKeyPrefix is the prefix of every project API key
const ProjectAPIKeyPrefix = "sk_"

// Project is an application (for example a website, CRM or backend service) which sends SMS messages with its own API key
type Project struct {
	ID     uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	UserID UserID    `json:"user_id" gorm:"index:idx_projects__user_id" example:"WB7DRDWrJZRGbYrv2CKGkqbzvqdC"`
	Name   string    `json:"name" example:"Online store"`

	// KeyHash is the SHA-256 hash of the API key. The API key itself is never stored.
	KeyHash string `json:"-" gorm:"uniqueIndex:idx_projects__key_hash;NOT NULL" swaggerignore:"true"`

	// KeyPrefix is the start of the API key, used to recognise the key without exposing it
	KeyPrefix string `json:"key_prefix" example:"sk_AbCdEf12"`

	// Scope determines which endpoints the API key can call: send or full
	Scope ProjectScope `json:"scope" example:"send"`

	// AllowedIPs is a list of IP addresses or CIDR ranges which can use the API key. An empty list allows every IP address.
	AllowedIPs pq.StringArray `json:"allowed_ips" gorm:"type:text[]" swaggertype:"array,string" example:"203.0.113.10,10.0.0.0/24"`

	// PhoneNumbers is the pool of phones the project sends from. An empty list allows every phone on the account.
	PhoneNumbers pq.StringArray `json:"phone_numbers" gorm:"type:text[]" swaggertype:"array,string" example:"+18005550199,+18005550100"`

	// RateLimitPerMinute is the maximum number of messages the project can queue in one minute. 0 means no limit.
	RateLimitPerMinute uint `json:"rate_limit_per_minute" example:"60"`

	// DailyLimit is the maximum number of messages the project can queue in one day. 0 means no limit.
	DailyLimit uint `json:"daily_limit" example:"1000"`

	// IsActive is false when the API key has been disabled
	IsActive bool `json:"is_active" example:"true"`

	LastUsedAt *time.Time `json:"last_used_at" example:"2022-06-05T14:26:02.302718+03:00" validate:"optional"`
	LastUsedIP *string    `json:"last_used_ip" example:"203.0.113.10" validate:"optional"`
	CreatedAt  time.Time  `json:"created_at" example:"2022-06-05T14:26:02.302718+03:00"`
	UpdatedAt  time.Time  `json:"updated_at" example:"2022-06-05T14:26:10.303278+03:00"`
}

// ProjectWithAPIKey is returned once, when a project is created or its API key is rotated
type ProjectWithAPIKey struct {
	Project
	// APIKey is only returned once. Store it in a safe place.
	APIKey string `json:"api_key" example:"sk_AbCdEf12xxxxxxxxxxxxxxxxxxxxxxxxxxxx"`
}

// IsIPAllowed checks if an IP address can use the API key of the project
func (project *Project) IsIPAllowed(ip string) bool {
	if len(project.AllowedIPs) == 0 {
		return true
	}

	address := net.ParseIP(strings.TrimSpace(ip))
	if address == nil {
		return false
	}

	for _, allowed := range project.AllowedIPs {
		allowed = strings.TrimSpace(allowed)
		if strings.Contains(allowed, "/") {
			if _, network, err := net.ParseCIDR(allowed); err == nil && network.Contains(address) {
				return true
			}
			continue
		}
		if allowedIP := net.ParseIP(allowed); allowedIP != nil && allowedIP.Equal(address) {
			return true
		}
	}
	return false
}

// CanSendFrom checks if the project can send messages from a phone number
func (project *Project) CanSendFrom(phoneNumber string) bool {
	if len(project.PhoneNumbers) == 0 {
		return true
	}
	for _, number := range project.PhoneNumbers {
		if number == phoneNumber {
			return true
		}
	}
	return false
}
