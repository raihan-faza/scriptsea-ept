package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/internal/handler"
	expensepb "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/pb/expense_service"
	mocks "github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/tests/mocks"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestGateway_CreateExpense_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/expenses", h.CreateExpense)

	req, _ := http.NewRequest("POST", "/api/v1/expenses", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_CreateExpense_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses", h.CreateExpense)

	req, _ := http.NewRequest("POST", "/api/v1/expenses", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_CreateExpense_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses", h.CreateExpense)

	body, _ := json.Marshal(map[string]interface{}{"expense_name": "Lunch"})
	req, _ := http.NewRequest("POST", "/api/v1/expenses", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_UpdateExpense_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		UpdateExpense(gomock.Any(), gomock.Any()).
		Return(&expensepb.UpdateExpenseResponse{
			Expense: &expensepb.Expense{Id: "exp-1", ExpenseName: "Updated Lunch"},
		}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/:id", h.UpdateExpense)

	body, _ := json.Marshal(map[string]interface{}{"expense_name": "Updated Lunch"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/exp-1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_UpdateExpense_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.PUT("/api/v1/expenses/:id", h.UpdateExpense)

	req, _ := http.NewRequest("PUT", "/api/v1/expenses/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_UpdateExpense_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/", h.UpdateExpense)

	body, _ := json.Marshal(map[string]interface{}{"expense_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateExpense_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/:id", h.UpdateExpense)

	req, _ := http.NewRequest("PUT", "/api/v1/expenses/exp-1", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateExpense_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/:id", h.UpdateExpense)

	body, _ := json.Marshal(map[string]interface{}{"expense_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/exp-1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteExpense_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.DELETE("/api/v1/expenses/:id", h.DeleteExpense)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_DeleteExpense_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/", h.DeleteExpense)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteExpense_MissingWalletID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/:id", h.DeleteExpense)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/exp-1", nil) // no ?wallet_id=
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteExpense_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/:id", h.DeleteExpense)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/exp-1?wallet_id=w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetAllExpenses_Success_NoWalletID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		GetAllExpensesByUserId(gomock.Any(), &expensepb.GetAllExpensesByUserIdRequest{UserId: "user-1"}).
		Return(&expensepb.GetAllExpensesResponse{Expenses: []*expensepb.Expense{{Id: "exp-100"}}}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses", h.GetAllExpenses)

	req, _ := http.NewRequest("GET", "/api/v1/expenses", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetAllExpenses_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/expenses", h.GetAllExpenses)

	req, _ := http.NewRequest("GET", "/api/v1/expenses", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_GetAllExpenses_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses", h.GetAllExpenses)

	req, _ := http.NewRequest("GET", "/api/v1/expenses?wallet_id=w-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_CreateExpenseCategory_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		CreateExpenseCategory(gomock.Any(), gomock.Any()).
		Return(&expensepb.CreateExpenseCategoryResponse{
			ExpenseCategory: &expensepb.ExpenseCategory{Id: 1, Name: "Logistics"},
		}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses/categories", h.CreateExpenseCategory)

	body, _ := json.Marshal(map[string]interface{}{"category_name": "Logistics"})
	req, _ := http.NewRequest("POST", "/api/v1/expenses/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}
}

func TestGateway_CreateExpenseCategory_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/api/v1/expenses/categories", h.CreateExpenseCategory)

	req, _ := http.NewRequest("POST", "/api/v1/expenses/categories", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_CreateExpenseCategory_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses/categories", h.CreateExpenseCategory)

	req, _ := http.NewRequest("POST", "/api/v1/expenses/categories", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_CreateExpenseCategory_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.POST("/api/v1/expenses/categories", h.CreateExpenseCategory)

	body, _ := json.Marshal(map[string]interface{}{"category_name": "Logistics"})
	req, _ := http.NewRequest("POST", "/api/v1/expenses/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_UpdateExpenseCategory_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		UpdateExpenseCategory(gomock.Any(), gomock.Any()).
		Return(&expensepb.UpdateExpenseCategoryResponse{
			ExpenseCategory: &expensepb.ExpenseCategory{Id: 12, Name: "Updated Logistics"},
		}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/categories/:id", h.UpdateExpenseCategory)

	body, _ := json.Marshal(map[string]interface{}{"category_name": "Updated Logistics"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/categories/12", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_UpdateExpenseCategory_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.PUT("/api/v1/expenses/categories/:id", h.UpdateExpenseCategory)

	req, _ := http.NewRequest("PUT", "/api/v1/expenses/categories/12", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_UpdateExpenseCategory_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/categories/", h.UpdateExpenseCategory)

	body, _ := json.Marshal(map[string]interface{}{"category_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/categories/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateExpenseCategory_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/categories/:id", h.UpdateExpenseCategory)

	body, _ := json.Marshal(map[string]interface{}{"category_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/categories/invalid", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateExpenseCategory_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/categories/:id", h.UpdateExpenseCategory)

	req, _ := http.NewRequest("PUT", "/api/v1/expenses/categories/12", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_UpdateExpenseCategory_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.PUT("/api/v1/expenses/categories/:id", h.UpdateExpenseCategory)

	body, _ := json.Marshal(map[string]interface{}{"category_name": "Updated"})
	req, _ := http.NewRequest("PUT", "/api/v1/expenses/categories/12", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_DeleteExpenseCategory_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		DeleteExpenseCategory(gomock.Any(), &expensepb.DeleteExpenseCategoryRequest{Id: 12, UserId: "user-1"}).
		Return(&emptypb.Empty{}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/categories/:id", h.DeleteExpenseCategory)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/categories/12", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGateway_DeleteExpenseCategory_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.DELETE("/api/v1/expenses/categories/:id", h.DeleteExpenseCategory)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/categories/12", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_DeleteExpenseCategory_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/categories/", h.DeleteExpenseCategory)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/categories/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteExpenseCategory_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/categories/:id", h.DeleteExpenseCategory)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/categories/invalid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_DeleteExpenseCategory_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.DELETE("/api/v1/expenses/categories/:id", h.DeleteExpenseCategory)

	req, _ := http.NewRequest("DELETE", "/api/v1/expenses/categories/12", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetAllExpensesCategory_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		GetAllExpensesCategory(gomock.Any(), gomock.Any()).
		Return(&expensepb.GetAllExpensesCategoryResponse{
			ExpenseCategories: []*expensepb.ExpenseCategory{
				{Id: 1, Name: "Category A"},
			},
		}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses/categories", h.GetAllExpensesCategory)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/categories", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestGateway_GetAllExpensesCategory_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/expenses/categories", h.GetAllExpensesCategory)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/categories", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_GetAllExpensesCategory_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses/categories", h.GetAllExpensesCategory)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/categories", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetExpenseByID_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/api/v1/expenses/:id", h.GetExpenseByID)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGateway_GetExpenseByID_MissingID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses/", h.GetExpenseByID)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGateway_GetExpenseByID_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewHandler(nil, nil, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses/:id", h.GetExpenseByID)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGateway_GetExpenseByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockExpenseClient := mocks.NewMockExpenseServiceClient(ctrl)
	mockExpenseClient.EXPECT().
		GetExpenseByID(gomock.Any(), &expensepb.GetExpenseByIDRequest{ExpenseId: "exp-1"}).
		Return(&expensepb.GetExpenseByIDResponse{Expense: nil}, nil)

	h := handler.NewHandler(nil, mockExpenseClient, nil, nil, nil)
	r := ginWithUserID("user-1")
	r.GET("/api/v1/expenses/:id", h.GetExpenseByID)

	req, _ := http.NewRequest("GET", "/api/v1/expenses/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}
