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
	walletpb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/wallet_service"
	mocks "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/tests/mocks"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestGateway_CreateWallet_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets", h.CreateWallet)

	req, _ := http.NewRequest("POST", "/api/v1/wallets", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_CreateWallet_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets", h.CreateWallet)

	body, _ := json.Marshal(map[string]interface{}{"wallet_name": "My Wallet", "currency": "USD"})
	req, _ := http.NewRequest("POST", "/api/v1/wallets", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_UpdateWallet_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		UpdateWallet(gomock.Any(), gomock.Any()).
		Return(&walletpb.UpdateWalletResponse{
			Wallet: &walletpb.Wallet{Id: "w-1", Name: "Updated Name"},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/wallets/:id", h.UpdateWallet)

	body, _ := json.Marshal(map[string]interface{}{"wallet_name": "Updated Name"})
	req, _ := http.NewRequest("PUT", "/api/v1/wallets/w-1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_UpdateWallet_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.PUT("/api/v1/wallets/", h.UpdateWallet)

	body, _ := json.Marshal(map[string]interface{}{"wallet_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/wallets/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateWallet_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.PUT("/api/v1/wallets/:id", h.UpdateWallet)

	req, _ := http.NewRequest("PUT", "/api/v1/wallets/w-1", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateWallet_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/wallets/:id", h.UpdateWallet)

	body, _ := json.Marshal(map[string]interface{}{"wallet_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/wallets/w-1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteWallet_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.DELETE("/api/v1/wallets/", h.DeleteWallet)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteWallet_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:id", h.DeleteWallet)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWallet_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/wallets/", h.GetWallet)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GetWallet_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id", h.GetWallet)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWalletMembers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		GetWalletMembers(gomock.Any(), &walletpb.GetWalletMembersRequest{WalletId: "w-1"}).
		Return(&walletpb.GetWalletMembersResponse{
			WalletMembers: []*walletpb.WalletMember{
				{UserId: "user-1", WalletId: "w-1"},
			},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id/members", h.GetWalletMembers)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/members", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetWalletMembers_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	h.GetWalletMembers(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GetWalletMembers_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id/members", h.GetWalletMembers)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/members", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteWalletMember_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		DeleteWalletMember(gomock.Any(), &walletpb.DeleteWalletMemberRequest{WalletId: "w-1", UserId: "user-2"}).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:id/members/:user_id", h.DeleteWalletMember)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1/members/user-2", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_DeleteWalletMember_MissingParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}, {Key: "user_id", Value: ""}}
	h.DeleteWalletMember(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteWalletMember_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:id/members/:user_id", h.DeleteWalletMember)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1/members/user-2", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_AllocateBalance_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		AllocateBalance(gomock.Any(), gomock.Any()).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:id/allocate", h.AllocateBalance)

	body, _ := json.Marshal(map[string]interface{}{"user_id": "user-2", "amount": 1000})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/allocate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_AllocateBalance_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	h.AllocateBalance(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_AllocateBalance_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/wallets/:id/allocate", h.AllocateBalance)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/allocate", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_AllocateBalance_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:id/allocate", h.AllocateBalance)

	body, _ := json.Marshal(map[string]interface{}{"user_id": "user-2", "amount": 1000})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/allocate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_AdjustBalance_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		AdjustBalance(gomock.Any(), gomock.Any()).
		Return(&walletpb.AdjustBalanceResponse{
			Wallet: &walletpb.Wallet{Id: "w-1", TotalBalance: 2000},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:id/adjust", h.AdjustBalance)

	body, _ := json.Marshal(map[string]interface{}{"amount": 1000, "description": "added cash"})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/adjust", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_AdjustBalance_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	h.AdjustBalance(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_AdjustBalance_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/wallets/:id/adjust", h.AdjustBalance)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/adjust", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_AdjustBalance_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:id/adjust", h.AdjustBalance)

	body, _ := json.Marshal(map[string]interface{}{"amount": 1000})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/adjust", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWalletInvitation_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		GetWalletInvitation(gomock.Any(), &walletpb.GetWalletInvitationRequest{WalletId: "w-1"}).
		Return(&walletpb.GetWalletInvitationResponse{
			WalletInvitation: &walletpb.WalletInvitation{Id: "i-1", WalletId: "w-1", InvitationCode: "CODE"},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id/invitation", h.GetWalletInvitation)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/invitation", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_GetWalletInvitation_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	h.GetWalletInvitation(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GetWalletInvitation_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id/invitation", h.GetWalletInvitation)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/invitation", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_RegenerateWalletInvitation_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		RegenerateWalletInvitation(gomock.Any(), &walletpb.RegenerateWalletInvitationRequest{WalletId: "w-1"}).
		Return(&walletpb.RegenerateWalletInvitationResponse{
			WalletInvitation: &walletpb.WalletInvitation{Id: "i-1", WalletId: "w-1", InvitationCode: "NEWCODE"},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:id/invitation/regenerate", h.RegenerateWalletInvitation)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/invitation/regenerate", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_RegenerateWalletInvitation_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	h.RegenerateWalletInvitation(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_RegenerateWalletInvitation_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/:id/invitation/regenerate", h.RegenerateWalletInvitation)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/w-1/invitation/regenerate", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_RequestJoinWallet_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		RequestJoinWallet(gomock.Any(), &walletpb.RequestJoinWalletRequest{InvitationCode: "CODE"}).
		Return(&walletpb.RequestJoinWalletResponse{JoinRequestId: "req-1"}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/join", h.RequestJoinWallet)

	body, _ := json.Marshal(map[string]interface{}{"invitation_code": "CODE"})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/join", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_RequestJoinWallet_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/wallets/join", h.RequestJoinWallet)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/join", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_RequestJoinWallet_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/join", h.RequestJoinWallet)

	body, _ := json.Marshal(map[string]interface{}{"invitation_code": "CODE"})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/join", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_ApproveJoinRequest_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		ApproveJoinRequest(gomock.Any(), gomock.Any()).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/join/:join_request_id/approve", h.ApproveJoinRequest)

	body, _ := json.Marshal(map[string]interface{}{"allocation_limit": 5000})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/join/req-1/approve", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_ApproveJoinRequest_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "join_request_id", Value: ""}}
	h.ApproveJoinRequest(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_ApproveJoinRequest_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/wallets/join/:join_request_id/approve", h.ApproveJoinRequest)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/join/req-1/approve", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_ApproveJoinRequest_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/join/:join_request_id/approve", h.ApproveJoinRequest)

	body, _ := json.Marshal(map[string]interface{}{"allocation_limit": 5000})
	req, _ := http.NewRequest("POST", "/api/v1/wallets/join/req-1/approve", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_RejectJoinRequest_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		RejectJoinRequest(gomock.Any(), &walletpb.RejectJoinRequestRequest{JoinRequestId: "req-1"}).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/join/:join_request_id/reject", h.RejectJoinRequest)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/join/req-1/reject", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_RejectJoinRequest_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "join_request_id", Value: ""}}
	h.RejectJoinRequest(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_RejectJoinRequest_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets/join/:join_request_id/reject", h.RejectJoinRequest)

	req, _ := http.NewRequest("POST", "/api/v1/wallets/join/req-1/reject", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWalletJoinRequests_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		GetWalletJoinRequests(gomock.Any(), &walletpb.GetWalletJoinRequestsRequest{WalletId: "w-1"}).
		Return(&walletpb.GetWalletJoinRequestsResponse{
			WalletJoinRequests: []*walletpb.WalletJoinRequest{
				{Id: "req-1", WalletId: "w-1"},
			},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id/join-requests", h.GetWalletJoinRequests)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/join-requests", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_GetWalletJoinRequests_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	h.GetWalletJoinRequests(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GetWalletJoinRequests_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id/join-requests", h.GetWalletJoinRequests)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1/join-requests", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWalletsByUserId_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets", h.GetWalletsByUserId)

	req, _ := http.NewRequest("GET", "/api/v1/wallets", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWalletPendingJoinRequests_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		GetWalletPendingJoinRequest(gomock.Any(), &walletpb.GetWalletPendingJoinRequestRequest{UserId: "user-1"}).
		Return(&walletpb.GetWalletPendingJoinRequestResponse{
			WalletJoinRequests: []*walletpb.WalletJoinRequest{
				{Id: "req-1", UserId: "user-1"},
			},
		}, nil)

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/join/pending", h.GetWalletPendingJoinRequests)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/join/pending", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetWalletPendingJoinRequests_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/join/pending", h.GetWalletPendingJoinRequests)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/join/pending", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetWalletPendingJoinRequests_gRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWalletClient := mocks.NewMockWalletServiceClient(ctrl)
	mockWalletClient.EXPECT().
		GetWalletPendingJoinRequest(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("gRPC failed"))

	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/join/pending", h.GetWalletPendingJoinRequests)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/join/pending", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
