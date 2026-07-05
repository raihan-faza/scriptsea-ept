package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/model"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	if err = db.AutoMigrate(&model.ExpenseCategory{}, &model.Expense{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}
	return db
}

// ─── Expense CRUD ─────────────────────────────────────────────────────────────

func TestExpenseRepository_CreateAndGetExpense(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	cat := &model.ExpenseCategory{Name: "Food", Description: "Groceries"}
	_ = repo.CreateExpenseCategory(ctx, cat)

	expense := &model.Expense{
		Id: "exp-1", ExpenseName: "Lunch", ExpenseDetails: "Noodles",
		UserId: "user-1", WalletId: "wallet-1", CategoryId: cat.ID,
		Amount: 15000, Status: "SUCCESS", Date: time.Now(),
		IdempotencyKey: "idem-key-1",
		ExpenseItems:   model.ExpenseItems{{ItemName: "Noodles", ItemQuantity: 1, TotalPrice: 15000}},
	}
	if err := repo.CreateExpense(ctx, expense); err != nil {
		t.Fatalf("failed to create expense: %v", err)
	}

	fetched, err := repo.GetExpenseByID(ctx, "exp-1")
	if err != nil {
		t.Fatalf("failed to get expense: %v", err)
	}
	if fetched.ExpenseName != "Lunch" {
		t.Errorf("expected 'Lunch', got '%s'", fetched.ExpenseName)
	}
}

func TestExpenseRepository_UpdateExpense(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	expense := &model.Expense{
		Id: "exp-upd", ExpenseName: "Old", UserId: "u1",
		WalletId: "w1", IdempotencyKey: "k-upd",
	}
	_ = repo.CreateExpense(ctx, expense)

	expense.ExpenseName = "Updated"
	if err := repo.UpdateExpense(ctx, expense); err != nil {
		t.Fatalf("UpdateExpense failed: %v", err)
	}
	fetched, _ := repo.GetExpenseByID(ctx, "exp-upd")
	if fetched.ExpenseName != "Updated" {
		t.Errorf("expected 'Updated', got '%s'", fetched.ExpenseName)
	}
}

func TestExpenseRepository_DeleteExpense(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	expense := &model.Expense{Id: "exp-del", ExpenseName: "To Delete", UserId: "u1", WalletId: "w1", IdempotencyKey: "k-del"}
	_ = repo.CreateExpense(ctx, expense)

	if err := repo.DeleteExpense(ctx, expense); err != nil {
		t.Fatalf("DeleteExpense failed: %v", err)
	}
	_, err := repo.GetExpenseByID(ctx, "exp-del")
	if err == nil {
		t.Error("expected expense to be deleted")
	}
}

func TestExpenseRepository_GetExpenseByIdempotencyKey(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	expense := &model.Expense{Id: "exp-idem", ExpenseName: "Idem", UserId: "u1", WalletId: "w1", IdempotencyKey: "idem-unique"}
	_ = repo.CreateExpense(ctx, expense)

	fetched, err := repo.GetExpenseByIdempotencyKey(ctx, "idem-unique")
	if err != nil {
		t.Fatalf("GetExpenseByIdempotencyKey failed: %v", err)
	}
	if fetched.Id != "exp-idem" {
		t.Errorf("expected id 'exp-idem', got '%s'", fetched.Id)
	}
}

func TestExpenseRepository_GetAllExpensesByWalletId(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	_ = repo.CreateExpense(ctx, &model.Expense{Id: "e1", WalletId: "w-list", UserId: "u1", IdempotencyKey: "k1"})
	_ = repo.CreateExpense(ctx, &model.Expense{Id: "e2", WalletId: "w-list", UserId: "u1", IdempotencyKey: "k2"})
	_ = repo.CreateExpense(ctx, &model.Expense{Id: "e3", WalletId: "other", UserId: "u1", IdempotencyKey: "k3"})

	expenses, err := repo.GetAllExpensesByWalletId(ctx, "w-list")
	if err != nil {
		t.Fatalf("GetAllExpensesByWalletId failed: %v", err)
	}
	if len(expenses) != 2 {
		t.Errorf("expected 2 expenses, got %d", len(expenses))
	}
}

func TestExpenseRepository_GetAllExpensesByUserId(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	_ = repo.CreateExpense(ctx, &model.Expense{Id: "eu1", WalletId: "w1", UserId: "u-list", IdempotencyKey: "ku1"})
	_ = repo.CreateExpense(ctx, &model.Expense{Id: "eu2", WalletId: "w1", UserId: "u-list", IdempotencyKey: "ku2"})

	expenses, err := repo.GetAllExpensesByUserId(ctx, "u-list")
	if err != nil {
		t.Fatalf("GetAllExpensesByUserId failed: %v", err)
	}
	if len(expenses) != 2 {
		t.Errorf("expected 2 expenses, got %d", len(expenses))
	}
}

func TestExpenseRepository_UpdateExpenseStatusToSuccess(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	expense := &model.Expense{Id: "exp-status", ExpenseName: "Pending", UserId: "u1", WalletId: "w1", IdempotencyKey: "k-st", Status: "PENDING"}
	_ = repo.CreateExpense(ctx, expense)

	if err := repo.UpdateExpenseStatusToSuccess(ctx, "exp-status"); err != nil {
		t.Fatalf("UpdateExpenseStatusToSuccess failed: %v", err)
	}
	fetched, _ := repo.GetExpenseByID(ctx, "exp-status")
	if fetched.Status != "completed" {
		t.Errorf("expected status 'completed', got '%s'", fetched.Status)
	}
}

// ─── Category CRUD ────────────────────────────────────────────────────────────

func TestExpenseRepository_CreateAndGetCategory(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	cat := &model.ExpenseCategory{Name: "Entertainment", Description: "Movies and games"}
	if err := repo.CreateExpenseCategory(ctx, cat); err != nil {
		t.Fatalf("failed to create category: %v", err)
	}

	fetched, err := repo.GetExpenseCategoryByID(ctx, cat.ID)
	if err != nil {
		t.Fatalf("failed to get category: %v", err)
	}
	if fetched.Name != "Entertainment" {
		t.Errorf("expected 'Entertainment', got '%s'", fetched.Name)
	}
}

func TestExpenseRepository_UpdateExpenseCategory(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	cat := &model.ExpenseCategory{Name: "Food"}
	_ = repo.CreateExpenseCategory(ctx, cat)

	cat.Name = "Groceries"
	if err := repo.UpdateExpenseCategory(ctx, cat); err != nil {
		t.Fatalf("UpdateExpenseCategory failed: %v", err)
	}
	fetched, _ := repo.GetExpenseCategoryByID(ctx, cat.ID)
	if fetched.Name != "Groceries" {
		t.Errorf("expected 'Groceries', got '%s'", fetched.Name)
	}
}

func TestExpenseRepository_DeleteExpenseCategory(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	cat := &model.ExpenseCategory{Name: "Temp"}
	_ = repo.CreateExpenseCategory(ctx, cat)

	if err := repo.DeleteExpenseCategory(ctx, cat.ID); err != nil {
		t.Fatalf("DeleteExpenseCategory failed: %v", err)
	}
	_, err := repo.GetExpenseCategoryByID(ctx, cat.ID)
	if err == nil {
		t.Error("expected category to be deleted")
	}
}

func TestExpenseRepository_GetAllExpensesCategory(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewExpenseRepository(db)
	ctx := context.Background()

	uCat := "u-cat"
	_ = repo.CreateExpenseCategory(ctx, &model.ExpenseCategory{UserId: &uCat, Name: "C1"})
	_ = repo.CreateExpenseCategory(ctx, &model.ExpenseCategory{UserId: &uCat, Name: "C2"})
	other := "other"
	_ = repo.CreateExpenseCategory(ctx, &model.ExpenseCategory{UserId: &other, Name: "C3"})

	cats, err := repo.GetAllExpensesCategory(ctx, "u-cat")
	if err != nil {
		t.Fatalf("GetAllExpensesCategory failed: %v", err)
	}
	if len(cats) != 2 {
		t.Errorf("expected 2, got %d", len(cats))
	}
}
