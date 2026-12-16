package responses

import (
	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
)

// ProjectResponse is the payload containing a services.ProjectWithUsage
type ProjectResponse struct {
	response
	Data *services.ProjectWithUsage `json:"data"`
}

// ProjectsResponse is the payload containing []services.ProjectWithUsage
type ProjectsResponse struct {
	response
	Data []*services.ProjectWithUsage `json:"data"`
}

// ProjectWithAPIKeyResponse is the payload containing an entities.ProjectWithAPIKey. The API key is only returned once.
type ProjectWithAPIKeyResponse struct {
	response
	Data *entities.ProjectWithAPIKey `json:"data"`
}

// CurrentProject is the project of a project API key with the phones it can send from
type CurrentProject struct {
	Project *services.ProjectWithUsage `json:"project"`
	Phones  []*services.PhoneCandidate `json:"phones"`
}

// CurrentProjectResponse is the payload containing a CurrentProject
type CurrentProjectResponse struct {
	response
	Data *CurrentProject `json:"data"`
}

// MessageTemplateResponse is the payload containing an entities.MessageTemplateWithVariables
type MessageTemplateResponse struct {
	response
	Data *entities.MessageTemplateWithVariables `json:"data"`
}

// MessageTemplatesResponse is the payload containing []entities.MessageTemplateWithVariables
type MessageTemplatesResponse struct {
	response
	Data []*entities.MessageTemplateWithVariables `json:"data"`
}

// OTPSent is the result of sending a one-time password
type OTPSent struct {
	ID        string            `json:"id" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	To        string            `json:"to" example:"+18005550100"`
	ExpiresAt string            `json:"expires_at" example:"2022-06-05T14:31:02.302718+03:00"`
	Message   *entities.Message `json:"message"`
}

// OTPSentResponse is the payload containing an OTPSent
type OTPSentResponse struct {
	response
	Data *OTPSent `json:"data"`
}

// OTPVerifyResponse is the payload containing a services.OTPVerifyResult
type OTPVerifyResponse struct {
	response
	Data *services.OTPVerifyResult `json:"data"`
}

// ReportResponse is the payload containing a services.Report
type ReportResponse struct {
	response
	Data *services.Report `json:"data"`
}
