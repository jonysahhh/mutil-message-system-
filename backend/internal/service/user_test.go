package service

import (
	"context"
	"fmt"
	"testing"

	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestUserService_CreateUser(t *testing.T) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建用户仓库和服务
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := NewUserService(userRepo, testDB.DB)

	tests := []struct {
		name    string
		user    *model.User
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid user",
			user: &model.User{
				Username: "testuser",
				Email:    "test@example.com",
				FullName: "Test User",
				Status:   model.StatusActive,
			},
			wantErr: false,
		},
		{
			name: "empty username",
			user: &model.User{
				Username: "",
				Email:    "test@example.com",
				FullName: "Test User",
				Status:   model.StatusActive,
			},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "invalid email",
			user: &model.User{
				Username: "testuser",
				Email:    "invalid-email",
				FullName: "Test User",
				Status:   model.StatusActive,
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清理数据库
			testDB.Cleanup()

			// 设置密码
			if tt.user.Username != "" {
				err := tt.user.SetPassword("password123")
				require.NoError(t, err)
			}

			// 执行测试
			err := userService.CreateUser(context.Background(), tt.user)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotZero(t, tt.user.ID)
				assert.NotZero(t, tt.user.CreatedAt)
			}
		})
	}
}

func TestUserService_GetUser(t *testing.T) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建用户仓库和服务
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := NewUserService(userRepo, testDB.DB)

	// 创建测试用户
	testUser := testutil.CreateTestUser(t, testDB.DB)

	tests := []struct {
		name    string
		userID  string
		wantErr bool
	}{
		{
			name:    "existing user",
			userID:  testUser.ID,
			wantErr: false,
		},
		{
			name:    "non-existing user",
			userID:  "999",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := userService.GetUser(context.Background(), tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.userID, user.ID)
			}
		})
	}
}

func TestUserService_UpdateUser(t *testing.T) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建用户仓库和服务
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := NewUserService(userRepo, testDB.DB)

	// 创建测试用户
	testUser := testutil.CreateTestUser(t, testDB.DB)

	t.Run("update user info", func(t *testing.T) {
		// 更新用户信息
		testUser.FullName = "Updated Name"
		testUser.Email = "updated@example.com"

		err := userService.UpdateUser(context.Background(), testUser)
		assert.NoError(t, err)

		// 验证更新
		updatedUser, err := userService.GetUser(context.Background(), testUser.ID)
		assert.NoError(t, err)
		assert.Equal(t, "Updated Name", updatedUser.FullName)
		assert.Equal(t, "updated@example.com", updatedUser.Email)
	})

	t.Run("update non-existing user", func(t *testing.T) {
		nonExistingUser := &model.User{
			ID:       "999",
			Username: "nonexisting",
			Email:    "nonexisting@example.com",
		}

		err := userService.UpdateUser(context.Background(), nonExistingUser)
		assert.Error(t, err)
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建用户仓库和服务
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := NewUserService(userRepo, testDB.DB)

	// 创建测试用户
	testUser := testutil.CreateTestUser(t, testDB.DB)

	t.Run("delete existing user", func(t *testing.T) {
		err := userService.DeleteUser(context.Background(), testUser.ID)
		assert.NoError(t, err)

		// 验证用户已删除
		_, err = userService.GetUser(context.Background(), testUser.ID)
		assert.Error(t, err)
	})

	t.Run("delete non-existing user", func(t *testing.T) {
		err := userService.DeleteUser(context.Background(), "999")
		assert.Error(t, err)
	})
}

func TestUserService_GetUsers(t *testing.T) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建用户仓库和服务
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := NewUserService(userRepo, testDB.DB)

	// 创建多个测试用户
	users := make([]*model.User, 3)
	for i := 0; i < 3; i++ {
		user := &model.User{
			Username: fmt.Sprintf("user%d", i+1),
			Email:    fmt.Sprintf("user%d@example.com", i+1),
			FullName: fmt.Sprintf("User %d", i+1),
			Status:   model.StatusActive,
		}
		err := user.SetPassword("password123")
		require.NoError(t, err)

		err = testDB.DB.Create(user).Error
		require.NoError(t, err)
		users[i] = user
	}

	t.Run("get all users", func(t *testing.T) {
		filter := &UserFilter{
			Page: 1,
			Size: 10,
		}

		userList, total, err := userService.GetUsers(context.Background(), filter)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), total)
		assert.Len(t, userList, 3)
	})

	t.Run("get users with pagination", func(t *testing.T) {
		filter := &UserFilter{
			Page: 1,
			Size: 2,
		}

		userList, total, err := userService.GetUsers(context.Background(), filter)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), total)
		assert.Len(t, userList, 2)
	})

	t.Run("get users with username filter", func(t *testing.T) {
		filter := &UserFilter{
			Username: "user1",
			Page:     1,
			Size:     10,
		}

		userList, total, err := userService.GetUsers(context.Background(), filter)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, userList, 1)
		assert.Equal(t, "user1", userList[0].Username)
	})
}

func TestUserService_ValidateUser(t *testing.T) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建用户仓库和服务
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := NewUserService(userRepo, testDB.DB)

	tests := []struct {
		name    string
		user    *model.User
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid user",
			user: &model.User{
				Username: "validuser",
				Email:    "valid@example.com",
				FullName: "Valid User",
			},
			wantErr: false,
		},
		{
			name: "empty username",
			user: &model.User{
				Username: "",
				Email:    "valid@example.com",
				FullName: "Valid User",
			},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "invalid email",
			user: &model.User{
				Username: "validuser",
				Email:    "invalid-email",
				FullName: "Valid User",
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "username too short",
			user: &model.User{
				Username: "ab",
				Email:    "valid@example.com",
				FullName: "Valid User",
			},
			wantErr: true,
			errMsg:  "username must be at least 3 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := userService.validateUser(tt.user)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSetPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(string(hash))
}
