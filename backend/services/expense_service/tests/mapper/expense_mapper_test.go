package mapper_test

import (
	"testing"

	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/model"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/usecase/dto"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/internal/usecase/mapper"
	"github.com/raihan-faza/scriptsea-ept/backend/services/expense_service/pb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func TestToDeleteExpenseInput(t *testing.T) {
	req := &pb.DeleteExpenseRequest{
		ExpenseId: "expense-xyz-123",
	}

	input := mapper.ToDeleteExpenseInput(req)

	if input.ExpenseId != "expense-xyz-123" {
		t.Errorf("Expected ExpenseId to be 'expense-xyz-123', got %s", input.ExpenseId)
	}
}

func TestToCreateExpenseCategoryInput(t *testing.T) {
	req := &pb.CreateExpenseCategoryRequest{
		ExpenseCategory: &pb.ExpenseCategory{
			UserId:      "user-123",
			Name:        "Food",
			Description: "Groceries and meals",
		},
	}

	input := mapper.ToCreateExpenseCategoryInput(req)

	if input.UserID != "user-123" {
		t.Errorf("Expected UserID to be 'user-123', got %s", input.UserID)
	}
	if input.Name != "Food" {
		t.Errorf("Expected Name to be 'Food', got %s", input.Name)
	}
	if input.Description != "Groceries and meals" {
		t.Errorf("Expected Description to be 'Groceries and meals', got %s", input.Description)
	}
}

func TestToDeleteExpenseCategoryInput(t *testing.T) {
	req := &pb.DeleteExpenseCategoryRequest{
		Id:     55,
		UserId: "user-456",
	}

	input := mapper.ToDeleteExpenseCategoryInput(req)

	if input.ID != 55 {
		t.Errorf("Expected ID to be 55, got %d", input.ID)
	}
	if input.UserID != "user-456" {
		t.Errorf("Expected UserID to be 'user-456', got %s", input.UserID)
	}
}

func TestToGetAllExpensesByWalletIdInput(t *testing.T) {
	req := &pb.GetAllExpensesByWalletIdRequest{
		WalletId: "wallet-abc",
	}

	input := mapper.ToGetAllExpensesByWalletIdInput(req)

	if input.WalletID != "wallet-abc" {
		t.Errorf("Expected WalletID to be 'wallet-abc', got %s", input.WalletID)
	}
}

func TestApplyUpdateExpenseCategoryInput(t *testing.T) {
	existing := &model.ExpenseCategory{
		Name:        "Old Name",
		Description: "Old Description",
	}

	in := &dto.UpdateExpenseCategoryInput{
		ExpenseCategory: dto.ExpenseCategory{
			Name:        "New Name",
			Description: "New Description",
		},
		UpdateMask: []string{"name", "description"},
	}

	result := mapper.ApplyUpdateExpenseCategoryInput(existing, in)

	if result.Name != "New Name" {
		t.Errorf("Expected Name to be 'New Name', got %s", result.Name)
	}
	if result.Description != "New Description" {
		t.Errorf("Expected Description to be 'New Description', got %s", result.Description)
	}
}

func TestApplyUpdateExpenseInput(t *testing.T) {
	existing := &model.Expense{
		ExpenseName:    "Old Name",
		ExpenseDetails: "Old Details",
		Amount:         100,
	}

	in := &dto.UpdateExpenseInput{
		Expense: dto.Expense{
			ExpenseName:    "New Name",
			ExpenseDetails: "New Details",
			Amount:         200,
		},
		UpdateMask: []string{"expense_name", "amount"},
	}

	result := mapper.ApplyUpdateExpenseInput(existing, in)

	if result.ExpenseName != "New Name" {
		t.Errorf("Expected ExpenseName to be 'New Name', got %s", result.ExpenseName)
	}
	if result.Amount != 200 {
		t.Errorf("Expected Amount to be 200, got %d", result.Amount)
	}
	// expense_details was not in update mask, so it should remain "Old Details"
	if result.ExpenseDetails != "Old Details" {
		t.Errorf("Expected ExpenseDetails to be 'Old Details', got %s", result.ExpenseDetails)
	}
}

// ─── ToCreateExpenseInput date parsing branches ───────────────────────────────

func TestToCreateExpenseInput_RFC3339Date(t *testing.T) {
	req := &pb.CreateExpenseRequest{
		Expense: &pb.Expense{
			ExpenseName:    "Coffee",
			UserId:         "u-1",
			WalletId:       "w-1",
			Amount:         20000,
			IdempotencyKey: "idem-rfc",
			Date:           "2026-05-01T10:00:00Z",
		},
	}
	result := mapper.ToCreateExpenseInput(req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Date.IsZero() {
		t.Error("expected non-zero date from RFC3339 string")
	}
}

func TestToCreateExpenseInput_SimpleDate(t *testing.T) {
	req := &pb.CreateExpenseRequest{
		Expense: &pb.Expense{
			ExpenseName:    "Lunch",
			UserId:         "u-1",
			WalletId:       "w-1",
			Amount:         50000,
			IdempotencyKey: "idem-simple",
			Date:           "2026-05-01",
		},
	}
	result := mapper.ToCreateExpenseInput(req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Date.IsZero() {
		t.Error("expected non-zero date from simple date string")
	}
}

func TestToCreateExpenseInput_EmptyDate(t *testing.T) {
	req := &pb.CreateExpenseRequest{
		Expense: &pb.Expense{
			ExpenseName:    "Dinner",
			UserId:         "u-1",
			WalletId:       "w-1",
			Amount:         75000,
			IdempotencyKey: "idem-empty-date",
			Date:           "",
		},
	}
	result := mapper.ToCreateExpenseInput(req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if !result.Date.IsZero() {
		t.Error("expected zero date for empty date string")
	}
}

// ─── ToUpdateExpenseInput ─────────────────────────────────────────────────────

func TestToUpdateExpenseInput_WithDate(t *testing.T) {
	req := &pb.UpdateExpenseRequest{
		Expense: &pb.Expense{
			Id:          "exp-u1",
			ExpenseName: "Updated",
			Date:        "2026-06-15",
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"expense_name", "date"}},
	}
	result := mapper.ToUpdateExpenseInput(req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Expense.ID != "exp-u1" {
		t.Errorf("expected ID 'exp-u1', got '%s'", result.Expense.ID)
	}
	if result.Expense.Date.IsZero() {
		t.Error("expected non-zero date after parsing")
	}
}

func TestToUpdateExpenseInput_RFC3339Date(t *testing.T) {
	req := &pb.UpdateExpenseRequest{
		Expense:    &pb.Expense{Id: "exp-u2", Date: "2026-06-15T08:00:00Z"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"date"}},
	}
	result := mapper.ToUpdateExpenseInput(req)
	if result.Expense.Date.IsZero() {
		t.Error("expected non-zero date from RFC3339 string")
	}
}

// ─── Nil guard tests ──────────────────────────────────────────────────────────

func TestExpenseCategoryToProto_Nil(t *testing.T) {
	result := mapper.ExpenseCategoryToProto(nil)
	if result != nil {
		t.Errorf("expected nil for nil input, got non-nil")
	}
}

func TestExpenseToProto_Nil(t *testing.T) {
	result := mapper.ExpenseToProto(nil)
	if result != nil {
		t.Errorf("expected nil for nil input, got non-nil")
	}
}

func TestExpenseToProto_ZeroDate(t *testing.T) {
	result := mapper.ExpenseToProto(&dto.Expense{ID: "e-1", ExpenseName: "Test"})
	if result == nil {
		t.Fatal("expected non-nil")
	}
	if result.Date != "" {
		t.Errorf("expected empty date string for zero-value time, got '%s'", result.Date)
	}
}

func TestExpenseModelToDTO_Nil(t *testing.T) {
	result := mapper.ExpenseModelToDTO(nil)
	if result != nil {
		t.Errorf("expected nil for nil input, got non-nil")
	}
}

func TestExpenseCategoryModelToDTO_Nil(t *testing.T) {
	result := mapper.ExpenseCategoryModelToDTO(nil)
	if result != nil {
		t.Errorf("expected nil for nil input, got non-nil")
	}
}

func TestExpenseCategoryModelToDTO_NilUserId(t *testing.T) {
	cat := &model.ExpenseCategory{
		Name:   "Nil-User-ID Category",
		UserId: nil, // explicitly nil
	}
	result := mapper.ExpenseCategoryModelToDTO(cat)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.UserID != "" {
		t.Errorf("expected empty UserID for nil pointer, got '%s'", result.UserID)
	}
}

// ─── ApplyUpdateExpenseInput \u2014 all update mask branches ──────────────────────────

func TestApplyUpdateExpenseInput_AllPaths(t *testing.T) {
	existing := &model.Expense{
		UserId:         "old-user",
		WalletId:       "old-wallet",
		CategoryId:     1,
		Amount:         100,
		ExpenseName:    "Old",
		ExpenseDetails: "Old Details",
	}
	in := &dto.UpdateExpenseInput{
		Expense: dto.Expense{
			UserID:   "new-user",
			WalletID: "new-wallet",
			CategoryID: 5,
			Amount:     999,
			ExpenseName: "New",
			ExpenseDetails: "New Details",
			ExpenseItems: []dto.ExpenseItem{{ItemName: "Item1", ItemQuantity: 2, TotalPrice: 500}},
		},
		UpdateMask: []string{"user_id", "wallet_id", "category_id", "amount", "expense_name", "expense_details", "expense_items"},
	}
	result := mapper.ApplyUpdateExpenseInput(existing, in)
	if result.UserId != "new-user" {
		t.Errorf("expected new-user, got %s", result.UserId)
	}
	if result.WalletId != "new-wallet" {
		t.Errorf("expected new-wallet, got %s", result.WalletId)
	}
	if result.CategoryId != 5 {
		t.Errorf("expected CategoryId 5, got %d", result.CategoryId)
	}
	if result.Amount != 999 {
		t.Errorf("expected Amount 999, got %d", result.Amount)
	}
	if result.ExpenseName != "New" {
		t.Errorf("expected 'New', got %s", result.ExpenseName)
	}
	if len(result.ExpenseItems) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.ExpenseItems))
	}
}

