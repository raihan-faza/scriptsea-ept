package mapper_test

import (
	"testing"

	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/model"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/usecase/dto"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/internal/usecase/mapper"
	"github.com/raihan-faza/scriptsea-ept/backend/services/wallet_service/pb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)


func TestCreateWalletInputToWalletModel(t *testing.T) {
	input := &dto.CreateWalletInput{
		WalletId:       "test-wallet-id",
		WalletName:     "Test Wallet",
		OwnerId:        "owner-id",
		InitialBalance: 100000,
		Currency:       "IDR",
	}

	wallet := mapper.CreateWalletInputToWalletModel(input)

	if wallet.Id != "test-wallet-id" {
		t.Errorf("Expected Id to be 'test-wallet-id', got %s", wallet.Id)
	}
	if wallet.WalletName != "Test Wallet" {
		t.Errorf("Expected WalletName to be 'Test Wallet', got %s", wallet.WalletName)
	}
	if wallet.OwnerId != "owner-id" {
		t.Errorf("Expected OwnerId to be 'owner-id', got %s", wallet.OwnerId)
	}
	if wallet.InitialBalance != 100000 {
		t.Errorf("Expected InitialBalance to be 100000, got %d", wallet.InitialBalance)
	}
	if wallet.Currency != "IDR" {
		t.Errorf("Expected Currency to be 'IDR', got %s", wallet.Currency)
	}
}

func TestWalletModelToCreateWalletOutput(t *testing.T) {
	wallet := &model.Wallet{
		Id:             "test-wallet-id",
		WalletName:     "Test Wallet",
		OwnerId:        "owner-id",
		InitialBalance: 100000,
		Currency:       "IDR",
	}

	output := mapper.WalletModelToCreateWalletOutput(wallet)

	if output.Wallet != wallet {
		t.Errorf("Expected Wallet pointer to match input")
	}
}

func TestCreateWalletPbtoCreateWalletInput(t *testing.T) {
	req := &pb.CreateWalletRequest{
		WalletName:     "Test Wallet",
		InitialBalance: 100000,
		Currency:       "IDR",
		OwnerId:        "owner-id",
	}

	input := mapper.CreateWalletPbtoCreateWalletInput(req)

	if input.WalletName != "Test Wallet" {
		t.Errorf("Expected WalletName to be 'Test Wallet', got %s", input.WalletName)
	}
	if input.InitialBalance != 100000 {
		t.Errorf("Expected InitialBalance to be 100000, got %d", input.InitialBalance)
	}
	if input.Currency != "IDR" {
		t.Errorf("Expected Currency to be 'IDR', got %s", input.Currency)
	}
	if input.OwnerId != "owner-id" {
		t.Errorf("Expected OwnerId to be 'owner-id', got %s", input.OwnerId)
	}
}

func TestCreateWalletResultToPb(t *testing.T) {
	out := &dto.CreateWalletOutput{
		Wallet: &model.Wallet{
			Id:             "test-wallet-id",
			WalletName:     "Test Wallet",
			OwnerId:        "owner-id",
			InitialBalance: 100000,
			Currency:       "IDR",
		},
	}

	resp := mapper.CreateWalletResultToPb(out)

	if resp.Wallet.Id != "test-wallet-id" {
		t.Errorf("Expected Id to be 'test-wallet-id', got %s", resp.Wallet.Id)
	}
	if resp.Wallet.Name != "Test Wallet" {
		t.Errorf("Expected Name to be 'Test Wallet', got %s", resp.Wallet.Name)
	}
	if resp.Wallet.OwnerId != "owner-id" {
		t.Errorf("Expected OwnerId to be 'owner-id', got %s", resp.Wallet.OwnerId)
	}
	if resp.Wallet.TotalBalance != 100000 {
		t.Errorf("Expected TotalBalance to be 100000, got %d", resp.Wallet.TotalBalance)
	}
	if resp.Wallet.Currency != "IDR" {
		t.Errorf("Expected Currency to be 'IDR', got %s", resp.Wallet.Currency)
	}
}

func TestUpdateWalletPbToUpdateWalletInput(t *testing.T) {
	req := &pb.UpdateWalletRequest{
		WalletId:   "test-wallet-id",
		WalletName: "New Name",
		Currency:   "USD",
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"wallet_name", "currency"}},
	}

	input := mapper.UpdateWalletPbToUpdateWalletInput(req)

	if input.WalletId != "test-wallet-id" {
		t.Errorf("Expected WalletId to be 'test-wallet-id', got %s", input.WalletId)
	}
	if input.WalletName != "New Name" {
		t.Errorf("Expected WalletName to be 'New Name', got %s", input.WalletName)
	}
	if input.Currency != "USD" {
		t.Errorf("Expected Currency to be 'USD', got %s", input.Currency)
	}
}
