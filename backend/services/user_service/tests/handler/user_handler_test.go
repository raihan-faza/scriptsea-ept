package handler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	handler "github.com/raihan-faza/scriptsea-ept/backend/services/user_service/internal/handler/grpc"
	"github.com/raihan-faza/scriptsea-ept/backend/services/user_service/pb"
	"github.com/raihan-faza/scriptsea-ept/backend/services/user_service/tests/mocks"
)

// =============================================================================
// CreateUser
// =============================================================================

func TestHandler_CreateUser(t *testing.T) {
	tests := map[string]struct {
		req       *pb.CreateUserRequest
		mockSetup func(mock *mocks.MockUserUsecase)
		wantErr   bool
	}{
		"success": {
			req: &pb.CreateUserRequest{
				Id:          "user-uuid-123",
				Username:    "john_doe",
				FirstName:   "John",
				LastName:    "Doe",
				PhoneNumber: func() *string { s := "+6281234567890"; return &s }(),
			},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					CreateUser(gomock.Any(), gomock.Any()).
					Return(&pb.CreateUserResponse{}, nil).
					Times(1)
			},
			wantErr: false,
		},
		"usecase error": {
			req: &pb.CreateUserRequest{
				Id:       "user-uuid-123",
				Username: "john_doe",
			},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					CreateUser(gomock.Any(), gomock.Any()).
					Return(nil, errors.New("usecase: failed to hash password")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := mocks.NewMockUserUsecase(ctrl)
			tc.mockSetup(mockUC)

			h := handler.NewUserHandler(mockUC)
			resp, err := h.CreateUser(context.Background(), tc.req)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
			}
		})
	}
}

// =============================================================================
// UpdateUser
// =============================================================================

func TestHandler_UpdateUser(t *testing.T) {
	tests := map[string]struct {
		req       *pb.UpdateUserRequest
		mockSetup func(mock *mocks.MockUserUsecase)
		wantErr   bool
		wantTrue  bool
	}{
		"success – with field mask": {
			req: &pb.UpdateUserRequest{
				UserId:     "user-uuid-001",
				Username:   "new_username",
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"username"}},
			},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					UpdateUser(gomock.Any(), gomock.Any()).
					Return(&pb.UpdateUserResponse{Success: true}, nil).
					Times(1)
			},
			wantErr:  false,
			wantTrue: true,
		},
		"success – no mask (all fields forwarded)": {
			req: &pb.UpdateUserRequest{
				UserId:    "user-uuid-002",
				Username:  "full_update",
				FirstName: "New",
				LastName:  "Name",
			},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					UpdateUser(gomock.Any(), gomock.Any()).
					Return(&pb.UpdateUserResponse{Success: true}, nil).
					Times(1)
			},
			wantErr:  false,
			wantTrue: true,
		},
		"usecase error": {
			req: &pb.UpdateUserRequest{
				UserId:   "nonexistent",
				Username: "someone",
			},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					UpdateUser(gomock.Any(), gomock.Any()).
					Return(nil, errors.New("record not found")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := mocks.NewMockUserUsecase(ctrl)
			tc.mockSetup(mockUC)

			h := handler.NewUserHandler(mockUC)
			resp, err := h.UpdateUser(context.Background(), tc.req)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.wantTrue, resp.Success)
			}
		})
	}
}

// =============================================================================
// DeleteUser
// =============================================================================

func TestHandler_DeleteUser(t *testing.T) {
	tests := map[string]struct {
		req       *pb.DeleteUserRequest
		mockSetup func(mock *mocks.MockUserUsecase)
		wantErr   bool
	}{
		"success": {
			req: &pb.DeleteUserRequest{UserId: "user-uuid-003"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					DeleteUser(gomock.Any(), gomock.Any()).
					Return(&pb.DeleteUserResponse{Success: true}, nil).
					Times(1)
			},
			wantErr: false,
		},
		"usecase error": {
			req: &pb.DeleteUserRequest{UserId: "ghost-user"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					DeleteUser(gomock.Any(), gomock.Any()).
					Return(nil, errors.New("user not found")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := mocks.NewMockUserUsecase(ctrl)
			tc.mockSetup(mockUC)

			h := handler.NewUserHandler(mockUC)
			resp, err := h.DeleteUser(context.Background(), tc.req)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				require.NoError(t, err)
				assert.True(t, resp.Success)
			}
		})
	}
}

// =============================================================================
// GetUser
// =============================================================================

func TestHandler_GetUser(t *testing.T) {
	tests := map[string]struct {
		req       *pb.GetUserRequest
		mockSetup func(mock *mocks.MockUserUsecase)
		wantErr   bool
	}{
		"success": {
			req: &pb.GetUserRequest{UserId: "user-uuid-007"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "user-uuid-007").
					Return(&pb.GetUserResponse{Success: true}, nil).
					Times(1)
			},
			wantErr: false,
		},
		"usecase error": {
			req: &pb.GetUserRequest{UserId: "ghost-user"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "ghost-user").
					Return(nil, errors.New("record not found")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := mocks.NewMockUserUsecase(ctrl)
			tc.mockSetup(mockUC)

			h := handler.NewUserHandler(mockUC)
			resp, err := h.GetUser(context.Background(), tc.req)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				require.NoError(t, err)
				assert.True(t, resp.Success)
			}
		})
	}
}

// =============================================================================
// mapUserError — branch coverage
// =============================================================================

func TestMapUserError(t *testing.T) {
	tests := map[string]struct {
		name         string
		req          *pb.GetUserRequest
		mockSetup    func(mock *mocks.MockUserUsecase)
		wantErr      bool
		errContains  string
	}{
		"nil error – no error propagated": {
			req: &pb.GetUserRequest{UserId: "uid-1"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "uid-1").
					Return(&pb.GetUserResponse{Success: true}, nil).
					Times(1)
			},
			wantErr: false,
		},
		"unauthorized branch": {
			req: &pb.GetUserRequest{UserId: "uid-2"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "uid-2").
					Return(nil, errors.New("unauthorized access")).
					Times(1)
			},
			wantErr:     true,
			errContains: "unauthorized",
		},
		"not found branch": {
			req: &pb.GetUserRequest{UserId: "uid-3"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "uid-3").
					Return(nil, errors.New("record not found")).
					Times(1)
			},
			wantErr:     true,
			errContains: "not found",
		},
		"duplicate key branch": {
			req: &pb.GetUserRequest{UserId: "uid-4"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "uid-4").
					Return(nil, errors.New("23505: duplicate key value")).
					Times(1)
			},
			wantErr:     true,
			errContains: "already exists",
		},
		"already grpc status – passed through": {
			req: &pb.GetUserRequest{UserId: "uid-6"},
			mockSetup: func(mock *mocks.MockUserUsecase) {
				mock.EXPECT().
					GetUser(gomock.Any(), "uid-6").
					Return(nil, status.Error(codes.NotFound, "already a grpc status error")).
					Times(1)
			},
			wantErr:     true,
			errContains: "already a grpc status error",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := mocks.NewMockUserUsecase(ctrl)
			tc.mockSetup(mockUC)

			h := handler.NewUserHandler(mockUC)
			resp, err := h.GetUser(context.Background(), tc.req)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
				if tc.errContains != "" {
					assert.ErrorContains(t, err, tc.errContains)
				}
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
			}
		})
	}
}
