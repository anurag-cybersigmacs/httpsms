package entities

import "github.com/google/uuid"

// AuthContext is the user gotten from an auth request
type AuthContext struct {
	ID            UserID     `json:"id"`
	PhoneAPIKeyID *uuid.UUID `json:"phone_api_key_id"`
	PhoneNumbers  []string   `json:"phone_numbers"`
	Email         string     `json:"email"`

	// ProjectID is set when the request is authenticated with a project API key
	ProjectID *uuid.UUID `json:"project_id"`

	// ProjectScope is the scope of the project API key
	ProjectScope ProjectScope `json:"project_scope"`
}

// IsProject checks if the request is authenticated with a project API key
func (user AuthContext) IsProject() bool {
	return user.ProjectID != nil
}

// IsNoop checks if a user is empty
func (user AuthContext) IsNoop() bool {
	return user.ID == "" || user.Email == ""
}
