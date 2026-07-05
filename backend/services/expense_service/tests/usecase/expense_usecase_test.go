package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/db"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/model"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/repository"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/usecase"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/usecase/dto"
	walletPb "github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/pb/wallet_service"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ─── mock wallet gRPC client ──────────────────────────────────────────────────

type mockWalletServiceClient struct {
	walletPb.WalletServiceClient
	validateFunc func(ctx context.Context, in *walletPb.ValidateAndDeductBalanceRequest) (*emptypb.Empty, error)
	refundFunc   func(ctx context.Context, in *walletPb.RefundWalletMemberBalanceRequest) (*emptypb.Empty, error)
}

func (m *mockWalletServiceClient) ValidateAndDeductBalance(ctx context.Context, in *walletPb.ValidateAndDeductBalanceRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	if m.validateFunc != nil {
		return m.validateFunc(ctx, in)
	}
	return &emptypb.Empty{}, nil
}

func (m *mockWalletServiceClient) RefundWalletMemberBalance(ctx context.Context, in *walletPb.RefundWalletMemberBalanceRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	if m.refundFunc != nil {
		return m.refundFunc(ctx, in)
	}
	return &emptypb.Empty{}, nil
}

// ─── setup ───────────────────────────────────────────────────────────────────

func setupExpenseUsecase(t *testing.T) (usecase.ExpenseUsecase, repository.ExpenseRepository, *mockWalletServiceClient) {
	t.Helper()
	dbConn, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	if err = dbConn.AutoMigrate(&model.ExpenseCategory{}, &model.Expense{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}
	expenseRepo := repository.NewExpenseRepository(dbConn)
	txManager := db.NewTxManager(dbConn)
	mockWallet := &mockWalletServiceClient{}
	uc := usecase.NewExpenseUsecase(expenseRepo, txManager, mockWallet)
	return uc, expenseRepo, mockWallet
}

// ─── Create / Get ─────────────────────────────────────────────────────────────

func TestExpenseUsecase_CreateExpense(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "user-uuid-123")

	cat := &model.ExpenseCategory{Name: "Food"}
	_ = repo.CreateExpenseCategory(ctx, cat)

	input := &dto.Expense{
		ExpenseName:    "Dinner",
		Amount:         50000,
		UserID:         "user-uuid-123",
		WalletID:       "wallet-uuid-123",
		CategoryID:     uint64(cat.ID),
		IdempotencyKey: "test-idem-key",
		Date:           time.Now(),
	}

	out, err := uc.CreateExpense(ctx, input)
	if err != nil {
		t.Fatalf("CreateExpense failed: %v", err)
	}
	if out.Expense.ExpenseName != "Dinner" {
		t.Errorf("expected expense name 'Dinner', got '%s'", out.Expense.ExpenseName)
	}
}

func TestExpenseUsecase_GetExpenseById(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.Background()

	expense := &model.Expense{
		Id:             "exp-xyz",
		ExpenseName:    "Office Supplies",
		Amount:         20000,
		UserId:         "user-1",
		WalletId:       "wallet-1",
		IdempotencyKey: "idem-abc",
	}
	_ = repo.CreateExpense(ctx, expense)

	out, err := uc.GetExpenseById(ctx, &dto.GetExpenseByIdInput{ExpenseID: "exp-xyz"})
	if err != nil {
		t.Fatalf("GetExpenseById failed: %v", err)
	}
	if out.Expense.ID != "exp-xyz" {
		t.Errorf("expected ID 'exp-xyz', got '%s'", out.Expense.ID)
	}
}

// ─── Update / Delete ──────────────────────────────────────────────────────────

func TestExpenseUsecase_UpdateExpense(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	// UpdateExpense reads user_id from context
	ctx := context.WithValue(context.Background(), "user_id", "u-1")

	expense := &model.Expense{
		Id: "exp-upd", ExpenseName: "Old Name", Amount: 1000,
		UserId: "u-1", WalletId: "w-1", IdempotencyKey: "idem-upd",
	}
	_ = repo.CreateExpense(ctx, expense)

	out, err := uc.UpdateExpense(ctx, &dto.UpdateExpenseInput{
		Expense:    dto.Expense{ID: "exp-upd", ExpenseName: "New Name", UserID: "u-1"},
		UpdateMask: []string{"expense_name"},
	})
	if err != nil {
		t.Fatalf("UpdateExpense failed: %v", err)
	}
	if out.Expense.ExpenseName != "New Name" {
		t.Errorf("expected 'New Name', got '%s'", out.Expense.ExpenseName)
	}
}

func TestExpenseUsecase_DeleteExpense(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	// DeleteExpense reads user_id from context
	ctx := context.WithValue(context.Background(), "user_id", "u-del")

	expense := &model.Expense{
		Id: "exp-del", ExpenseName: "To Delete", Amount: 500,
		UserId: "u-del", WalletId: "w-del", IdempotencyKey: "idem-del",
	}
	_ = repo.CreateExpense(ctx, expense)

	err := uc.DeleteExpense(ctx, &dto.DeleteExpenseInput{ExpenseId: "exp-del", UserId: "u-del"})
	if err != nil {
		t.Fatalf("DeleteExpense failed: %v", err)
	}

	_, fetchErr := repo.GetExpenseByID(ctx, "exp-del")
	if fetchErr == nil {
		t.Error("expected expense to be deleted")
	}
}

// ─── Categories ───────────────────────────────────────────────────────────────

func TestExpenseUsecase_CreateExpenseCategory(t *testing.T) {
	uc, _, _ := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "u-cat")

	out, err := uc.CreateExpenseCategory(ctx, &dto.ExpenseCategory{
		UserID: "u-cat", Name: "Entertainment", Description: "Movies",
	})
	if err != nil {
		t.Fatalf("CreateExpenseCategory failed: %v", err)
	}
	if out.ExpenseCategory.Name != "Entertainment" {
		t.Errorf("expected 'Entertainment', got '%s'", out.ExpenseCategory.Name)
	}
}

func TestExpenseUsecase_UpdateExpenseCategory(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "u-1")

	cat := &model.ExpenseCategory{Name: "Food"}
	_ = repo.CreateExpenseCategory(ctx, cat)

	out, err := uc.UpdateExpenseCategory(ctx, &dto.UpdateExpenseCategoryInput{
		ExpenseCategory: dto.ExpenseCategory{ID: uint(cat.ID), Name: "Groceries"},
		UpdateMask:      []string{"name"},
	})
	if err != nil {
		t.Fatalf("UpdateExpenseCategory failed: %v", err)
	}
	if out.ExpenseCategory.Name != "Groceries" {
		t.Errorf("expected 'Groceries', got '%s'", out.ExpenseCategory.Name)
	}
}

func TestExpenseUsecase_DeleteExpenseCategory(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "u-1")

	cat := &model.ExpenseCategory{Name: "Temp"}
	_ = repo.CreateExpenseCategory(ctx, cat)

	err := uc.DeleteExpenseCategory(ctx, &dto.DeleteExpenseCategoryInput{ID: uint(cat.ID), UserID: "u-1"})
	if err != nil {
		t.Fatalf("DeleteExpenseCategory failed: %v", err)
	}

	_, fetchErr := repo.GetExpenseCategoryByID(ctx, cat.ID)
	if fetchErr == nil {
		t.Error("expected category to be deleted")
	}
}

// ─── List ─────────────────────────────────────────────────────────────────────

func TestExpenseUsecase_GetAllExpensesByWalletId(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.Background()

	_ = repo.CreateExpense(ctx, &model.Expense{Id: "e-w1", ExpenseName: "A", WalletId: "w-list", UserId: "u-1", IdempotencyKey: "k1"})
	_ = repo.CreateExpense(ctx, &model.Expense{Id: "e-w2", ExpenseName: "B", WalletId: "w-list", UserId: "u-1", IdempotencyKey: "k2"})

	out, err := uc.GetAllExpensesByWalletId(ctx, &dto.GetAllExpensesByWalletIdInput{WalletID: "w-list"})
	if err != nil {
		t.Fatalf("GetAllExpensesByWalletId failed: %v", err)
	}
	if len(out.Expenses) != 2 {
		t.Errorf("expected 2 expenses, got %d", len(out.Expenses))
	}
}

func TestExpenseUsecase_GetAllExpensesByUserId(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.Background()

	_ = repo.CreateExpense(ctx, &model.Expense{Id: "e-u1", ExpenseName: "X", WalletId: "w-1", UserId: "u-list", IdempotencyKey: "kx"})

	out, err := uc.GetAllExpensesByUserId(ctx, &dto.GetAllExpensesByUserIdInput{UserID: "u-list"})
	if err != nil {
		t.Fatalf("GetAllExpensesByUserId failed: %v", err)
	}
	if len(out.Expenses) != 1 {
		t.Errorf("expected 1 expense, got %d", len(out.Expenses))
	}
}

func TestExpenseUsecase_GetAllExpensesCategory(t *testing.T) {
	uc, repo, _ := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "u-cats")

	uCats := "u-cats"
	_ = repo.CreateExpenseCategory(ctx, &model.ExpenseCategory{UserId: &uCats, Name: "C1"})
	_ = repo.CreateExpenseCategory(ctx, &model.ExpenseCategory{UserId: &uCats, Name: "C2"})

	out, err := uc.GetAllExpensesCategory(ctx, &dto.GetAllExpensesCategoryInput{UserID: "u-cats"})
	if err != nil {
		t.Fatalf("GetAllExpensesCategory failed: %v", err)
	}
	if len(out.ExpenseCategories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(out.ExpenseCategories))
	}
}

func TestExpenseUsecase_UpdateExpense_RollbackOnFailure(t *testing.T) {
	uc, repo, mockWallet := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "u-1")

	expense := &model.Expense{
		Id: "exp-upd-fail", ExpenseName: "Original Name", Amount: 1000,
		UserId: "u-1", WalletId: "w-1", IdempotencyKey: "idem-upd-fail",
	}
	_ = repo.CreateExpense(ctx, expense)

	// Mock RefundWalletMemberBalance to fail
	mockWallet.refundFunc = func(ctx context.Context, in *walletPb.RefundWalletMemberBalanceRequest) (*emptypb.Empty, error) {
		return nil, gorm.ErrInvalidDB
	}

	_, err := uc.UpdateExpense(ctx, &dto.UpdateExpenseInput{
		Expense:    dto.Expense{ID: "exp-upd-fail", ExpenseName: "New Name", UserID: "u-1"},
		UpdateMask: []string{"expense_name"},
	})
	if err == nil {
		t.Fatal("expected UpdateExpense to fail when wallet service fails")
	}

	// Verify that the expense name was reverted back to "Original Name"
	reverted, fetchErr := repo.GetExpenseByID(ctx, "exp-upd-fail")
	if fetchErr != nil {
		t.Fatalf("failed to fetch expense: %v", fetchErr)
	}
	if reverted.ExpenseName != "Original Name" {
		t.Errorf("expected name to be reverted to 'Original Name', got '%s'", reverted.ExpenseName)
	}
}

func TestExpenseUsecase_DeleteExpense_RollbackOnFailure(t *testing.T) {
	uc, repo, mockWallet := setupExpenseUsecase(t)
	ctx := context.WithValue(context.Background(), "user_id", "u-del-fail")

	expense := &model.Expense{
		Id: "exp-del-fail", ExpenseName: "Original Name", Amount: 1000, Status: "completed",
		UserId: "u-del-fail", WalletId: "w-1", IdempotencyKey: "idem-del-fail",
	}
	_ = repo.CreateExpense(ctx, expense)

	// Mock RefundWalletMemberBalance to fail
	mockWallet.refundFunc = func(ctx context.Context, in *walletPb.RefundWalletMemberBalanceRequest) (*emptypb.Empty, error) {
		return nil, gorm.ErrInvalidDB
	}

	err := uc.DeleteExpense(ctx, &dto.DeleteExpenseInput{ExpenseId: "exp-del-fail", UserId: "u-del-fail"})
	if err == nil {
		t.Fatal("expected DeleteExpense to fail when wallet service fails")
	}

	// Verify that the expense was recreated/restored in the database
	reverted, fetchErr := repo.GetExpenseByID(ctx, "exp-del-fail")
	if fetchErr != nil {
		t.Fatalf("expected deleted expense to be restored: %v", fetchErr)
	}
	if reverted.ExpenseName != "Original Name" {
		t.Errorf("expected restored name to be 'Original Name', got '%s'", reverted.ExpenseName)
	}
}
