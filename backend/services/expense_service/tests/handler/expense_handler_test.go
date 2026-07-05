package handler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/handler/grpc"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/usecase/dto"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/pb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// ─── Full mock usecase ────────────────────────────────────────────────────────

type mockExpenseUsecase struct {
	createExpenseFunc        func(ctx context.Context, in *dto.Expense) (*dto.CreateExpenseOutput, error)
	updateExpenseFunc        func(ctx context.Context, in *dto.UpdateExpenseInput) (*dto.UpdateExpenseOutput, error)
	deleteExpenseFunc        func(ctx context.Context, in *dto.DeleteExpenseInput) error
	getAllExpensesByWalletFunc func(ctx context.Context, in *dto.GetAllExpensesByWalletIdInput) (*dto.GetAllExpensesOutput, error)
	getAllExpensesByUserFunc  func(ctx context.Context, in *dto.GetAllExpensesByUserIdInput) (*dto.GetAllExpensesOutput, error)
	getExpenseByIdFunc       func(ctx context.Context, in *dto.GetExpenseByIdInput) (*dto.GetExpenseByIdOutput, error)
	createCategoryFunc       func(ctx context.Context, in *dto.ExpenseCategory) (*dto.CreateExpenseCategoryOutput, error)
	updateCategoryFunc       func(ctx context.Context, in *dto.UpdateExpenseCategoryInput) (*dto.UpdateExpenseCategoryOutput, error)
	deleteCategoryFunc       func(ctx context.Context, in *dto.DeleteExpenseCategoryInput) error
	getAllCategoryFunc        func(ctx context.Context, in *dto.GetAllExpensesCategoryInput) (*dto.GetAllExpensesCategoryOutput, error)
}

func (m *mockExpenseUsecase) CreateExpense(ctx context.Context, in *dto.Expense) (*dto.CreateExpenseOutput, error) {
	if m.createExpenseFunc != nil {
		return m.createExpenseFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) UpdateExpense(ctx context.Context, in *dto.UpdateExpenseInput) (*dto.UpdateExpenseOutput, error) {
	if m.updateExpenseFunc != nil {
		return m.updateExpenseFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) DeleteExpense(ctx context.Context, in *dto.DeleteExpenseInput) error {
	if m.deleteExpenseFunc != nil {
		return m.deleteExpenseFunc(ctx, in)
	}
	return nil
}
func (m *mockExpenseUsecase) GetAllExpensesByWalletId(ctx context.Context, in *dto.GetAllExpensesByWalletIdInput) (*dto.GetAllExpensesOutput, error) {
	if m.getAllExpensesByWalletFunc != nil {
		return m.getAllExpensesByWalletFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) GetAllExpensesByUserId(ctx context.Context, in *dto.GetAllExpensesByUserIdInput) (*dto.GetAllExpensesOutput, error) {
	if m.getAllExpensesByUserFunc != nil {
		return m.getAllExpensesByUserFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) GetExpenseById(ctx context.Context, in *dto.GetExpenseByIdInput) (*dto.GetExpenseByIdOutput, error) {
	if m.getExpenseByIdFunc != nil {
		return m.getExpenseByIdFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) CreateExpenseCategory(ctx context.Context, in *dto.ExpenseCategory) (*dto.CreateExpenseCategoryOutput, error) {
	if m.createCategoryFunc != nil {
		return m.createCategoryFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) UpdateExpenseCategory(ctx context.Context, in *dto.UpdateExpenseCategoryInput) (*dto.UpdateExpenseCategoryOutput, error) {
	if m.updateCategoryFunc != nil {
		return m.updateCategoryFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockExpenseUsecase) DeleteExpenseCategory(ctx context.Context, in *dto.DeleteExpenseCategoryInput) error {
	if m.deleteCategoryFunc != nil {
		return m.deleteCategoryFunc(ctx, in)
	}
	return nil
}
func (m *mockExpenseUsecase) GetAllExpensesCategory(ctx context.Context, in *dto.GetAllExpensesCategoryInput) (*dto.GetAllExpensesCategoryOutput, error) {
	if m.getAllCategoryFunc != nil {
		return m.getAllCategoryFunc(ctx, in)
	}
	return nil, nil
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestExpenseServer_CreateExpense(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		createExpenseFunc: func(ctx context.Context, in *dto.Expense) (*dto.CreateExpenseOutput, error) {
			return &dto.CreateExpenseOutput{Expense: &dto.Expense{
				ID: "exp-123", ExpenseName: in.ExpenseName, Amount: in.Amount,
			}}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.CreateExpenseRequest{Expense: &pb.Expense{
		ExpenseName: "Groceries", UserId: "u-1", WalletId: "w-1", Amount: 25000, IdempotencyKey: "k-1",
	}}
	res, err := server.CreateExpense(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateExpense failed: %v", err)
	}
	if res.Expense.ExpenseName != "Groceries" {
		t.Errorf("expected 'Groceries', got '%s'", res.Expense.ExpenseName)
	}
}

func TestExpenseServer_UpdateExpense(t *testing.T) {
	called := false
	mockUC := &mockExpenseUsecase{
		updateExpenseFunc: func(ctx context.Context, in *dto.UpdateExpenseInput) (*dto.UpdateExpenseOutput, error) {
			called = true
			return &dto.UpdateExpenseOutput{Expense: &dto.Expense{ID: in.Expense.ID, ExpenseName: in.Expense.ExpenseName}}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.UpdateExpenseRequest{
		Expense:    &pb.Expense{Id: "exp-1", ExpenseName: "Updated"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"expense_name"}},
	}
	res, err := server.UpdateExpense(context.Background(), req)
	if err != nil {
		t.Fatalf("UpdateExpense failed: %v", err)
	}
	if !called {
		t.Error("expected usecase UpdateExpense to be called")
	}
	if res.Expense.ExpenseName != "Updated" {
		t.Errorf("expected 'Updated', got '%s'", res.Expense.ExpenseName)
	}
}

func TestExpenseServer_DeleteExpense(t *testing.T) {
	called := false
	mockUC := &mockExpenseUsecase{
		deleteExpenseFunc: func(ctx context.Context, in *dto.DeleteExpenseInput) error {
			called = true
			return nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	_, err := server.DeleteExpense(context.Background(), &pb.DeleteExpenseRequest{ExpenseId: "exp-1", UserId: "u-1"})
	if err != nil {
		t.Fatalf("DeleteExpense failed: %v", err)
	}
	if !called {
		t.Error("expected usecase DeleteExpense to be called")
	}
}

func TestExpenseServer_GetAllExpensesByWalletId(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getAllExpensesByWalletFunc: func(ctx context.Context, in *dto.GetAllExpensesByWalletIdInput) (*dto.GetAllExpensesOutput, error) {
			return &dto.GetAllExpensesOutput{
				Expenses: []*dto.Expense{{ID: "e1"}, {ID: "e2"}},
			}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetAllExpensesByWalletId(context.Background(), &pb.GetAllExpensesByWalletIdRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("GetAllExpensesByWalletId failed: %v", err)
	}
	if len(res.Expenses) != 2 {
		t.Errorf("expected 2 expenses, got %d", len(res.Expenses))
	}
}

func TestExpenseServer_GetAllExpensesByUserId(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getAllExpensesByUserFunc: func(ctx context.Context, in *dto.GetAllExpensesByUserIdInput) (*dto.GetAllExpensesOutput, error) {
			return &dto.GetAllExpensesOutput{Expenses: []*dto.Expense{{ID: "e3"}}}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetAllExpensesByUserId(context.Background(), &pb.GetAllExpensesByUserIdRequest{UserId: "u-1"})
	if err != nil {
		t.Fatalf("GetAllExpensesByUserId failed: %v", err)
	}
	if len(res.Expenses) != 1 {
		t.Errorf("expected 1 expense, got %d", len(res.Expenses))
	}
}

func TestExpenseServer_GetExpenseByID(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getExpenseByIdFunc: func(ctx context.Context, in *dto.GetExpenseByIdInput) (*dto.GetExpenseByIdOutput, error) {
			return &dto.GetExpenseByIdOutput{Expense: &dto.Expense{ID: in.ExpenseID, ExpenseName: "Found"}}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetExpenseByID(context.Background(), &pb.GetExpenseByIDRequest{ExpenseId: "exp-99"})
	if err != nil {
		t.Fatalf("GetExpenseByID failed: %v", err)
	}
	if res.Expense.ExpenseName != "Found" {
		t.Errorf("expected 'Found', got '%s'", res.Expense.ExpenseName)
	}
}

func TestExpenseServer_CreateExpenseCategory(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		createCategoryFunc: func(ctx context.Context, in *dto.ExpenseCategory) (*dto.CreateExpenseCategoryOutput, error) {
			return &dto.CreateExpenseCategoryOutput{ExpenseCategory: &dto.ExpenseCategory{Name: in.Name}}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.CreateExpenseCategoryRequest{ExpenseCategory: &pb.ExpenseCategory{Name: "Food", UserId: "u-1"}}
	res, err := server.CreateExpenseCategory(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateExpenseCategory failed: %v", err)
	}
	if res.ExpenseCategory.Name != "Food" {
		t.Errorf("expected 'Food', got '%s'", res.ExpenseCategory.Name)
	}
}

func TestExpenseServer_UpdateExpenseCategory(t *testing.T) {
	called := false
	mockUC := &mockExpenseUsecase{
		updateCategoryFunc: func(ctx context.Context, in *dto.UpdateExpenseCategoryInput) (*dto.UpdateExpenseCategoryOutput, error) {
			called = true
			return &dto.UpdateExpenseCategoryOutput{ExpenseCategory: &dto.ExpenseCategory{Name: in.ExpenseCategory.Name}}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.UpdateExpenseCategoryRequest{
		ExpenseCategory: &pb.ExpenseCategory{Id: 1, Name: "Transport"},
		UpdateMask:      &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}
	res, err := server.UpdateExpenseCategory(context.Background(), req)
	if err != nil {
		t.Fatalf("UpdateExpenseCategory failed: %v", err)
	}
	if !called {
		t.Error("expected usecase to be called")
	}
	if res.ExpenseCategory.Name != "Transport" {
		t.Errorf("expected 'Transport', got '%s'", res.ExpenseCategory.Name)
	}
}

func TestExpenseServer_DeleteExpenseCategory(t *testing.T) {
	called := false
	mockUC := &mockExpenseUsecase{
		deleteCategoryFunc: func(ctx context.Context, in *dto.DeleteExpenseCategoryInput) error {
			called = true
			return nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	_, err := server.DeleteExpenseCategory(context.Background(), &pb.DeleteExpenseCategoryRequest{Id: 1, UserId: "u-1"})
	if err != nil {
		t.Fatalf("DeleteExpenseCategory failed: %v", err)
	}
	if !called {
		t.Error("expected usecase DeleteExpenseCategory to be called")
	}
}

func TestExpenseServer_GetAllExpensesCategory(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getAllCategoryFunc: func(ctx context.Context, in *dto.GetAllExpensesCategoryInput) (*dto.GetAllExpensesCategoryOutput, error) {
			return &dto.GetAllExpensesCategoryOutput{
				ExpenseCategories: []*dto.ExpenseCategory{{Name: "Food"}, {Name: "Transport"}},
			}, nil
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetAllExpensesCategory(context.Background(), &pb.GetAllExpensesCategoryRequest{UserId: "u-1"})
	if err != nil {
		t.Fatalf("GetAllExpensesCategory failed: %v", err)
	}
	if len(res.ExpenseCategories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(res.ExpenseCategories))
	}
}

// ─── Error-path tests ─────────────────────────────────────────────────────────

func TestExpenseServer_CreateExpense_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		createExpenseFunc: func(ctx context.Context, in *dto.Expense) (*dto.CreateExpenseOutput, error) {
			return nil, errors.New("db: connection refused")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.CreateExpenseRequest{Expense: &pb.Expense{
		ExpenseName: "Groceries", UserId: "u-1", WalletId: "w-1", Amount: 25000, IdempotencyKey: "k-err",
	}}
	res, err := server.CreateExpense(context.Background(), req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response on error, got non-nil")
	}
}

func TestExpenseServer_UpdateExpense_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		updateExpenseFunc: func(ctx context.Context, in *dto.UpdateExpenseInput) (*dto.UpdateExpenseOutput, error) {
			return nil, errors.New("update failed")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.UpdateExpenseRequest{
		Expense:    &pb.Expense{Id: "exp-1", ExpenseName: "Updated"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"expense_name"}},
	}
	res, err := server.UpdateExpense(context.Background(), req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_DeleteExpense_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		deleteExpenseFunc: func(ctx context.Context, in *dto.DeleteExpenseInput) error {
			return errors.New("delete failed")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.DeleteExpense(context.Background(), &pb.DeleteExpenseRequest{ExpenseId: "exp-1", UserId: "u-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_GetAllExpensesByWalletId_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getAllExpensesByWalletFunc: func(ctx context.Context, in *dto.GetAllExpensesByWalletIdInput) (*dto.GetAllExpensesOutput, error) {
			return nil, errors.New("wallet not found")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetAllExpensesByWalletId(context.Background(), &pb.GetAllExpensesByWalletIdRequest{WalletId: "w-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_GetAllExpensesByUserId_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getAllExpensesByUserFunc: func(ctx context.Context, in *dto.GetAllExpensesByUserIdInput) (*dto.GetAllExpensesOutput, error) {
			return nil, errors.New("user not found")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetAllExpensesByUserId(context.Background(), &pb.GetAllExpensesByUserIdRequest{UserId: "u-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_GetExpenseByID_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getExpenseByIdFunc: func(ctx context.Context, in *dto.GetExpenseByIdInput) (*dto.GetExpenseByIdOutput, error) {
			return nil, errors.New("expense not found")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetExpenseByID(context.Background(), &pb.GetExpenseByIDRequest{ExpenseId: "exp-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_CreateExpenseCategory_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		createCategoryFunc: func(ctx context.Context, in *dto.ExpenseCategory) (*dto.CreateExpenseCategoryOutput, error) {
			return nil, errors.New("category already exists")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.CreateExpenseCategoryRequest{ExpenseCategory: &pb.ExpenseCategory{Name: "Food", UserId: "u-1"}}
	res, err := server.CreateExpenseCategory(context.Background(), req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_UpdateExpenseCategory_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		updateCategoryFunc: func(ctx context.Context, in *dto.UpdateExpenseCategoryInput) (*dto.UpdateExpenseCategoryOutput, error) {
			return nil, errors.New("category not found")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	req := &pb.UpdateExpenseCategoryRequest{
		ExpenseCategory: &pb.ExpenseCategory{Id: 99, Name: "Transport"},
		UpdateMask:      &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}
	res, err := server.UpdateExpenseCategory(context.Background(), req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_DeleteExpenseCategory_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		deleteCategoryFunc: func(ctx context.Context, in *dto.DeleteExpenseCategoryInput) error {
			return errors.New("category not found")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.DeleteExpenseCategory(context.Background(), &pb.DeleteExpenseCategoryRequest{Id: 99, UserId: "u-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}

func TestExpenseServer_GetAllExpensesCategory_Error(t *testing.T) {
	mockUC := &mockExpenseUsecase{
		getAllCategoryFunc: func(ctx context.Context, in *dto.GetAllExpensesCategoryInput) (*dto.GetAllExpensesCategoryOutput, error) {
			return nil, errors.New("db error")
		},
	}
	server := grpc.NewExpenseServer(mockUC)
	res, err := server.GetAllExpensesCategory(context.Background(), &pb.GetAllExpensesCategoryRequest{UserId: "u-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil response, got non-nil")
	}
}
