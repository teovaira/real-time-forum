package httpx

import (
	"log"
	"net/http"
)

// ErrorCode is the machine-readable reason in an error response, so clients can
// branch on it without reading the message text.
type ErrorCode string

// The codes a client can receive.
const (
	CodeBadRequest         ErrorCode = "bad_request"
	CodeValidation         ErrorCode = "validation_failed"
	CodeUnauthorized       ErrorCode = "unauthorized"
	CodeInvalidCredentials ErrorCode = "invalid_credentials"
	CodeForbidden          ErrorCode = "forbidden"
	CodeNotFound           ErrorCode = "not_found"
	CodeConflict           ErrorCode = "conflict"
	CodeInternal           ErrorCode = "internal_error"
)

// errorEnvelope is the one shape every failure uses, so a client reads
// error.code and error.message the same way from every route.
type errorEnvelope struct {
	Error errorBody `json:"error"`
}

// errorBody carries fields only for a validation failure, so omitempty keeps it
// out of every other error.
type errorBody struct {
	Code    ErrorCode         `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

const (
	validationMessage = "some fields are invalid"
	internalMessage   = "internal server error"
)

// WriteError sends the error envelope, the one shape every failure uses.
func WriteError(w http.ResponseWriter, status int, code ErrorCode, message string) {
	WriteJSON(w, status, errorEnvelope{Error: errorBody{Code: code, Message: message}})
}

// WriteValidationError sends a 422 that names each rejected field, so a form can
// show every message next to its input.
func WriteValidationError(w http.ResponseWriter, fields map[string]string) {
	WriteJSON(w, http.StatusUnprocessableEntity, errorEnvelope{
		Error: errorBody{Code: CodeValidation, Message: validationMessage, Fields: fields},
	})
}

// WriteInternal logs err with context and sends a generic 500, so internal
// details never reach the client.
func WriteInternal(w http.ResponseWriter, err error, context string) {
	log.Printf("%s: %v", context, err)
	WriteError(w, http.StatusInternalServerError, CodeInternal, internalMessage)
}
