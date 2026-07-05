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
	userpb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/user_service"
	mocks "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/tests/mocks"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGateway_CreateUser_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/users", h.CreateUser)

	body, _ := json.Marshal(map[string]string{"id": "u-1", "username": "alice", "first_name": "Alice", "last_name": "Smith"})
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_CreateUser_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := gin.New()
	r.POST("/api/v1/users", h.CreateUser)

	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_CreateUser_FailedStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		CreateUser(gomock.Any(), gomock.Any()).
		Return(&userpb.CreateUserResponse{Success: false}, nil)

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := gin.New()
	r.POST("/api/v1/users", h.CreateUser)

	body, _ := json.Marshal(map[string]string{"id": "u-1", "username": "alice", "first_name": "Alice", "last_name": "Smith"})
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
}

func TestGateway_UpdateUser_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		UpdateUser(gomock.Any(), gomock.Any()).
		Return(&userpb.UpdateUserResponse{Success: true, User: &userpb.UserProfile{Id: "user-1", Username: "updated"}}, nil)

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/users/me", h.UpdateUser)

	body, _ := json.Marshal(map[string]string{"id": "user-1", "username": "updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/users/me", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_UpdateUser_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New() // no user_id middleware
	r.PUT("/api/v1/users/me", h.UpdateUser)

	body, _ := json.Marshal(map[string]string{"id": "user-1", "username": "updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/users/me", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_UpdateUser_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/users/me", h.UpdateUser)

	req, _ := http.NewRequest("PUT", "/api/v1/users/me", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateUser_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/users/me", h.UpdateUser)

	body, _ := json.Marshal(map[string]string{"id": "user-1", "username": "updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/users/me", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_UpdateUser_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		UpdateUser(gomock.Any(), gomock.Any()).
		Return(nil, status.Error(codes.InvalidArgument, "invalid profile update"))

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/users/me", h.UpdateUser)

	body, _ := json.Marshal(map[string]string{"id": "user-1", "username": "updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/users/me", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateUser_FailedStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		UpdateUser(gomock.Any(), gomock.Any()).
		Return(&userpb.UpdateUserResponse{Success: false}, nil)

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/users/me", h.UpdateUser)

	body, _ := json.Marshal(map[string]string{"id": "user-1", "username": "updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/users/me", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
}

func TestGateway_DeleteUser_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		DeleteUser(gomock.Any(), &userpb.DeleteUserRequest{UserId: "user-1"}).
		Return(&userpb.DeleteUserResponse{Success: true}, nil)

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/users/me", h.DeleteUser)

	req, _ := http.NewRequest("DELETE", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_DeleteUser_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.DELETE("/api/v1/users/me", h.DeleteUser)

	req, _ := http.NewRequest("DELETE", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_DeleteUser_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/users/me", h.DeleteUser)

	req, _ := http.NewRequest("DELETE", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteUser_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		DeleteUser(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC delete failed"))

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/users/me", h.DeleteUser)

	req, _ := http.NewRequest("DELETE", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteUser_FailedStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		DeleteUser(gomock.Any(), gomock.Any()).
		Return(&userpb.DeleteUserResponse{Success: false}, nil)

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/users/me", h.DeleteUser)

	req, _ := http.NewRequest("DELETE", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
}

func TestGateway_GetUser_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		GetUser(gomock.Any(), &userpb.GetUserRequest{UserId: "user-1"}).
		Return(&userpb.GetUserResponse{Success: true, User: &userpb.UserProfile{Id: "user-1", Username: "bob"}}, nil)

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/users/me", h.GetUser)

	req, _ := http.NewRequest("GET", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_GetUser_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/users/me", h.GetUser)

	req, _ := http.NewRequest("GET", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_GetUser_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/users/me", h.GetUser)

	req, _ := http.NewRequest("GET", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetUser_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserClient := mocks.NewMockUserServiceClient(ctrl)
	mockUserClient.EXPECT().
		GetUser(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC failed"))

	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/users/me", h.GetUser)

	req, _ := http.NewRequest("GET", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetUserByID_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/users/:id", h.GetUserByID)

	req, _ := http.NewRequest("GET", "/api/v1/users/user-123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
