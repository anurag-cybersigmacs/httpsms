package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
)

const (
	// OTPDefaultContent is the message which is sent when the request has no content or template
	OTPDefaultContent = "Your verification code is {{code}}. It expires in {{minutes}} minutes. Do not share this code with anyone."

	// OTPDefaultLength is the default number of digits of a code
	OTPDefaultLength = 6

	// OTPDefaultExpiry is the default time a code can be verified
	OTPDefaultExpiry = 5 * time.Minute

	// OTPDefaultMaxAttempts is the default number of wrong codes after which a code is blocked
	OTPDefaultMaxAttempts = 5

	// OTPResendCooldown is the time to wait before another code can be sent to the same phone number
	OTPResendCooldown = 60 * time.Second

	// OTPMaxPerHour is the maximum number of codes which can be sent to the same phone number in one hour
	OTPMaxPerHour = 5
)

// OTPLimitError is returned when a code cannot be sent yet because of the resend limits
type OTPLimitError struct {
	Message    string
	RetryAfter time.Duration
}

// OTPService sends and verifies one-time passwords
type OTPService struct {
	service
	logger         telemetry.Logger
	tracer         telemetry.Tracer
	repository     repositories.OTPCodeRepository
	messageService *MessageService
}

// NewOTPService creates a new OTPService
func NewOTPService(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	repository repositories.OTPCodeRepository,
	messageService *MessageService,
) (s *OTPService) {
	return &OTPService{
		logger:         logger.WithService(fmt.Sprintf("%T", s)),
		tracer:         tracer,
		repository:     repository,
		messageService: messageService,
	}
}

// CheckResendLimits checks that a new code can be sent to a phone number
func (service *OTPService) CheckResendLimits(ctx context.Context, userID entities.UserID, contact string) (*OTPLimitError, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	now := time.Now().UTC()
	count, latest, err := service.repository.CountSince(ctx, userID, contact, now.Add(-time.Hour))
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot count the codes sent to a phone number for user [%s]", userID))
	}

	if latest != nil && now.Sub(*latest) < OTPResendCooldown {
		wait := OTPResendCooldown - now.Sub(*latest)
		return &OTPLimitError{
			Message:    fmt.Sprintf("a code was sent to this phone number less than %d seconds ago. Wait %d seconds before sending another code", int(OTPResendCooldown.Seconds()), int(wait.Seconds())+1),
			RetryAfter: wait,
		}, nil
	}

	if count >= OTPMaxPerHour {
		return &OTPLimitError{
			Message:    fmt.Sprintf("%d codes have been sent to this phone number in the last hour. Try again later", count),
			RetryAfter: 15 * time.Minute,
		}, nil
	}

	return nil, nil
}

// OTPSendParams are parameters for sending a one-time password
type OTPSendParams struct {
	Message     MessageSendParams
	Length      int
	ExpiresIn   time.Duration
	MaxAttempts uint
}

// Send a new one-time password. Older pending codes sent to the same phone number stop working.
func (service *OTPService) Send(ctx context.Context, params *OTPSendParams) (*entities.OTPCode, *entities.Message, error) {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	code, err := service.generateCode(params.Length)
	if err != nil {
		return nil, nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot generate a code"))
	}

	content := service.render(params.Message.Content, code, params.ExpiresIn)

	if err = service.repository.ExpirePending(ctx, params.Message.UserID, params.Message.ProjectID, params.Message.Contact); err != nil {
		return nil, nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot expire the old codes for user [%s]", params.Message.UserID))
	}

	sendParams := params.Message
	sendParams.Content = content
	message, err := service.messageService.SendMessage(ctx, sendParams)
	if err != nil {
		return nil, nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot send the code to user [%s]", params.Message.UserID))
	}

	otp := &entities.OTPCode{
		ID:          uuid.New(),
		UserID:      params.Message.UserID,
		ProjectID:   params.Message.ProjectID,
		Contact:     params.Message.Contact,
		MessageID:   message.ID,
		Status:      entities.OTPStatusPending,
		MaxAttempts: params.MaxAttempts,
		ExpiresAt:   time.Now().UTC().Add(params.ExpiresIn),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	otp.CodeHash = service.hash(otp.ID, code)

	if err = service.repository.Store(ctx, otp); err != nil {
		return nil, nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store the code for message [%s]", message.ID))
	}

	ctxLogger.Info(fmt.Sprintf("sent OTP [%s] with message [%s] for user [%s]", otp.ID, message.ID, otp.UserID))

	// The code is only sent to the phone number. It is hidden in the message which is returned.
	masked := *message
	masked.Content = service.render(params.Message.Content, strings.Repeat("*", len(code)), params.ExpiresIn)
	return otp, &masked, nil
}

func (service *OTPService) render(content string, code string, expiresIn time.Duration) string {
	rendered, _ := entities.RenderTemplate(content, map[string]string{
		"code":    code,
		"minutes": strconv.Itoa(int((expiresIn + time.Minute - 1) / time.Minute)),
		"seconds": strconv.Itoa(int(expiresIn.Seconds())),
	})
	return rendered
}

// OTPVerifyParams are parameters for verifying a one-time password
type OTPVerifyParams struct {
	UserID    entities.UserID
	ProjectID *uuid.UUID
	Contact   string
	OTPID     *uuid.UUID
	Code      string
}

// OTPVerifyResult is the result of verifying a one-time password
type OTPVerifyResult struct {
	ID           uuid.UUID          `json:"id" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	Verified     bool               `json:"verified" example:"true"`
	Status       entities.OTPStatus `json:"status" example:"verified"`
	AttemptsLeft uint               `json:"attempts_left" example:"4"`
	ExpiresAt    time.Time          `json:"expires_at" example:"2022-06-05T14:31:02.302718+03:00"`
	Message      string             `json:"message" example:"The code is correct"`
}

// Verify checks a one-time password. It returns an error with repositories.ErrCodeNotFound when there is no code to verify.
func (service *OTPService) Verify(ctx context.Context, params *OTPVerifyParams) (*OTPVerifyResult, error) {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	var otp *entities.OTPCode
	var err error
	if params.OTPID != nil {
		otp, err = service.repository.Load(ctx, params.UserID, *params.OTPID)
		if err == nil && params.ProjectID != nil && !sameProject(otp.ProjectID, params.ProjectID) {
			err = stacktrace.NewErrorWithCodef(repositories.ErrCodeNotFound, "OTP code [%s] belongs to another project", otp.ID)
		}
		if err == nil && params.Contact != "" && otp.Contact != params.Contact {
			err = stacktrace.NewErrorWithCodef(repositories.ErrCodeNotFound, "OTP code [%s] was sent to another phone number", otp.ID)
		}
	} else {
		otp, err = service.repository.LastPending(ctx, params.UserID, params.ProjectID, params.Contact)
	}
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCodef(err, stacktrace.GetCode(err), "cannot load the code to verify for user [%s]", params.UserID))
	}

	now := time.Now().UTC()
	result := &OTPVerifyResult{ID: otp.ID, Status: otp.Status, AttemptsLeft: otp.AttemptsLeft(), ExpiresAt: otp.ExpiresAt}

	switch otp.Status {
	case entities.OTPStatusVerified:
		result.Message = "This code has already been used. Send a new code"
		return result, nil
	case entities.OTPStatusBlocked:
		result.Message = "Too many wrong codes were entered. Send a new code"
		return result, nil
	case entities.OTPStatusExpired:
		result.Message = "This code has expired. Send a new code"
		return result, nil
	}

	if otp.IsExpired(now) {
		otp.Status = entities.OTPStatusExpired
		otp.UpdatedAt = now
		if err = service.repository.Update(ctx, otp); err != nil {
			return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot expire code [%s]", otp.ID))
		}
		result.Status = otp.Status
		result.Message = "This code has expired. Send a new code"
		return result, nil
	}

	if subtle.ConstantTimeCompare([]byte(service.hash(otp.ID, strings.TrimSpace(params.Code))), []byte(otp.CodeHash)) != 1 {
		updated, err := service.repository.IncrementAttempts(ctx, otp)
		if err != nil {
			return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot add a wrong attempt to code [%s]", otp.ID))
		}
		if updated != nil && updated.ID != uuid.Nil {
			otp = updated
		}
		result.Status = otp.Status
		result.AttemptsLeft = otp.AttemptsLeft()
		result.Message = fmt.Sprintf("The code is wrong. %d attempts left", result.AttemptsLeft)
		if otp.Status == entities.OTPStatusBlocked {
			result.Message = "The code is wrong. Too many wrong codes were entered. Send a new code"
		}
		ctxLogger.Info(fmt.Sprintf("wrong code for OTP [%s] with [%d] attempts left", otp.ID, result.AttemptsLeft))
		return result, nil
	}

	otp.Status = entities.OTPStatusVerified
	otp.VerifiedAt = &now
	otp.UpdatedAt = now
	if err = service.repository.Update(ctx, otp); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot verify code [%s]", otp.ID))
	}

	result.Verified = true
	result.Status = otp.Status
	result.Message = "The code is correct"
	ctxLogger.Info(fmt.Sprintf("verified OTP [%s] for user [%s]", otp.ID, otp.UserID))
	return result, nil
}

// DeleteAllForUser deletes all the codes of a user
func (service *OTPService) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	return service.repository.DeleteAllForUser(ctx, userID)
}

func (service *OTPService) generateCode(length int) (string, error) {
	if length <= 0 {
		length = OTPDefaultLength
	}
	var builder strings.Builder
	for i := 0; i < length; i++ {
		digit, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", stacktrace.Propagatef(err, "cannot generate a random digit")
		}
		builder.WriteString(digit.String())
	}
	return builder.String(), nil
}

func (service *OTPService) hash(id uuid.UUID, code string) string {
	sum := sha256.Sum256([]byte(id.String() + ":" + code))
	return hex.EncodeToString(sum[:])
}

func sameProject(a *uuid.UUID, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
