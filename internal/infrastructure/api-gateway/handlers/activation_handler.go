package handlers

import (
	"context"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/application/services"
	"keylice-api/internal/shared/logger"
	"keylice-api/internal/shared/request"
	"keylice-api/internal/shared/response"
)

type ActivationHandler struct {
	svc *services.ActivationService
}

func NewActivationHandler(svc *services.ActivationService) *ActivationHandler {
	return &ActivationHandler{svc: svc}
}

func (h *ActivationHandler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	logger.Info.Printf("activation request: method=%s, path=%s", req.HTTPMethod, req.Path)

	path := strings.TrimSuffix(req.Path, "/")

	switch {
	case req.HTTPMethod == "POST" && path == "/activations":
		return h.activate(ctx, req)
	case req.HTTPMethod == "GET" && path == "/activations":
		return h.list(ctx, req)
	case req.HTTPMethod == "GET" && strings.HasPrefix(path, "/activations/"):
		return h.getByID(ctx, strings.TrimPrefix(path, "/activations/"))
	case req.HTTPMethod == "DELETE" && strings.HasPrefix(path, "/activations/"):
		return h.deactivate(ctx, strings.TrimPrefix(path, "/activations/"))
	default:
		return response.JSONResponse(http.StatusNotFound, response.Envelope{Error: "route not found", Code: "ROUTE_NOT_FOUND"})
	}
}

func (h *ActivationHandler) activate(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var input dto.ActivateLicenseRequest
	if err := request.DecodeStrictJSON(req.Body, &input); err != nil {
		logger.Warn.Printf("invalid activate license body: %v", err)
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "invalid request body", Code: "VALIDATION_ERROR"})
	}

	if err := input.Validate(); err != nil {
		return response.HandleDomainError(err)
	}

	activation, err := h.svc.Activate(ctx, input)
	if err != nil {
		return response.HandleDomainError(err)
	}

	logger.Info.Printf("license activated: id=%s", activation.ID)
	return response.JSONResponse(http.StatusCreated, response.Envelope{Data: activation})
}

func (h *ActivationHandler) list(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	licenseID := req.QueryStringParameters["licenseID"]

	if licenseID == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "licenseID is required", Code: "LICENSE_ID_INVALID"})
	}

	activations, err := h.svc.GetByLicenseID(ctx, licenseID)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: activations})
}

func (h *ActivationHandler) getByID(ctx context.Context, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "ACTIVATION_ID_INVALID"})
	}

	activation, err := h.svc.GetByID(ctx, id)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: activation})
}

func (h *ActivationHandler) deactivate(ctx context.Context, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "ACTIVATION_ID_INVALID"})
	}

	err := h.svc.Deactivate(ctx, id)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: "activation deactivated"})
}
