package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/internal/handler"
	llmpb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/llm_job_service"
	mocks "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/tests/mocks"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestGateway_ExtractExpense_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLLMClient := mocks.NewMockLLMServiceClient(ctrl)
	mockLLMClient.EXPECT().
		ExtractExpense(gomock.Any(), gomock.Any()).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(nil, nil, nil, mockLLMClient, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/llm/extract-expense", h.ExtractExpense)

	body, _ := json.Marshal(map[string]interface{}{"wallet_id": "w-1", "user_input": "text", "idempotency_key": "k-1"})
	req, _ := http.NewRequest("POST", "/api/v1/llm/extract-expense", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer token-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("expected 202, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_ExtractExpense_CookieAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLLMClient := mocks.NewMockLLMServiceClient(ctrl)
	mockLLMClient.EXPECT().
		ExtractExpense(gomock.Any(), gomock.Any()).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(nil, nil, nil, mockLLMClient, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/llm/extract-expense", h.ExtractExpense)

	body, _ := json.Marshal(map[string]interface{}{"wallet_id": "w-1", "user_input": "text"})
	req, _ := http.NewRequest("POST", "/api/v1/llm/extract-expense", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "better-auth.session_data", Value: "cookie-value"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("expected 202, got %d", w.Code)
	}
}

func TestGateway_ExtractExpense_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/llm/extract-expense", h.ExtractExpense)

	req, _ := http.NewRequest("POST", "/api/v1/llm/extract-expense", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_ExtractExpense_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/llm/extract-expense", h.ExtractExpense)

	req, _ := http.NewRequest("POST", "/api/v1/llm/extract-expense", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_ExtractExpense_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/llm/extract-expense", h.ExtractExpense)

	body, _ := json.Marshal(map[string]interface{}{"wallet_id": "w-1", "user_input": "text"})
	req, _ := http.NewRequest("POST", "/api/v1/llm/extract-expense", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_ExtractExpense_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLLMClient := mocks.NewMockLLMServiceClient(ctrl)
	mockLLMClient.EXPECT().
		ExtractExpense(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC extraction error"))

	h := handler.NewHandler(nil, nil, nil, mockLLMClient, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/llm/extract-expense", h.ExtractExpense)

	body, _ := json.Marshal(map[string]interface{}{"wallet_id": "w-1", "user_input": "text"})
	req, _ := http.NewRequest("POST", "/api/v1/llm/extract-expense", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetLLMJobs_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLLMClient := mocks.NewMockLLMServiceClient(ctrl)
	mockLLMClient.EXPECT().
		GetLLMJobs(gomock.Any(), &llmpb.GetLLMJobsRequest{UserId: "user-1"}).
		Return(&llmpb.GetLLMJobsResponse{
			Jobs: []*llmpb.LLMJob{
				{Id: "job-1", Status: "SUCCESS"},
			},
		}, nil)

	h := handler.NewHandler(nil, nil, nil, mockLLMClient, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/llm/jobs", h.GetLLMJobs)

	req, _ := http.NewRequest("GET", "/api/v1/llm/jobs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetLLMJobs_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/llm/jobs", h.GetLLMJobs)

	req, _ := http.NewRequest("GET", "/api/v1/llm/jobs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_GetLLMJobs_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/llm/jobs", h.GetLLMJobs)

	req, _ := http.NewRequest("GET", "/api/v1/llm/jobs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetLLMJobs_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLLMClient := mocks.NewMockLLMServiceClient(ctrl)
	mockLLMClient.EXPECT().
		GetLLMJobs(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC jobs error"))

	h := handler.NewHandler(nil, nil, nil, mockLLMClient, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/llm/jobs", h.GetLLMJobs)

	req, _ := http.NewRequest("GET", "/api/v1/llm/jobs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
