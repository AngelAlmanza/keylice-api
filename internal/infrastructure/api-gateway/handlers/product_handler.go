package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/application/services"
	"keylice-api/internal/shared/logger"
	"keylice-api/internal/shared/response"
)

type ProductHandler struct {
	svc *services.ProductService
}

func NewProductHandler(svc *services.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	logger.Info.Printf("product request: method=%s, path=%s", req.HTTPMethod, req.Path)

	path := strings.TrimSuffix(req.Path, "/")

	switch {
	case req.HTTPMethod == "POST" && path == "/products":
		return h.create(ctx, req)
	case req.HTTPMethod == "GET" && path == "/products":
		return h.list(ctx)
	case req.HTTPMethod == "GET" && strings.HasPrefix(path, "/products/"):
		return h.getByID(ctx, strings.TrimPrefix(path, "/products/"))
	case req.HTTPMethod == "PATCH" && strings.HasPrefix(path, "/products/"):
		return h.update(ctx, req, strings.TrimPrefix(path, "/products/"))
	case req.HTTPMethod == "DELETE" && strings.HasPrefix(path, "/products/"):
		return h.delete(ctx, strings.TrimPrefix(path, "/products/"))
	default:
		return response.JSONResponse(http.StatusNotFound, response.Envelope{Error: "route not found", Code: "ROUTE_NOT_FOUND"})
	}
}

func (h *ProductHandler) create(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var input dto.CreateProductRequest
	if err := json.Unmarshal([]byte(req.Body), &input); err != nil {
		logger.Warn.Printf("invalid create product body: %v", err)
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "invalid request body", Code: "VALIDATION_ERROR"})
	}

	if err := input.Validate(); err != nil {
		return response.HandleDomainError(err)
	}

	product, err := h.svc.Create(ctx, input)
	if err != nil {
		return response.HandleDomainError(err)
	}

	logger.Info.Printf("product created: %s", product.ID)
	return response.JSONResponse(http.StatusCreated, response.Envelope{Data: product})
}

func (h *ProductHandler) list(ctx context.Context) (events.APIGatewayProxyResponse, error) {
	products, err := h.svc.GetAll(ctx)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: products})
}

func (h *ProductHandler) getByID(ctx context.Context, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "PRODUCT_ID_INVALID"})
	}

	product, err := h.svc.GetByID(ctx, id)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: product})
}

func (h *ProductHandler) update(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "PRODUCT_ID_INVALID"})
	}

	var input dto.UpdateProductRequest
	if err := json.Unmarshal([]byte(req.Body), &input); err != nil {
		logger.Warn.Printf("invalid update product body: %v", err)
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "invalid request body", Code: "VALIDATION_ERROR"})
	}

	if err := input.Validate(); err != nil {
		return response.HandleDomainError(err)
	}

	product, err := h.svc.Update(ctx, id, input)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return response.JSONResponse(http.StatusOK, response.Envelope{Data: product})
}

func (h *ProductHandler) delete(ctx context.Context, id string) (events.APIGatewayProxyResponse, error) {
	if id == "" {
		return response.JSONResponse(http.StatusBadRequest, response.Envelope{Error: "id is required", Code: "PRODUCT_ID_INVALID"})
	}

	err := h.svc.Delete(ctx, id)
	if err != nil {
		return response.HandleDomainError(err)
	}

	return events.APIGatewayProxyResponse{StatusCode: http.StatusNoContent}, nil
}
