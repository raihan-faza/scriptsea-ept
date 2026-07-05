package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/internal/handler"
	expensepb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/expense_service"
	userpb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/user_service"
	walletpb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/wallet_service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type mockUserServiceClient struct {
	userpb.UserServiceClient
	createUserFunc func(ctx context.Context, in *userpb.CreateUserRequest, opts ...grpc.CallOption) (*userpb.CreateUserResponse, error)
	getUserFunc    func(ctx context.Context, in *userpb.GetUserRequest, opts ...grpc.CallOption) (*userpb.GetUserResponse, error)
}

func (m *mockUserServiceClient) CreateUser(ctx context.Context, in *userpb.CreateUserRequest, opts ...grpc.CallOption) (*userpb.CreateUserResponse, error) {
	if m.createUserFunc != nil {
		return m.createUserFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockUserServiceClient) GetUser(ctx context.Context, in *userpb.GetUserRequest, opts ...grpc.CallOption) (*userpb.GetUserResponse, error) {
	if m.getUserFunc != nil {
		return m.getUserFunc(ctx, in, opts...)
	}
	return nil, nil
}

type mockWalletServiceClient struct {
	walletpb.WalletServiceClient
	createWalletFunc     func(ctx context.Context, in *walletpb.CreateWalletRequest, opts ...grpc.CallOption) (*walletpb.CreateWalletResponse, error)
	getWalletFunc        func(ctx context.Context, in *walletpb.GetWalletRequest, opts ...grpc.CallOption) (*walletpb.GetWalletResponse, error)
	getWalletsByUserFunc func(ctx context.Context, in *walletpb.GetWalletsByUserIdRequest, opts ...grpc.CallOption) (*walletpb.GetWalletsByUserIdResponse, error)
	deleteWalletFunc     func(ctx context.Context, in *walletpb.DeleteWalletRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
}

func (m *mockWalletServiceClient) CreateWallet(ctx context.Context, in *walletpb.CreateWalletRequest, opts ...grpc.CallOption) (*walletpb.CreateWalletResponse, error) {
	if m.createWalletFunc != nil {
		return m.createWalletFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockWalletServiceClient) GetWallet(ctx context.Context, in *walletpb.GetWalletRequest, opts ...grpc.CallOption) (*walletpb.GetWalletResponse, error) {
	if m.getWalletFunc != nil {
		return m.getWalletFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockWalletServiceClient) GetWalletsByUserId(ctx context.Context, in *walletpb.GetWalletsByUserIdRequest, opts ...grpc.CallOption) (*walletpb.GetWalletsByUserIdResponse, error) {
	if m.getWalletsByUserFunc != nil {
		return m.getWalletsByUserFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockWalletServiceClient) DeleteWallet(ctx context.Context, in *walletpb.DeleteWalletRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	if m.deleteWalletFunc != nil {
		return m.deleteWalletFunc(ctx, in, opts...)
	}
	return &emptypb.Empty{}, nil
}

type mockExpenseServiceClient struct {
	expensepb.ExpenseServiceClient
	createExpenseFunc  func(ctx context.Context, in *expensepb.CreateExpenseRequest, opts ...grpc.CallOption) (*expensepb.CreateExpenseResponse, error)
	getAllExpensesFunc func(ctx context.Context, in *expensepb.GetAllExpensesByWalletIdRequest, opts ...grpc.CallOption) (*expensepb.GetAllExpensesResponse, error)
	getExpenseByIDFunc func(ctx context.Context, in *expensepb.GetExpenseByIDRequest, opts ...grpc.CallOption) (*expensepb.GetExpenseByIDResponse, error)
	deleteExpenseFunc  func(ctx context.Context, in *expensepb.DeleteExpenseRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
}

func (m *mockExpenseServiceClient) CreateExpense(ctx context.Context, in *expensepb.CreateExpenseRequest, opts ...grpc.CallOption) (*expensepb.CreateExpenseResponse, error) {
	if m.createExpenseFunc != nil {
		return m.createExpenseFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockExpenseServiceClient) GetAllExpensesByWalletId(ctx context.Context, in *expensepb.GetAllExpensesByWalletIdRequest, opts ...grpc.CallOption) (*expensepb.GetAllExpensesResponse, error) {
	if m.getAllExpensesFunc != nil {
		return m.getAllExpensesFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockExpenseServiceClient) GetExpenseByID(ctx context.Context, in *expensepb.GetExpenseByIDRequest, opts ...grpc.CallOption) (*expensepb.GetExpenseByIDResponse, error) {
	if m.getExpenseByIDFunc != nil {
		return m.getExpenseByIDFunc(ctx, in, opts...)
	}
	return nil, nil
}
func (m *mockExpenseServiceClient) DeleteExpense(ctx context.Context, in *expensepb.DeleteExpenseRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	if m.deleteExpenseFunc != nil {
		return m.deleteExpenseFunc(ctx, in, opts...)
	}
	return &emptypb.Empty{}, nil
}

func ginWithUserID(userID string, handlers ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	})
	return r
}

func TestGateway_CreateUser_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockUserClient := &mockUserServiceClient{
		createUserFunc: func(ctx context.Context, in *userpb.CreateUserRequest, opts ...grpc.CallOption) (*userpb.CreateUserResponse, error) {
			return &userpb.CreateUserResponse{Success: true, User: &userpb.UserProfile{Id: in.Id, Username: in.Username}}, nil
		},
	}
	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := gin.New()
	r.POST("/api/v1/users", h.CreateUser)

	body, _ := json.Marshal(map[string]string{"id": "u-1", "username": "alice", "first_name": "Alice", "last_name": "Liddell"})
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_CreateUser_InvalidArgument(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockUserClient := &mockUserServiceClient{
		createUserFunc: func(ctx context.Context, in *userpb.CreateUserRequest, opts ...grpc.CallOption) (*userpb.CreateUserResponse, error) {
			return nil, status.Error(codes.InvalidArgument, "bad input")
		},
	}
	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := gin.New()
	r.POST("/api/v1/users", h.CreateUser)

	body, _ := json.Marshal(map[string]string{"id": "u-1", "username": "x", "first_name": "X", "last_name": "Y"})
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GetUserByID_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockUserClient := &mockUserServiceClient{
		getUserFunc: func(ctx context.Context, in *userpb.GetUserRequest, opts ...grpc.CallOption) (*userpb.GetUserResponse, error) {
			return &userpb.GetUserResponse{Success: true, User: &userpb.UserProfile{Id: in.UserId, Username: "bob"}}, nil
		},
	}
	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := gin.New()
	r.GET("/api/v1/users/:id", h.GetUserByID)

	req, _ := http.NewRequest("GET", "/api/v1/users/user-123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_GetUserByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockUserClient := &mockUserServiceClient{
		getUserFunc: func(ctx context.Context, in *userpb.GetUserRequest, opts ...grpc.CallOption) (*userpb.GetUserResponse, error) {
			return nil, status.Error(codes.NotFound, "user not found")
		},
	}
	h := handler.NewHandler(nil, nil, mockUserClient, nil, nil)
	r := gin.New()
	r.GET("/api/v1/users/:id", h.GetUserByID)

	req, _ := http.NewRequest("GET", "/api/v1/users/not-found", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGateway_CreateWallet_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockWalletClient := &mockWalletServiceClient{
		createWalletFunc: func(ctx context.Context, in *walletpb.CreateWalletRequest, opts ...grpc.CallOption) (*walletpb.CreateWalletResponse, error) {
			return &walletpb.CreateWalletResponse{Wallet: &walletpb.Wallet{Id: "w-1", Name: in.WalletName}}, nil
		},
	}
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets", h.CreateWallet)

	body, _ := json.Marshal(map[string]interface{}{
		"wallet_name": "My Wallet", "initial_balance": 10000, "currency": "IDR",
	})
	req, _ := http.NewRequest("POST", "/api/v1/wallets", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_CreateWallet_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockWalletClient := &mockWalletServiceClient{
		createWalletFunc: func(ctx context.Context, in *walletpb.CreateWalletRequest, opts ...grpc.CallOption) (*walletpb.CreateWalletResponse, error) {
			return nil, status.Error(codes.AlreadyExists, "already exists")
		},
	}
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/wallets", h.CreateWallet)

	body, _ := json.Marshal(map[string]interface{}{"wallet_name": "Dup", "currency": "IDR"})
	req, _ := http.NewRequest("POST", "/api/v1/wallets", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestGateway_GetWallet_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockWalletClient := &mockWalletServiceClient{
		getWalletFunc: func(ctx context.Context, in *walletpb.GetWalletRequest, opts ...grpc.CallOption) (*walletpb.GetWalletResponse, error) {
			return &walletpb.GetWalletResponse{Wallet: &walletpb.Wallet{Id: in.WalletId, Name: "Fetched"}}, nil
		},
	}
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id", h.GetWallet)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/w-1", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetWallet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockWalletClient := &mockWalletServiceClient{
		getWalletFunc: func(ctx context.Context, in *walletpb.GetWalletRequest, opts ...grpc.CallOption) (*walletpb.GetWalletResponse, error) {
			return nil, status.Error(codes.NotFound, "wallet not found")
		},
	}
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets/:id", h.GetWallet)

	req, _ := http.NewRequest("GET", "/api/v1/wallets/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGateway_GetWalletsByUserId_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockWalletClient := &mockWalletServiceClient{
		getWalletsByUserFunc: func(ctx context.Context, in *walletpb.GetWalletsByUserIdRequest, opts ...grpc.CallOption) (*walletpb.GetWalletsByUserIdResponse, error) {
			return &walletpb.GetWalletsByUserIdResponse{Wallets: []*walletpb.Wallet{{Id: "w1"}, {Id: "w2"}}}, nil
		},
	}
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/wallets", h.GetWalletsByUserId)

	req, _ := http.NewRequest("GET", "/api/v1/wallets", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_DeleteWallet_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockWalletClient := &mockWalletServiceClient{
		deleteWalletFunc: func(ctx context.Context, in *walletpb.DeleteWalletRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
			return &emptypb.Empty{}, nil
		},
	}
	h := handler.NewHandler(mockWalletClient, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/wallets/:id", h.DeleteWallet)

	req, _ := http.NewRequest("DELETE", "/api/v1/wallets/w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_CreateExpense_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockExpenseClient := &mockExpenseServiceClient{
		createExpenseFunc: func(ctx context.Context, in *expensepb.CreateExpenseRequest, opts ...grpc.CallOption) (*expensepb.CreateExpenseResponse, error) {
			return &expensepb.CreateExpenseResponse{Expense: &expensepb.Expense{Id: "exp-1", ExpenseName: in.Expense.ExpenseName}}, nil
		},
	}
	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses", h.CreateExpense)

	body, _ := json.Marshal(map[string]interface{}{
		"expense_name": "Lunch", "amount": 25000, "wallet_id": "w-1",
		"category_id": 1, "idempotency_key": "k-1", "date": "2026-06-01",
	})
	req, _ := http.NewRequest("POST", "/api/v1/expenses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_CreateExpense_InternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockExpenseClient := &mockExpenseServiceClient{
		createExpenseFunc: func(ctx context.Context, in *expensepb.CreateExpenseRequest, opts ...grpc.CallOption) (*expensepb.CreateExpenseResponse, error) {
			return nil, status.Error(codes.Internal, "internal server error")
		},
	}
	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses", h.CreateExpense)

	body, _ := json.Marshal(map[string]interface{}{"expense_name": "Test", "amount": 100, "wallet_id": "w-1", "category_id": 1, "idempotency_key": "k-2", "date": "2026-06-01"})
	req, _ := http.NewRequest("POST", "/api/v1/expenses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetAllExpenses_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockExpenseClient := &mockExpenseServiceClient{
		getAllExpensesFunc: func(ctx context.Context, in *expensepb.GetAllExpensesByWalletIdRequest, opts ...grpc.CallOption) (*expensepb.GetAllExpensesResponse, error) {
			return &expensepb.GetAllExpensesResponse{Expenses: []*expensepb.Expense{{Id: "e1"}, {Id: "e2"}}}, nil
		},
	}
	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses", h.GetAllExpenses)

	req, _ := http.NewRequest("GET", "/api/v1/expenses?wallet_id=w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetExpenseByID_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockExpenseClient := &mockExpenseServiceClient{
		getExpenseByIDFunc: func(ctx context.Context, in *expensepb.GetExpenseByIDRequest, opts ...grpc.CallOption) (*expensepb.GetExpenseByIDResponse, error) {
			return &expensepb.GetExpenseByIDResponse{Expense: &expensepb.Expense{Id: in.ExpenseId}}, nil
		},
	}
	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses/:id", h.GetExpenseByID)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/exp-99", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_DeleteExpense_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockExpenseClient := &mockExpenseServiceClient{
		deleteExpenseFunc: func(ctx context.Context, in *expensepb.DeleteExpenseRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
			return &emptypb.Empty{}, nil
		},
	}
	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/:id", h.DeleteExpense)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/exp-99?wallet_id=w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}
