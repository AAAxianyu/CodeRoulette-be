package user

import (
	"errors"
	"fmt"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"github.com/AAAxianyu/CodeRoulette-be/pkg/utils"
	"gorm.io/gorm"
)

// Service 用户服务
type Service struct {
	db *gorm.DB
}

// NewService 创建用户服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Register 用户注册
func (s *Service) Register(req *RegisterRequest) (*UserResponse, error) {
	// 检查用户名是否已存在
	var existingUser database.User
	if err := s.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}
	// 检查邮箱是否已存在
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("邮箱已存在")
	}

	// 哈希密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("密码哈希失败: %w", err)
	}

	// 创建用户
	user := &database.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		Nickname: req.Nickname,
		Rating:   1200, // 初始评分
		Level:    1,    // 初始等级
		Exp:      0,    // 初始经验
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	return s.toUserResponse(user), nil
}

// Login 用户登录
func (s *Service) Login(req *LoginRequest) (*UserResponse, error) {
	var user database.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 验证密码
	valid, err := utils.VerifyPassword(req.Password, user.Password)
	if err != nil {
		return nil, fmt.Errorf("密码验证失败: %w", err)
	}
	if !valid {
		return nil, errors.New("用户名或密码错误")
	}

	return s.toUserResponse(&user), nil
}

// GetProfile 获取用户资料
func (s *Service) GetProfile(userID uint) (*UserResponse, error) {
	var user database.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return s.toUserResponse(&user), nil
}

// UpdateProfile 更新用户资料
func (s *Service) UpdateProfile(userID uint, req *UpdateProfileRequest) (*UserResponse, error) {
	var user database.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 更新字段
	updates := make(map[string]interface{})
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	if len(updates) > 0 {
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新用户资料失败: %w", err)
		}
	}

	// 重新查询用户
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return s.toUserResponse(&user), nil
}

// GetRankings 获取排行榜
func (s *Service) GetRankings(limit int) ([]*UserResponse, error) {
	var users []database.User
	if err := s.db.Order("rating DESC").Limit(limit).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询排行榜失败: %w", err)
	}

	var rankings []*UserResponse
	for _, user := range users {
		rankings = append(rankings, s.toUserResponse(&user))
	}

	return rankings, nil
}

// toUserResponse 转换为用户响应
func (s *Service) toUserResponse(user *database.User) *UserResponse {
	return &UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Rating:   user.Rating,
		Level:    user.Level,
		Exp:      user.Exp,
	}
}
