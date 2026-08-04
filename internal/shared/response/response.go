package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
)

type Envelope struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
	Code  string      `json:"code,omitempty"`
}

func JSONResponse(status int, body Envelope) (events.APIGatewayProxyResponse, error) {
	b, err := json.Marshal(body)
	if err != nil {
		logger.Error.Printf("failed to marshal response: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Headers:    defaultHeaders(),
			Body:       `{"error":"internal server error","code":"INTERNAL_ERROR"}`,
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    defaultHeaders(),
		Body:       string(b),
	}, nil
}

func defaultHeaders() map[string]string {
	return map[string]string{
		"Content-Type":                 "application/json",
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET,POST,PATCH,DELETE,OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type,Authorization",
	}
}

// NoContent returns a successful empty response with the same CORS headers as
// JSON responses. Lambda proxy integrations must return CORS headers on every
// actual response, not only on API Gateway's OPTIONS preflight response.
func NoContent() events.APIGatewayProxyResponse {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusNoContent,
		Headers:    defaultHeaders(),
	}
}

func HandleDomainError(err error) (events.APIGatewayProxyResponse, error) {
	var domainErr domainerror.DomainError
	if errors.As(err, &domainErr) {
		statusCode := mapDomainErrorToHTTPStatus(domainErr)
		logger.Error.Printf("domain error: code=%s, message=%s", domainErr.Code(), domainErr.Error())
		return JSONResponse(statusCode, Envelope{Error: domainErr.Error(), Code: domainErr.Code()})
	}

	logger.Error.Printf("unexpected error: %v", err)
	return JSONResponse(http.StatusInternalServerError, Envelope{Error: "internal server error", Code: "INTERNAL_ERROR"})
}

func mapDomainErrorToHTTPStatus(err domainerror.DomainError) int {
	code := err.Code()
	switch {
	case strings.HasSuffix(code, "_NOT_FOUND"):
		return http.StatusNotFound
	case strings.HasSuffix(code, "_ALREADY_EXISTS"):
		return http.StatusConflict
	case strings.HasSuffix(code, "_IN_USE"), strings.HasSuffix(code, "_HAS_ACTIVATIONS"), strings.HasSuffix(code, "_HAS_LICENSES"), strings.HasSuffix(code, "_MAX_REACHED"):
		return http.StatusConflict
	case strings.HasSuffix(code, "_INVALID"):
		return http.StatusBadRequest
	default:
		if err.IsUserError() {
			return http.StatusBadRequest
		}
		return http.StatusInternalServerError
	}
}
