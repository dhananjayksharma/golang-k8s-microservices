package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"order-service/internal/api"
	"order-service/service"

	"github.com/gin-gonic/gin"
)

func TestWriteVerifyResponseSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("request_id", "request-verify-1")

	writeVerifyResponse(ctx, service.OrderStatusVerification{
		OrderID: "11111111-1111-4111-8111-111111111111",
		Status:  "PENDING",
	}, nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response api.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Kind != api.ResponseKindStandard {
		t.Fatalf("expected standard response, got %s", response.Kind)
	}
}

func TestWriteVerifyResponseError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	writeVerifyResponse(ctx, nil, service.ErrOrderNotFound)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, recorder.Code)
	}

	var response api.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Kind != api.ResponseKindError || response.Error == nil || response.Error.Code != "ORDER_NOT_FOUND" {
		t.Fatalf("unexpected response: %+v", response)
	}
}
