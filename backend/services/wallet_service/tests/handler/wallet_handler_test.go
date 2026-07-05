package handler_test

import (
	"context"
	"errors"
	"testing"

	handler "github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/handler/grpc"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/model"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/usecase/dto"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/pb"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// ──────────────────────────────────────────────────
// Full mock (all methods forwarded via function hooks)
// ──────────────────────────────────────────────────

type mockWalletUsecase struct {
	createWalletFunc                func(ctx context.Context, in *dto.CreateWalletInput) (*dto.CreateWalletOutput, error)
	updateWalletFunc                func(ctx context.Context, in *dto.UpdateWalletInput) (*dto.UpdateWalletOutput, error)
	deleteWalletFunc                func(ctx context.Context, in *dto.DeleteWalletInput) error
	getWalletFunc                   func(ctx context.Context, in *dto.GetWalletInput) (*dto.GetWalletOutput, error)
	validateAndDeductBalanceFunc    func(ctx context.Context, in *dto.ValidateAndDeductBalanceInput) error
	getWalletMembersFunc            func(ctx context.Context, in *dto.GetWalletMembersInput) (*dto.GetWalletMembersOutput, error)
	deleteWalletMemberFunc          func(ctx context.Context, in *dto.DeleteWalletMemberInput) (*dto.DeleteWalletMemberOutput, error)
	allocateBalanceFunc             func(ctx context.Context, in *dto.AllocateBalanceInput) (*dto.AllocateBalanceOutput, error)
	adjustBalanceFunc               func(ctx context.Context, in *dto.AdjustBalanceInput) (*dto.AdjustBalanceOutput, error)
	getWalletInvitationFunc         func(ctx context.Context, in *dto.GetWalletInvitationInput) (*dto.GetWalletInvitationOutput, error)
	regenerateWalletInvitationFunc  func(ctx context.Context, in *dto.RegenerateWalletInvitationInput) (*dto.RegenerateWalletInvitationOutput, error)
	requestJoinWalletFunc           func(ctx context.Context, in *dto.RequestJoinWalletInput) (*dto.RequestJoinWalletOutput, error)
	approveJoinRequestFunc          func(ctx context.Context, in *dto.ApproveJoinRequestInput) error
	rejectJoinRequestFunc           func(ctx context.Context, in *dto.RejectJoinRequestInput) error
	getWalletJoinRequestsFunc       func(ctx context.Context, in *dto.GetWalletJoinRequestsInput) (*dto.GetWalletJoinRequestsOutput, error)
	getWalletPendingJoinRequestFunc func(ctx context.Context, in *dto.GetWalletPendingJoinRequestInput) (*dto.GetWalletPendingJoinRequestOutput, error)
	refundWalletMemberBalanceFunc   func(ctx context.Context, in *dto.RefundWalletMemberBalanceInput) error
	getWalletsByUserIdFunc          func(ctx context.Context, in *dto.GetWalletsByUserIdInput) (*dto.GetWalletsByUserIdOutput, error)
}

func (m *mockWalletUsecase) CreateWallet(ctx context.Context, in *dto.CreateWalletInput) (*dto.CreateWalletOutput, error) {
	if m.createWalletFunc != nil {
		return m.createWalletFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) UpdateWallet(ctx context.Context, in *dto.UpdateWalletInput) (*dto.UpdateWalletOutput, error) {
	if m.updateWalletFunc != nil {
		return m.updateWalletFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) DeleteWallet(ctx context.Context, in *dto.DeleteWalletInput) error {
	if m.deleteWalletFunc != nil {
		return m.deleteWalletFunc(ctx, in)
	}
	return nil
}
func (m *mockWalletUsecase) GetWallet(ctx context.Context, in *dto.GetWalletInput) (*dto.GetWalletOutput, error) {
	if m.getWalletFunc != nil {
		return m.getWalletFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) ValidateAndDeductBalance(ctx context.Context, in *dto.ValidateAndDeductBalanceInput) error {
	if m.validateAndDeductBalanceFunc != nil {
		return m.validateAndDeductBalanceFunc(ctx, in)
	}
	return nil
}
func (m *mockWalletUsecase) GetWalletMembers(ctx context.Context, in *dto.GetWalletMembersInput) (*dto.GetWalletMembersOutput, error) {
	if m.getWalletMembersFunc != nil {
		return m.getWalletMembersFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) DeleteWalletMember(ctx context.Context, in *dto.DeleteWalletMemberInput) (*dto.DeleteWalletMemberOutput, error) {
	if m.deleteWalletMemberFunc != nil {
		return m.deleteWalletMemberFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) AllocateBalance(ctx context.Context, in *dto.AllocateBalanceInput) (*dto.AllocateBalanceOutput, error) {
	if m.allocateBalanceFunc != nil {
		return m.allocateBalanceFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) AdjustBalance(ctx context.Context, in *dto.AdjustBalanceInput) (*dto.AdjustBalanceOutput, error) {
	if m.adjustBalanceFunc != nil {
		return m.adjustBalanceFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) GetWalletInvitation(ctx context.Context, in *dto.GetWalletInvitationInput) (*dto.GetWalletInvitationOutput, error) {
	if m.getWalletInvitationFunc != nil {
		return m.getWalletInvitationFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) RegenerateWalletInvitation(ctx context.Context, in *dto.RegenerateWalletInvitationInput) (*dto.RegenerateWalletInvitationOutput, error) {
	if m.regenerateWalletInvitationFunc != nil {
		return m.regenerateWalletInvitationFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) RequestJoinWallet(ctx context.Context, in *dto.RequestJoinWalletInput) (*dto.RequestJoinWalletOutput, error) {
	if m.requestJoinWalletFunc != nil {
		return m.requestJoinWalletFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) ApproveJoinRequest(ctx context.Context, in *dto.ApproveJoinRequestInput) error {
	if m.approveJoinRequestFunc != nil {
		return m.approveJoinRequestFunc(ctx, in)
	}
	return nil
}
func (m *mockWalletUsecase) RejectJoinRequest(ctx context.Context, in *dto.RejectJoinRequestInput) error {
	if m.rejectJoinRequestFunc != nil {
		return m.rejectJoinRequestFunc(ctx, in)
	}
	return nil
}
func (m *mockWalletUsecase) GetWalletJoinRequests(ctx context.Context, in *dto.GetWalletJoinRequestsInput) (*dto.GetWalletJoinRequestsOutput, error) {
	if m.getWalletJoinRequestsFunc != nil {
		return m.getWalletJoinRequestsFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) GetWalletPendingJoinRequest(ctx context.Context, in *dto.GetWalletPendingJoinRequestInput) (*dto.GetWalletPendingJoinRequestOutput, error) {
	if m.getWalletPendingJoinRequestFunc != nil {
		return m.getWalletPendingJoinRequestFunc(ctx, in)
	}
	return nil, nil
}
func (m *mockWalletUsecase) RefundWalletMemberBalance(ctx context.Context, in *dto.RefundWalletMemberBalanceInput) error {
	if m.refundWalletMemberBalanceFunc != nil {
		return m.refundWalletMemberBalanceFunc(ctx, in)
	}
	return nil
}
func (m *mockWalletUsecase) GetWalletsByUserId(ctx context.Context, in *dto.GetWalletsByUserIdInput) (*dto.GetWalletsByUserIdOutput, error) {
	if m.getWalletsByUserIdFunc != nil {
		return m.getWalletsByUserIdFunc(ctx, in)
	}
	return nil, nil
}

// helper: inject user_id into incoming gRPC metadata
func ctxWithUserID(userID string) context.Context {
	md := metadata.Pairs("user_id", userID)
	return metadata.NewIncomingContext(context.Background(), md)
}

// ──────────────────────────────────────────────────
// Tests
// ──────────────────────────────────────────────────

func TestWalletServer_CreateWallet(t *testing.T) {
	mockUC := &mockWalletUsecase{
		createWalletFunc: func(ctx context.Context, in *dto.CreateWalletInput) (*dto.CreateWalletOutput, error) {
			if in.WalletName == "" {
				return nil, errors.New("wallet name is required")
			}
			return &dto.CreateWalletOutput{
				Wallet: &model.Wallet{
					Id:             "w-123",
					WalletName:     in.WalletName,
					OwnerId:        in.OwnerId,
					InitialBalance: in.InitialBalance,
					Currency:       in.Currency,
				},
			}, nil
		},
	}

	server := handler.NewWalletServer(mockUC)
	req := &pb.CreateWalletRequest{
		WalletName:     "Test",
		InitialBalance: 100,
		Currency:       "USD",
		OwnerId:        "user-xyz",
	}

	res, err := server.CreateWallet(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateWallet failed: %v", err)
	}
	if res.Wallet.Name != "Test" {
		t.Errorf("expected wallet name 'Test', got '%s'", res.Wallet.Name)
	}
	if res.Wallet.TotalBalance != 100 {
		t.Errorf("expected balance 100, got %d", res.Wallet.TotalBalance)
	}
}

func TestWalletServer_UpdateWallet(t *testing.T) {
	mockUC := &mockWalletUsecase{
		updateWalletFunc: func(ctx context.Context, in *dto.UpdateWalletInput) (*dto.UpdateWalletOutput, error) {
			return &dto.UpdateWalletOutput{
				Wallet: &model.Wallet{Id: in.WalletId, WalletName: in.WalletName},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	req := &pb.UpdateWalletRequest{
		WalletId:   "w-1",
		WalletName: "New Name",
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"wallet_name"}},
	}
	ctx := ctxWithUserID("user-1")
	res, err := server.UpdateWallet(ctx, req)
	if err != nil {
		t.Fatalf("UpdateWallet failed: %v", err)
	}
	if res.Wallet.Name != "New Name" {
		t.Errorf("expected 'New Name', got '%s'", res.Wallet.Name)
	}
}

func TestWalletServer_DeleteWallet(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		deleteWalletFunc: func(ctx context.Context, in *dto.DeleteWalletInput) error {
			called = true
			return nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	_, err := server.DeleteWallet(ctx, &pb.DeleteWalletRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("DeleteWallet failed: %v", err)
	}
	if !called {
		t.Error("expected DeleteWallet usecase to be called")
	}
}

func TestWalletServer_GetWallet(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletFunc: func(ctx context.Context, in *dto.GetWalletInput) (*dto.GetWalletOutput, error) {
			return &dto.GetWalletOutput{
				Wallet:  &model.Wallet{Id: in.WalletId, WalletName: "My Wallet"},
				Members: []*model.WalletMember{{Id: "m-1", UserId: in.UserId}},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.GetWallet(ctx, &pb.GetWalletRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("GetWallet failed: %v", err)
	}
	if res.Wallet.Name != "My Wallet" {
		t.Errorf("expected 'My Wallet', got '%s'", res.Wallet.Name)
	}
	if len(res.Members) != 1 {
		t.Errorf("expected 1 member, got %d", len(res.Members))
	}
}

func TestWalletServer_GetWalletMembers(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletMembersFunc: func(ctx context.Context, in *dto.GetWalletMembersInput) (*dto.GetWalletMembersOutput, error) {
			return &dto.GetWalletMembersOutput{
				WalletMembers: []*model.WalletMember{{Id: "m-1"}, {Id: "m-2"}},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.GetWalletMembers(ctx, &pb.GetWalletMembersRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("GetWalletMembers failed: %v", err)
	}
	if len(res.WalletMembers) != 2 {
		t.Errorf("expected 2 members, got %d", len(res.WalletMembers))
	}
}

func TestWalletServer_DeleteWalletMember(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		deleteWalletMemberFunc: func(ctx context.Context, in *dto.DeleteWalletMemberInput) (*dto.DeleteWalletMemberOutput, error) {
			called = true
			return &dto.DeleteWalletMemberOutput{}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	_, err := server.DeleteWalletMember(ctx, &pb.DeleteWalletMemberRequest{WalletId: "w-1", UserId: "m-1"})
	if err != nil {
		t.Fatalf("DeleteWalletMember failed: %v", err)
	}
	if !called {
		t.Error("expected DeleteWalletMember usecase to be called")
	}
}

func TestWalletServer_AllocateBalance(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		allocateBalanceFunc: func(ctx context.Context, in *dto.AllocateBalanceInput) (*dto.AllocateBalanceOutput, error) {
			called = true
			return &dto.AllocateBalanceOutput{WalletMember: &model.WalletMember{AllocationLimit: in.AllocationLimit}}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	_, err := server.AllocateBalance(ctx, &pb.AllocateBalanceRequest{WalletId: "w-1", UserId: "m-1", AllocationLimit: 5000})
	if err != nil {
		t.Fatalf("AllocateBalance failed: %v", err)
	}
	if !called {
		t.Error("expected AllocateBalance usecase to be called")
	}
}

func TestWalletServer_AdjustBalance(t *testing.T) {
	mockUC := &mockWalletUsecase{
		adjustBalanceFunc: func(ctx context.Context, in *dto.AdjustBalanceInput) (*dto.AdjustBalanceOutput, error) {
			return &dto.AdjustBalanceOutput{WalletId: in.WalletId, Balance: 99999}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.AdjustBalance(ctx, &pb.AdjustBalanceRequest{WalletId: "w-1", Amount: 1000})
	if err != nil {
		t.Fatalf("AdjustBalance failed: %v", err)
	}
	if res.GetWallet().GetTotalBalance() != 99999 {
		t.Errorf("expected balance 99999, got %d", res.GetWallet().GetTotalBalance())
	}
}

func TestWalletServer_GetWalletInvitation(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletInvitationFunc: func(ctx context.Context, in *dto.GetWalletInvitationInput) (*dto.GetWalletInvitationOutput, error) {
			return &dto.GetWalletInvitationOutput{
				WalletInvitation: &model.WalletInvitation{WalletId: in.WalletId, InvitationCode: "CODE-XYZ"},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.GetWalletInvitation(ctx, &pb.GetWalletInvitationRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("GetWalletInvitation failed: %v", err)
	}
	if res.GetWalletInvitation().GetInvitationCode() != "CODE-XYZ" {
		t.Errorf("expected code 'CODE-XYZ', got '%s'", res.GetWalletInvitation().GetInvitationCode())
	}
}

func TestWalletServer_RegenerateWalletInvitation(t *testing.T) {
	mockUC := &mockWalletUsecase{
		regenerateWalletInvitationFunc: func(ctx context.Context, in *dto.RegenerateWalletInvitationInput) (*dto.RegenerateWalletInvitationOutput, error) {
			return &dto.RegenerateWalletInvitationOutput{
				WalletInvitation: &model.WalletInvitation{WalletId: in.WalletId, InvitationCode: "NEW-CODE"},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.RegenerateWalletInvitation(ctx, &pb.RegenerateWalletInvitationRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("RegenerateWalletInvitation failed: %v", err)
	}
	if res.GetWalletInvitation().GetInvitationCode() != "NEW-CODE" {
		t.Errorf("expected 'NEW-CODE', got '%s'", res.GetWalletInvitation().GetInvitationCode())
	}
}

func TestWalletServer_RequestJoinWallet(t *testing.T) {
	mockUC := &mockWalletUsecase{
		requestJoinWalletFunc: func(ctx context.Context, in *dto.RequestJoinWalletInput) (*dto.RequestJoinWalletOutput, error) {
			return &dto.RequestJoinWalletOutput{JoinRequestId: "jr-1"}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.RequestJoinWallet(ctx, &pb.RequestJoinWalletRequest{InvitationCode: "CODE-ABC"})
	if err != nil {
		t.Fatalf("RequestJoinWallet failed: %v", err)
	}
	if res.JoinRequestId != "jr-1" {
		t.Errorf("expected join request id 'jr-1', got '%s'", res.JoinRequestId)
	}
}

func TestWalletServer_ApproveJoinRequest(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		approveJoinRequestFunc: func(ctx context.Context, in *dto.ApproveJoinRequestInput) error {
			called = true
			return nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	_, err := server.ApproveJoinRequest(ctx, &pb.ApproveJoinRequestRequest{JoinRequestId: "jr-1", AllocationLimit: 1000})
	if err != nil {
		t.Fatalf("ApproveJoinRequest failed: %v", err)
	}
	if !called {
		t.Error("expected ApproveJoinRequest usecase to be called")
	}
}

func TestWalletServer_RejectJoinRequest(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		rejectJoinRequestFunc: func(ctx context.Context, in *dto.RejectJoinRequestInput) error {
			called = true
			return nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.RejectJoinRequest(context.Background(), &pb.RejectJoinRequestRequest{JoinRequestId: "jr-1"})
	if err != nil {
		t.Fatalf("RejectJoinRequest failed: %v", err)
	}
	if !called {
		t.Error("expected RejectJoinRequest usecase to be called")
	}
}

func TestWalletServer_GetWalletJoinRequests(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletJoinRequestsFunc: func(ctx context.Context, in *dto.GetWalletJoinRequestsInput) (*dto.GetWalletJoinRequestsOutput, error) {
			return &dto.GetWalletJoinRequestsOutput{
				WalletJoinRequests: []*dto.WalletJoinRequest{{Id: "jr-1"}, {Id: "jr-2"}},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.GetWalletJoinRequests(ctx, &pb.GetWalletJoinRequestsRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("GetWalletJoinRequests failed: %v", err)
	}
	if len(res.GetWalletJoinRequests()) != 2 {
		t.Errorf("expected 2 join requests, got %d", len(res.GetWalletJoinRequests()))
	}
}

func TestWalletServer_GetWalletsByUserId(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletsByUserIdFunc: func(ctx context.Context, in *dto.GetWalletsByUserIdInput) (*dto.GetWalletsByUserIdOutput, error) {
			return &dto.GetWalletsByUserIdOutput{
				Wallets: []*model.Wallet{{Id: "w-1"}, {Id: "w-2"}},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.GetWalletsByUserId(ctx, &pb.GetWalletsByUserIdRequest{UserId: "user-1"})
	if err != nil {
		t.Fatalf("GetWalletsByUserId failed: %v", err)
	}
	if len(res.Wallets) != 2 {
		t.Errorf("expected 2 wallets, got %d", len(res.Wallets))
	}
}

func TestWalletServer_GetWalletPendingJoinRequest(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletPendingJoinRequestFunc: func(ctx context.Context, in *dto.GetWalletPendingJoinRequestInput) (*dto.GetWalletPendingJoinRequestOutput, error) {
			return &dto.GetWalletPendingJoinRequestOutput{
				WalletJoinRequests: []*dto.WalletJoinRequest{{Id: "jr-pending"}},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := ctxWithUserID("user-1")
	res, err := server.GetWalletPendingJoinRequest(ctx, &pb.GetWalletPendingJoinRequestRequest{UserId: "user-1"})
	if err != nil {
		t.Fatalf("GetWalletPendingJoinRequest failed: %v", err)
	}
	if len(res.GetWalletJoinRequests()) != 1 {
		t.Errorf("expected 1 pending request, got %d", len(res.GetWalletJoinRequests()))
	}
}

func TestWalletServer_ValidateAndDeductBalance(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		validateAndDeductBalanceFunc: func(ctx context.Context, in *dto.ValidateAndDeductBalanceInput) error {
			called = true
			return nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.ValidateAndDeductBalance(ctxWithUserID("user-1"), &pb.ValidateAndDeductBalanceRequest{
		WalletId: "w-1", UserId: "user-1", Amount: 500,
	})
	if err != nil {
		t.Fatalf("ValidateAndDeductBalance failed: %v", err)
	}
	if !called {
		t.Error("expected ValidateAndDeductBalance usecase to be called")
	}
}

// ─── Error-path handler tests ─────────────────────────────────────────────────

func TestWalletServer_CreateWallet_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		createWalletFunc: func(ctx context.Context, in *dto.CreateWalletInput) (*dto.CreateWalletOutput, error) {
			return nil, errors.New("db error")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.CreateWallet(ctxWithUserID("u-1"), &pb.CreateWalletRequest{WalletName: "W", Currency: "IDR"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_UpdateWallet_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		updateWalletFunc: func(ctx context.Context, in *dto.UpdateWalletInput) (*dto.UpdateWalletOutput, error) {
			return nil, errors.New("update failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.UpdateWallet(ctxWithUserID("u-1"), &pb.UpdateWalletRequest{
		WalletId: "w-1", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"wallet_name"}},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_DeleteWallet_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		deleteWalletFunc: func(ctx context.Context, in *dto.DeleteWalletInput) error {
			return errors.New("delete failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.DeleteWallet(ctxWithUserID("u-1"), &pb.DeleteWalletRequest{WalletId: "w-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_GetWallet_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletFunc: func(ctx context.Context, in *dto.GetWalletInput) (*dto.GetWalletOutput, error) {
			return nil, errors.New("not found")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.GetWallet(ctxWithUserID("u-1"), &pb.GetWalletRequest{WalletId: "w-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_GetWalletMembers_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletMembersFunc: func(ctx context.Context, in *dto.GetWalletMembersInput) (*dto.GetWalletMembersOutput, error) {
			return nil, errors.New("unauthorized")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.GetWalletMembers(ctx, &pb.GetWalletMembersRequest{WalletId: "w-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_DeleteWalletMember_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		deleteWalletMemberFunc: func(ctx context.Context, in *dto.DeleteWalletMemberInput) (*dto.DeleteWalletMemberOutput, error) {
			return nil, errors.New("unauthorized")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.DeleteWalletMember(ctx, &pb.DeleteWalletMemberRequest{WalletId: "w-1", UserId: "m-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_AllocateBalance_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		allocateBalanceFunc: func(ctx context.Context, in *dto.AllocateBalanceInput) (*dto.AllocateBalanceOutput, error) {
			return nil, errors.New("allocation failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.AllocateBalance(ctx, &pb.AllocateBalanceRequest{WalletId: "w-1", AllocationLimit: 1000})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_AdjustBalance_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		adjustBalanceFunc: func(ctx context.Context, in *dto.AdjustBalanceInput) (*dto.AdjustBalanceOutput, error) {
			return nil, errors.New("adjust failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.AdjustBalance(ctx, &pb.AdjustBalanceRequest{WalletId: "w-1", Amount: 1000})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_GetWalletInvitation_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletInvitationFunc: func(ctx context.Context, in *dto.GetWalletInvitationInput) (*dto.GetWalletInvitationOutput, error) {
			return nil, errors.New("invitation failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.GetWalletInvitation(ctx, &pb.GetWalletInvitationRequest{WalletId: "w-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_RegenerateWalletInvitation_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		regenerateWalletInvitationFunc: func(ctx context.Context, in *dto.RegenerateWalletInvitationInput) (*dto.RegenerateWalletInvitationOutput, error) {
			return nil, errors.New("regen failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.RegenerateWalletInvitation(ctx, &pb.RegenerateWalletInvitationRequest{WalletId: "w-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_RequestJoinWallet_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		requestJoinWalletFunc: func(ctx context.Context, in *dto.RequestJoinWalletInput) (*dto.RequestJoinWalletOutput, error) {
			return nil, errors.New("join failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.RequestJoinWallet(ctx, &pb.RequestJoinWalletRequest{InvitationCode: "bad-code"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_ApproveJoinRequest_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		approveJoinRequestFunc: func(ctx context.Context, in *dto.ApproveJoinRequestInput) error {
			return errors.New("approve failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := context.WithValue(context.Background(), "user_id", "u-1")
	_, err := server.ApproveJoinRequest(ctx, &pb.ApproveJoinRequestRequest{JoinRequestId: "jr-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_RejectJoinRequest_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		rejectJoinRequestFunc: func(ctx context.Context, in *dto.RejectJoinRequestInput) error {
			return errors.New("reject failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.RejectJoinRequest(context.Background(), &pb.RejectJoinRequestRequest{JoinRequestId: "jr-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_GetWalletJoinRequests_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletJoinRequestsFunc: func(ctx context.Context, in *dto.GetWalletJoinRequestsInput) (*dto.GetWalletJoinRequestsOutput, error) {
			return nil, errors.New("db error")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.GetWalletJoinRequests(context.Background(), &pb.GetWalletJoinRequestsRequest{WalletId: "w-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_GetWalletsByUserId_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletsByUserIdFunc: func(ctx context.Context, in *dto.GetWalletsByUserIdInput) (*dto.GetWalletsByUserIdOutput, error) {
			return nil, errors.New("db error")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.GetWalletsByUserId(ctx, &pb.GetWalletsByUserIdRequest{UserId: "u-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_GetWalletPendingJoinRequest_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletPendingJoinRequestFunc: func(ctx context.Context, in *dto.GetWalletPendingJoinRequestInput) (*dto.GetWalletPendingJoinRequestOutput, error) {
			return nil, errors.New("db error")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.GetWalletPendingJoinRequest(ctx, &pb.GetWalletPendingJoinRequestRequest{UserId: "u-bad"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ─── RefundWalletMemberBalance (0%) ──────────────────────────────────────────

func TestWalletServer_RefundWalletMemberBalance_Success(t *testing.T) {
	called := false
	mockUC := &mockWalletUsecase{
		refundWalletMemberBalanceFunc: func(ctx context.Context, in *dto.RefundWalletMemberBalanceInput) error {
			called = true
			return nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.RefundWalletMemberBalance(ctx, &pb.RefundWalletMemberBalanceRequest{
		WalletId: "w-1", UserId: "u-1", Amount: 5000,
	})
	if err != nil {
		t.Fatalf("RefundWalletMemberBalance failed: %v", err)
	}
	if !called {
		t.Error("expected refund usecase to be called")
	}
}

func TestWalletServer_RefundWalletMemberBalance_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		refundWalletMemberBalanceFunc: func(ctx context.Context, in *dto.RefundWalletMemberBalanceInput) error {
			return errors.New("refund failed")
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	_, err := server.RefundWalletMemberBalance(ctx, &pb.RefundWalletMemberBalanceRequest{
		WalletId: "w-1", UserId: "u-1", Amount: 5000,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWalletServer_ValidateAndDeductBalance_Error(t *testing.T) {
	mockUC := &mockWalletUsecase{
		validateAndDeductBalanceFunc: func(ctx context.Context, in *dto.ValidateAndDeductBalanceInput) error {
			return errors.New("insufficient balance")
		},
	}
	server := handler.NewWalletServer(mockUC)
	_, err := server.ValidateAndDeductBalance(ctxWithUserID("u-1"), &pb.ValidateAndDeductBalanceRequest{
		WalletId: "w-1", UserId: "u-1", Amount: 999999,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ─── mapJoinRequestStatus branches ───────────────────────────────────────────

func TestWalletServer_GetWalletJoinRequests_WithStatuses(t *testing.T) {
	mockUC := &mockWalletUsecase{
		getWalletJoinRequestsFunc: func(ctx context.Context, in *dto.GetWalletJoinRequestsInput) (*dto.GetWalletJoinRequestsOutput, error) {
			return &dto.GetWalletJoinRequestsOutput{
				WalletJoinRequests: []*dto.WalletJoinRequest{
					{Id: "jr-1", WalletId: "w-1", UserId: "u1", Status: "pending"},
					{Id: "jr-2", WalletId: "w-1", UserId: "u2", Status: "approved"},
					{Id: "jr-3", WalletId: "w-1", UserId: "u3", Status: "rejected"},
					{Id: "jr-4", WalletId: "w-1", UserId: "u4", Status: "unknown"},
				},
			}, nil
		},
	}
	server := handler.NewWalletServer(mockUC)
	ctx := metadata.NewIncomingContext(ctxWithUserID("u-1"), metadata.Pairs("user_id", "u-1"))
	res, err := server.GetWalletJoinRequests(ctx, &pb.GetWalletJoinRequestsRequest{WalletId: "w-1"})
	if err != nil {
		t.Fatalf("GetWalletJoinRequests failed: %v", err)
	}
	if len(res.GetWalletJoinRequests()) != 4 {
		t.Errorf("expected 4 join requests, got %d", len(res.GetWalletJoinRequests()))
	}
}

