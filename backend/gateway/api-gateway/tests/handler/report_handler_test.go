package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/internal/handler"
	reportpb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/report_service"
	mocks "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/tests/mocks"
	"go.uber.org/mock/gomock"
)

func createMultipartRequest(uri string, params map[string]string, fileFieldName string, fileName string, fileContent []byte) (*http.Request, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for k, v := range params {
		_ = writer.WriteField(k, v)
	}
	if fileFieldName != "" {
		part, err := writer.CreateFormFile(fileFieldName, fileName)
		if err != nil {
			return nil, err
		}
		_, _ = part.Write(fileContent)
	}
	err := writer.Close()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", uri, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

func TestGateway_GenerateReport_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		GenerateReport(gomock.Any(), gomock.Any()).
		Return(&reportpb.GenerateReportResponse{
			DownloadUrl: "http://storage/report.pdf",
		}, nil)

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/reports/generate", h.GenerateReport)

	body, _ := json.Marshal(map[string]interface{}{
		"wallet_id": "w-1", "date_start": "2026-06-01", "date_end": "2026-06-30", "template_name": "basic",
	})
	req, _ := http.NewRequest("POST", "/api/v1/reports/generate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GenerateReport_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/reports/generate", h.GenerateReport)

	req, _ := http.NewRequest("POST", "/api/v1/reports/generate", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_GenerateReport_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/reports/generate", h.GenerateReport)

	req, _ := http.NewRequest("POST", "/api/v1/reports/generate", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GenerateReport_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/reports/generate", h.GenerateReport)

	body, _ := json.Marshal(map[string]interface{}{"wallet_id": "w-1"})
	req, _ := http.NewRequest("POST", "/api/v1/reports/generate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GenerateReport_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		GenerateReport(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC report gen error"))

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/reports/generate", h.GenerateReport)

	body, _ := json.Marshal(map[string]interface{}{"wallet_id": "w-1"})
	req, _ := http.NewRequest("POST", "/api/v1/reports/generate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_UploadTemplate_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		UploadTemplate(gomock.Any(), gomock.Any()).
		Return(&reportpb.UploadTemplateResponse{
			TemplateName: "custom-invoice",
			Status:       "UPLOADED",
		}, nil)

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:wallet_id/reports/templates", h.UploadTemplate)

	req, err := createMultipartRequest(
		"/api/v1/wallets/w-1/reports/templates",
		map[string]string{"template_name": "custom-invoice", "description": "some desc"},
		"file",
		"template.html",
		[]byte("<html>template</html>"),
	)
	if err != nil {
		t.Fatalf("failed to create multipart request: %v", err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_UploadTemplate_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/wallets/:wallet_id/reports/templates", h.UploadTemplate)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/reports/templates", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_UploadTemplate_MissingWalletID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("user_id", "user-1")
	c.Params = gin.Params{{Key: "wallet_id", Value: ""}}
	h.UploadTemplate(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UploadTemplate_MissingTemplateName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:wallet_id/reports/templates", h.UploadTemplate)

	req, err := createMultipartRequest(
		"/api/v1/wallets/w-1/reports/templates",
		map[string]string{"description": "some desc"}, // missing template_name
		"file",
		"template.html",
		[]byte("<html>template</html>"),
	)
	if err != nil {
		t.Fatalf("failed to create multipart request: %v", err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_UploadTemplate_MissingFile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:wallet_id/reports/templates", h.UploadTemplate)

	req, err := createMultipartRequest(
		"/api/v1/wallets/w-1/reports/templates",
		map[string]string{"template_name": "custom"},
		"", // missing file field
		"",
		nil,
	)
	if err != nil {
		t.Fatalf("failed to create multipart request: %v", err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_UploadTemplate_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:wallet_id/reports/templates", h.UploadTemplate)

	req, err := createMultipartRequest(
		"/api/v1/wallets/w-1/reports/templates",
		map[string]string{"template_name": "custom"},
		"file",
		"file.html",
		[]byte("content"),
	)
	if err != nil {
		t.Fatalf("failed to create multipart request: %v", err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_UploadTemplate_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		UploadTemplate(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC upload error"))

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:wallet_id/reports/templates", h.UploadTemplate)

	req, err := createMultipartRequest(
		"/api/v1/wallets/w-1/reports/templates",
		map[string]string{"template_name": "custom"},
		"file",
		"file.html",
		[]byte("content"),
	)
	if err != nil {
		t.Fatalf("failed to create multipart: %v", err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteTemplate_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		DeleteTemplate(gomock.Any(), &reportpb.DeleteTemplateRequest{
			WalletId:     "w-1",
			TemplateName: "custom",
		}).
		Return(&reportpb.DeleteTemplateResponse{
			Status: "DELETED",
		}, nil)

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:wallet_id/reports/templates/:template_name", h.DeleteTemplate)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1/reports/templates/custom", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_DeleteTemplate_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.DELETE("/api/v1/wallets/:wallet_id/reports/templates/:template_name", h.DeleteTemplate)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1/reports/templates/custom", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_DeleteTemplate_MissingWalletID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("user_id", "user-1")
	c.Params = gin.Params{{Key: "wallet_id", Value: ""}, {Key: "template_name", Value: ""}}
	h.DeleteTemplate(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteTemplate_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:wallet_id/reports/templates/:template_name", h.DeleteTemplate)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1/reports/templates/custom", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteTemplate_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		DeleteTemplate(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC delete template error"))

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:wallet_id/reports/templates/:template_name", h.DeleteTemplate)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1/reports/templates/custom", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_ListTemplates_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		ListTemplates(gomock.Any(), &reportpb.ListTemplatesRequest{WalletId: "w-1"}).
		Return(&reportpb.ListTemplatesResponse{
			Templates: []*reportpb.TemplateInfo{
				{TemplateName: "invoice", Description: "invoice description"},
			},
		}, nil)

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:wallet_id/reports/templates", h.ListTemplates)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/reports/templates", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_ListTemplates_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/wallets/:wallet_id/reports/templates", h.ListTemplates)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/reports/templates", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_ListTemplates_MissingWalletID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("user_id", "user-1")
	c.Params = gin.Params{{Key: "wallet_id", Value: ""}}
	h.ListTemplates(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_ListTemplates_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:wallet_id/reports/templates", h.ListTemplates)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/reports/templates", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_ListTemplates_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockReportClient := mocks.NewMockReportServiceClient(ctrl)
	mockReportClient.EXPECT().
		ListTemplates(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC list templates error"))

	h := handler.NewHandler(nil, nil, nil, nil, mockReportClient)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:wallet_id/reports/templates", h.ListTemplates)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/reports/templates", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
