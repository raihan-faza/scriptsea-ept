package repository_test

import (
	"context"
	"testing"

	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/model"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	err = db.AutoMigrate(
		&model.Wallet{},
		&model.WalletMember{},
		&model.WalletInvitation{},
		&model.WalletJoinRequest{},
		&model.WalletTransaction{},
	)
	if err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}
	return db
}

// ─── Wallet CRUD ─────────────────────────────────────────────────────────────

func TestWalletRepository_CreateAndGetWallet(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	wallet := &model.Wallet{
		Id:             "wallet-uuid-1",
		WalletName:     "Test Wallet",
		OwnerId:        "owner-1",
		InitialBalance: 500000,
		Currency:       "IDR",
	}

	err := repo.CreateWallet(ctx, wallet)
	if err != nil {
		t.Fatalf("failed to create wallet: %v", err)
	}

	fetched, err := repo.GetWallet(ctx, "wallet-uuid-1")
	if err != nil {
		t.Fatalf("failed to get wallet: %v", err)
	}
	if fetched.WalletName != "Test Wallet" {
		t.Errorf("expected wallet name 'Test Wallet', got '%s'", fetched.WalletName)
	}
}

func TestWalletRepository_UpdateWallet(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-upd", WalletName: "Original", OwnerId: "o", Currency: "IDR"})

	updated := &model.Wallet{Id: "w-upd", WalletName: "Updated", Currency: "USD"}
	if err := repo.UpdateWallet(ctx, updated); err != nil {
		t.Fatalf("UpdateWallet failed: %v", err)
	}

	fetched, _ := repo.GetWallet(ctx, "w-upd")
	if fetched.WalletName != "Updated" {
		t.Errorf("expected 'Updated', got '%s'", fetched.WalletName)
	}
}

func TestWalletRepository_DeleteWallet(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-del", WalletName: "To Delete", OwnerId: "o", Currency: "IDR"})
	wallet := &model.Wallet{Id: "w-del"}

	if err := repo.DeleteWallet(ctx, wallet); err != nil {
		t.Fatalf("DeleteWallet failed: %v", err)
	}
	_, err := repo.GetWallet(ctx, "w-del")
	if err == nil {
		t.Error("expected wallet to be deleted")
	}
}

// ─── WalletMember ─────────────────────────────────────────────────────────────

func TestWalletRepository_CreateAndGetWalletMember(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	member := &model.WalletMember{
		Id:              "member-uuid-1",
		WalletId:        "wallet-uuid-2",
		UserId:          "user-1",
		AllocationLimit: 10000,
		AllocationUsed:  100,
	}

	err := repo.CreateWalletMember(ctx, member)
	if err != nil {
		t.Fatalf("failed to create wallet member: %v", err)
	}

	fetched, err := repo.GetWalletMember(ctx, "user-1", "wallet-uuid-2")
	if err != nil {
		t.Fatalf("failed to get wallet member: %v", err)
	}
	if fetched.AllocationLimit != 10000 {
		t.Errorf("expected AllocationLimit 10000, got %d", fetched.AllocationLimit)
	}
}

func TestWalletRepository_UpdateWalletMember(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-um", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m-upd", WalletId: "w-um", UserId: "u-1", AllocationLimit: 500})

	updated := &model.WalletMember{Id: "m-upd", WalletId: "w-um", UserId: "u-1", AllocationLimit: 9999}
	if err := repo.UpdateWalletMember(ctx, updated); err != nil {
		t.Fatalf("UpdateWalletMember failed: %v", err)
	}
	fetched, _ := repo.GetWalletMember(ctx, "u-1", "w-um")
	if fetched.AllocationLimit != 9999 {
		t.Errorf("expected 9999, got %d", fetched.AllocationLimit)
	}
}

func TestWalletRepository_DeleteWalletMember(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-dm", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m-del", WalletId: "w-dm", UserId: "u-del"})

	if err := repo.DeleteWalletMember(ctx, &model.WalletMember{Id: "m-del"}); err != nil {
		t.Fatalf("DeleteWalletMember failed: %v", err)
	}
	_, err := repo.GetWalletMember(ctx, "u-del", "w-dm")
	if err == nil {
		t.Error("expected member to be deleted")
	}
}

func TestWalletRepository_GetWalletMembers(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-gm", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m-g1", WalletId: "w-gm", UserId: "u1"})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m-g2", WalletId: "w-gm", UserId: "u2"})

	members, err := repo.GetWalletMembers(ctx, "w-gm")
	if err != nil {
		t.Fatalf("GetWalletMembers failed: %v", err)
	}
	if len(members) != 2 {
		t.Errorf("expected 2, got %d", len(members))
	}
}

func TestWalletRepository_GetWalletsByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	w1 := &model.Wallet{Id: "w1", WalletName: "W1", OwnerId: "user-abc"}
	w2 := &model.Wallet{Id: "w2", WalletName: "W2", OwnerId: "user-abc"}
	_ = repo.CreateWallet(ctx, w1)
	_ = repo.CreateWallet(ctx, w2)
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m1", WalletId: "w1", UserId: "user-abc"})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m2", WalletId: "w2", UserId: "user-abc"})

	wallets, err := repo.GetWalletsByUserID(ctx, "user-abc")
	if err != nil {
		t.Fatalf("failed to get wallets: %v", err)
	}
	if len(wallets) != 2 {
		t.Errorf("expected 2 wallets, got %d", len(wallets))
	}
}

// ─── Invitation ───────────────────────────────────────────────────────────────

func TestWalletRepository_WalletInvitation(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	inv := &model.WalletInvitation{
		WalletId:       "w-invite",
		InvitationCode: "CODE123",
	}

	err := repo.CreateWalletInvitation(ctx, inv)
	if err != nil {
		t.Fatalf("failed to create invitation: %v", err)
	}

	fetched, err := repo.GetWalletInvitationByCode(ctx, "CODE123")
	if err != nil {
		t.Fatalf("failed to get invitation by code: %v", err)
	}
	if fetched.WalletId != "w-invite" {
		t.Errorf("expected WalletId 'w-invite', got '%s'", fetched.WalletId)
	}
}

func TestWalletRepository_GetWalletInvitation(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWalletInvitation(ctx, &model.WalletInvitation{WalletId: "w-gi", InvitationCode: "GI-CODE"})
	fetched, err := repo.GetWalletInvitation(ctx, "w-gi")
	if err != nil {
		t.Fatalf("GetWalletInvitation failed: %v", err)
	}
	if fetched.InvitationCode != "GI-CODE" {
		t.Errorf("expected 'GI-CODE', got '%s'", fetched.InvitationCode)
	}
}

func TestWalletRepository_UpdateWalletInvitation(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	inv := &model.WalletInvitation{Id: "inv-upd", WalletId: "w-ui", InvitationCode: "OLD-CODE"}
	_ = repo.CreateWalletInvitation(ctx, inv)

	inv.InvitationCode = "NEW-CODE"
	if err := repo.UpdateWalletInvitation(ctx, inv); err != nil {
		t.Fatalf("UpdateWalletInvitation failed: %v", err)
	}

	fetched, _ := repo.GetWalletInvitation(ctx, "w-ui")
	if fetched.InvitationCode != "NEW-CODE" {
		t.Errorf("expected 'NEW-CODE', got '%s'", fetched.InvitationCode)
	}
}

// ─── Join Requests ────────────────────────────────────────────────────────────

func TestWalletRepository_WalletJoinRequest(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-jr", WalletName: "W", OwnerId: "o", Currency: "IDR"})

	jr := &model.WalletJoinRequest{Id: "jr-1", WalletId: "w-jr", UserId: "u-join", Status: "pending"}
	if err := repo.CreateWalletJoinRequest(ctx, jr); err != nil {
		t.Fatalf("CreateWalletJoinRequest failed: %v", err)
	}

	fetched, err := repo.GetWalletJoinRequest(ctx, "jr-1")
	if err != nil {
		t.Fatalf("GetWalletJoinRequest failed: %v", err)
	}
	if fetched.UserId != "u-join" {
		t.Errorf("expected user 'u-join', got '%s'", fetched.UserId)
	}
}

func TestWalletRepository_GetWalletJoinRequests(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-jrs", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletJoinRequest(ctx, &model.WalletJoinRequest{Id: "jr-a", WalletId: "w-jrs", UserId: "u1", Status: "pending"})
	_ = repo.CreateWalletJoinRequest(ctx, &model.WalletJoinRequest{Id: "jr-b", WalletId: "w-jrs", UserId: "u2", Status: "pending"})

	reqs, err := repo.GetWalletJoinRequests(ctx, "w-jrs")
	if err != nil {
		t.Fatalf("GetWalletJoinRequests failed: %v", err)
	}
	if len(reqs) != 2 {
		t.Errorf("expected 2 join requests, got %d", len(reqs))
	}
}

func TestWalletRepository_UpdateWalletJoinRequest(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-ujr", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	jr := &model.WalletJoinRequest{Id: "jr-upd", WalletId: "w-ujr", UserId: "u-upd", Status: "pending"}
	_ = repo.CreateWalletJoinRequest(ctx, jr)

	jr.Status = "approved"
	if err := repo.UpdateWalletJoinRequest(ctx, jr); err != nil {
		t.Fatalf("UpdateWalletJoinRequest failed: %v", err)
	}

	fetched, _ := repo.GetWalletJoinRequest(ctx, "jr-upd")
	if fetched.Status != "approved" {
		t.Errorf("expected 'approved', got '%s'", fetched.Status)
	}
}

func TestWalletRepository_GetPendingWalletJoinRequestsByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-pend", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletJoinRequest(ctx, &model.WalletJoinRequest{Id: "jr-p1", WalletId: "w-pend", UserId: "u-pend", Status: "pending"})

	reqs, err := repo.GetPendingWalletJoinRequestsByUserID(ctx, "u-pend")
	if err != nil {
		t.Fatalf("GetPendingWalletJoinRequestsByUserID failed: %v", err)
	}
	if len(reqs) != 1 {
		t.Errorf("expected 1 pending request, got %d", len(reqs))
	}
}

// ─── Balance ─────────────────────────────────────────────────────────────────

func TestWalletRepository_AllocateBalance(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-alloc", WalletName: "W", OwnerId: "o", Currency: "IDR", InitialBalance: 50000})
	member := &model.WalletMember{Id: "m-alloc", WalletId: "w-alloc", UserId: "u-alloc", AllocationLimit: 0}
	_ = repo.CreateWalletMember(ctx, member)

	if err := repo.AllocateBalance(ctx, "w-alloc", member, 10000); err != nil {
		t.Fatalf("AllocateBalance failed: %v", err)
	}
}

func TestWalletRepository_AdjustBalance(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-adj", WalletName: "W", OwnerId: "o", Currency: "IDR", InitialBalance: 10000})

	updated, err := repo.AdjustBalance(ctx, "w-adj", 5000)
	if err != nil {
		t.Fatalf("AdjustBalance failed: %v", err)
	}
	if updated.Id != "w-adj" {
		t.Errorf("expected wallet id 'w-adj', got '%s'", updated.Id)
	}
}

// ─── Missing 0% repository functions ─────────────────────────────────────────

func TestWalletRepository_GetPendingWalletJoinRequest(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-pgpjr", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletJoinRequest(ctx, &model.WalletJoinRequest{Id: "jr-pg1", WalletId: "w-pgpjr", UserId: "u-pg", Status: "pending"})

	jr, err := repo.GetPendingWalletJoinRequest(ctx, "w-pgpjr", "u-pg")
	if err != nil {
		t.Fatalf("GetPendingWalletJoinRequest failed: %v", err)
	}
	if jr.UserId != "u-pg" {
		t.Errorf("expected user 'u-pg', got '%s'", jr.UserId)
	}
}

func TestWalletRepository_GetPendingWalletJoinRequest_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_, err := repo.GetPendingWalletJoinRequest(ctx, "w-none", "u-none")
	if err == nil {
		t.Error("expected not-found error, got nil")
	}
}

func TestWalletRepository_GetWalletMemberByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-gmbu", WalletName: "W", OwnerId: "o", Currency: "IDR"})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m-gmbu", WalletId: "w-gmbu", UserId: "u-gmbu", AllocationLimit: 5000})

	member, err := repo.GetWalletMemberByUserID(ctx, "w-gmbu", "u-gmbu")
	if err != nil {
		t.Fatalf("GetWalletMemberByUserID failed: %v", err)
	}
	if member.UserId != "u-gmbu" {
		t.Errorf("expected user 'u-gmbu', got '%s'", member.UserId)
	}
}

func TestWalletRepository_GetWalletMemberByUserID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_, err := repo.GetWalletMemberByUserID(ctx, "w-none", "u-none")
	if err == nil {
		t.Error("expected not-found error, got nil")
	}
}

func TestWalletRepository_RefundWalletMemberBalance(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	_ = repo.CreateWallet(ctx, &model.Wallet{Id: "w-rfnd", WalletName: "W", OwnerId: "o", Currency: "IDR", InitialBalance: 100000})
	_ = repo.CreateWalletMember(ctx, &model.WalletMember{Id: "m-rfnd", WalletId: "w-rfnd", UserId: "u-rfnd", AllocationLimit: 30000, AllocationUsed: 15000})

	err := repo.RefundWalletMemberBalance(ctx, "u-rfnd", "w-rfnd", 5000)
	if err != nil {
		t.Fatalf("RefundWalletMemberBalance failed: %v", err)
	}

	member, _ := repo.GetWalletMember(ctx, "u-rfnd", "w-rfnd")
	if member.AllocationUsed != 10000 {
		t.Errorf("expected AllocationUsed 10000, got %d", member.AllocationUsed)
	}
}

func TestWalletRepository_RefundWalletMemberBalance_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWalletRepository(db)
	ctx := context.Background()

	err := repo.RefundWalletMemberBalance(ctx, "u-nobody", "w-nobody", 1000)
	if err == nil {
		t.Error("expected error for non-existent member, got nil")
	}
}

