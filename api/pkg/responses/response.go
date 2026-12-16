package responses

type response struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"Request handled successfully"`
}

// InternalServerError is the response with status code is 500
type InternalServerError struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"We ran into an internal error while handling the request."`
}

// NotFound is the response with status code is 404
type NotFound struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"cannot find message with ID [32343a19-da5e-4b1b-a767-3298a73703ca]"`
}

// BadRequest is the response with status code is 400
type BadRequest struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"The request isn't properly formed"`
	Data    string `json:"data" example:"The request body is not a valid JSON string"`
}

// UnprocessableEntity is the response with status code is 422
type UnprocessableEntity struct {
	Status  string              `json:"status" example:"error"`
	Message string              `json:"message" example:"validation errors while handling request"`
	Data    map[string][]string `json:"data"`
}

// Unauthorized is the response with status code is 403
type Unauthorized struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"You are not authorized to carry out this request."`
	Data    string `json:"data" example:"Make sure your API key is set in the [X-API-Key] header in the request"`
}

// PaymentRequired is the response with status code is 402
type PaymentRequired struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"You have reached the maximum number of allowed resources. Please upgrade your plan."`
}

// NoContent is the response when status code is 204
type NoContent struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"action performed successfully"`
}

// Ok is the response with status code is 200
type Ok[T any] struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"Request handled successfully"`
	Data    T      `json:"data"`
}

// OkString returns a string response
type OkString Ok[string]

// Forbidden is the response with status code is 403
type Forbidden struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"This API key can only send messages"`
	Data    string `json:"data" example:"The API key has the [send] scope. It can send messages and OTP codes and read the status of its own messages"`
}

// Conflict is the response with status code is 409
type Conflict struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"A request with this Idempotency-Key is still being processed. Retry in a few seconds"`
}

// TooManyRequestsData is the data of a TooManyRequests response
type TooManyRequestsData struct {
	RetryAfter int `json:"retry_after" example:"60"`
}

// TooManyRequests is the response with status code is 429. The Retry-After header has the number of seconds to wait.
type TooManyRequests struct {
	Status  string              `json:"status" example:"error"`
	Message string              `json:"message" example:"the project can send 60 messages per minute and 60 have been sent in the last minute"`
	Data    TooManyRequestsData `json:"data"`
}
