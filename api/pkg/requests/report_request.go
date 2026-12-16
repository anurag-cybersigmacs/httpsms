package requests

import (
	"strings"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/google/uuid"
)

// ReportIndex is the payload for loading a report
type ReportIndex struct {
	request
	// Days is the number of days in the report, between 1 and 90. The default is 30.
	Days string `json:"days" query:"days" example:"30" validate:"optional"`

	// ProjectID limits the report to one project
	ProjectID string `json:"project_id" query:"project_id" example:"32343a19-da5e-4b1b-a767-3298a73703cb" validate:"optional"`

	// Owner limits the report to one phone number
	Owner string `json:"owner" query:"owner" example:"+18005550199" validate:"optional"`
}

// Sanitize sets defaults to ReportIndex
func (input *ReportIndex) Sanitize() ReportIndex {
	input.Days = strings.TrimSpace(input.Days)
	if input.Days == "" {
		input.Days = "30"
	}
	input.ProjectID = strings.TrimSpace(input.ProjectID)
	if strings.TrimSpace(input.Owner) != "" {
		input.Owner = input.sanitizeAddress(input.Owner)
	}
	return *input
}

// ToReportParams converts ReportIndex to services.ReportParams
func (input *ReportIndex) ToReportParams(user entities.AuthContext) *services.ReportParams {
	params := &services.ReportParams{UserID: user.ID, Days: input.getInt(input.Days)}
	if id, err := uuid.Parse(input.ProjectID); err == nil {
		params.ProjectID = &id
	}
	if user.ProjectID != nil {
		params.ProjectID = user.ProjectID
	}
	if input.Owner != "" {
		owner := input.Owner
		params.Owner = &owner
	}
	return params
}
