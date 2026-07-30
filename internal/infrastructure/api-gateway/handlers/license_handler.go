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
	"keylice-api/internal/shared/routing"
)

type LicenseHandler struct {
	svc *services.LicenseService
}

func NewLicenseHandler(svc *services.LicenseService) *LicenseHandler {
	return &LicenseHandler{svc: svc}
}

func (h *LicenseHandler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	logger.Info.Printf("license request: method=%s, path=%s", req.HTTPMethod, req.Path)

	path := strings.TrimSuffix(req.Path, "/")
	deactivateID, isDeactivateAllPath := routing.NestedID(path, "/licenses/", "/activations/deactivate")
	activationLicenseID, isLicenseActivationsPath := routing.NestedID(path, "/licenses/", "/activations")
	licenseID, isLicensePath := routing.DirectID(path, "/licenses/")

	switch {
	case req.HTTPMethod == "POST" && path == "/licenses":
		return h.create(ctx, req)
	case req.HTTPMethod == "GET" && path == "/licenses":
		return h.list(ctx, req)
	case req.HTTPMethod == "PATCH" && isDeactivateAllPath:
		return h.deactivateAll(ctx, deactivateID)
	case req.HTTPMethod == "DELETE" && isLicenseActivationsPath:
		return h.deleteAllActivations(ctx, activationLicenseID)
	case req.HTTPMethod == "GET" && isLicensePath:
		return h.getByID(ctx, licenseID)
	case req.HTTPMethod == "PATCH" && isLicensePath:
		return h.update(ctx, req, licenseID)
	case req.HTTPMethod == "DELETE" && isLicensePath:
		return h.delete(ctx, licenseID)
	default:
		return response.JSONResponse(http.StatusNotFound, response.Envelope{Error: "route not found", Code: "ROUTE_NOT_FOUND"})
	}
}

func (h *LicenseHandler) create(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var input dto.CreateLicenseRequest
	if err := request.DecodeStrictJSON(req.Body, &input); err != nil {
		logger.Warn.Printf("invalid create license body: %v", err)
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "invalid request body", Code: "VALIDATION_ERROR"})
	}

	if err := input.Validate(); err != nil {
		return response.HandleDomainError(err)
	}

	license, err := h.svc.Create(ctx, input)
	if err != nil {
		return response.HandleDomainError(err)
	}

	logger.Info.Printf("license created: %s", license.ID)
	return response.JSONResponse(http.StatusCreated, response.Envelope{Data: license})
}

func (h *LicenseHandler) list(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	productID := strings.TrimSpace(req.QueryStringParameters["productID"])
	key := strings.TrimSpace(req.QueryStringParameters["key"])

	if productID != "" && key != "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "productID and key filters cannot be combined", Code: "LICENSE_FILTER_INVALID"})
	}
	if key != "" {
		return h.getByKey(ctx, key)
	}

	if productID != "" {
		licenses, err := h.svc.GetByProductID(ctx, productID)
		if err != nil {
			return response.HandleDomainError(err)
		}
		return response.JSONResponse(http.StatusOK, response.Envelope{Data: licenses})
	}

	licenses, err := h.svc.GetAll(ctx)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: licenses})
}

func (h *LicenseHandler) getByID(ctx context.Context, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "LICENSE_ID_INVALID"})
	}

	license, err := h.svc.GetByID(ctx, id)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: license})
}

func (h *LicenseHandler) getByKey(ctx context.Context, key string) (events.APIGatewayProxyResponse, error) {
	if key == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "key is required", Code: "LICENSE_KEY_INVALID"})
	}

	license, err := h.svc.GetByKey(ctx, key)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: license})
}

func (h *LicenseHandler) update(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "LICENSE_ID_INVALID"})
	}

	var input dto.UpdateLicenseRequest
	if err := request.DecodeStrictJSON(req.Body, &input); err != nil {
		logger.Warn.Printf("invalid update license body: %v", err)
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "invalid request body", Code: "VALIDATION_ERROR"})
	}

	if err := input.Validate(); err != nil {
		return response.HandleDomainError(err)
	}

	license, err := h.svc.Update(ctx, id, input)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: license})
}

func (h *LicenseHandler) delete(ctx context.Context, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "LICENSE_ID_INVALID"})
	}

	err := h.svc.Delete(ctx, id)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return events.APIGatewayProxyResponse{StatusCode: http.StatusNoContent}, nil
}

func (h *LicenseHandler) deactivateAll(ctx context.Context, licenseID string) (events.APIGatewayProxyResponse, error) {
	result, err := h.svc.DeactivateAll(ctx, licenseID)
	if err != nil {
		return response.HandleDomainError(err)
	}
	return response.JSONResponse(http.StatusOK, response.Envelope{Data: result})
}

func (h *LicenseHandler) deleteAllActivations(ctx context.Context, licenseID string) (events.APIGatewayProxyResponse, error) {
	result, err := h.svc.DeleteAllActivations(ctx, licenseID)
	if err != nil {
		return response.HandleDomainError(err)
	}
	return response.JSONResponse(http.StatusOK, response.Envelope{Data: result})
}
