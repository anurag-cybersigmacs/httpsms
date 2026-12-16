package middlewares

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/gofiber/fiber/v3"
)

const (
	// HeaderIdempotencyKey is the header which makes a request safe to retry
	HeaderIdempotencyKey = "Idempotency-Key"

	// HeaderIdempotentReplayed is set to true when the response is the stored response of an earlier request
	HeaderIdempotentReplayed = "Idempotent-Replayed"

	idempotencyKeyTTL       = 24 * time.Hour
	idempotencyKeyMaxLength = 255
)

// Idempotency stores the response of a request with an Idempotency-Key header for 24 hours.
// A retried request with the same key returns the stored response instead of sending the messages again.
func Idempotency(logger telemetry.Logger, tracer telemetry.Tracer, repository repositories.IdempotencyKeyRepository) fiber.Handler {
	logger = logger.WithService("middlewares.Idempotency")

	return func(c fiber.Ctx) error {
		ctx, span, ctxLogger := tracer.StartFromFiberCtxWithLogger(c, logger, "middlewares.Idempotency")
		defer span.End()

		key := strings.TrimSpace(c.Get(HeaderIdempotencyKey))
		if key == "" {
			return c.Next()
		}

		if len(key) > idempotencyKeyMaxLength {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"status":  "error",
				"message": "The Idempotency-Key header must not be longer than 255 characters",
			})
		}

		authUser, ok := c.Locals(ContextKeyAuthUserID).(entities.AuthContext)
		if !ok || authUser.IsNoop() {
			return c.Next()
		}

		project := ""
		if authUser.ProjectID != nil {
			project = authUser.ProjectID.String()
		}

		record := &entities.IdempotencyKey{
			ID:          hash(authUser.ID.String() + "|" + project + "|" + c.Method() + " " + c.Path() + "|" + key),
			UserID:      authUser.ID,
			RequestHash: hash(string(c.Body())),
			ExpiresAt:   time.Now().UTC().Add(idempotencyKeyTTL),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}

		if rand.IntN(100) == 0 {
			go func() {
				cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				if err := repository.DeleteExpired(cleanupCtx); err != nil {
					logger.Error(stacktrace.Propagatef(err, "cannot delete expired idempotency keys"))
				}
			}()
		}

		reserved, existing, err := repository.Reserve(ctx, record)
		if err != nil {
			ctxLogger.Error(stacktrace.Propagatef(err, "cannot reserve idempotency key"))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "We ran into an internal error while handling the request.",
			})
		}

		if !reserved {
			if existing.RequestHash != record.RequestHash {
				return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
					"status":  "error",
					"message": "This Idempotency-Key was already used with a different request body. Use a new key for a new request",
				})
			}
			if !existing.Completed {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{
					"status":  "error",
					"message": "A request with this Idempotency-Key is still being processed. Retry in a few seconds",
				})
			}
			c.Set(HeaderIdempotentReplayed, "true")
			c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
			return c.Status(existing.StatusCode).Send(existing.ResponseBody)
		}

		handlerErr := c.Next()
		status := c.Response().StatusCode()

		// Only successful responses are stored. A failed request can be retried with the same key.
		if handlerErr != nil || status < 200 || status >= 300 {
			if err = repository.Release(context.WithoutCancel(ctx), record.ID); err != nil {
				ctxLogger.Error(stacktrace.Propagatef(err, "cannot release idempotency key"))
			}
			return handlerErr
		}

		record.StatusCode = status
		record.ResponseBody = append([]byte{}, c.Response().Body()...)
		if err = repository.Complete(context.WithoutCancel(ctx), record); err != nil {
			ctxLogger.Error(stacktrace.Propagatef(err, "cannot store the response of idempotency key"))
		}
		return nil
	}
}

func hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
