package battle

import (
	"errors"
	"fmt"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"github.com/AAAxianyu/CodeRoulette-be/internal/services/judge"
	"gorm.io/gorm"
)

// Service 对战服务
type Service struct {
	db           *gorm.DB
	judgeService *judge.Service
}

// BattleStatus 对战状态
type BattleStatus struct {
	ID           uint       `json:"id"`
	ProblemID    uint       `json:"problem_id"`
	Problem      Problem    `json:"problem"`
	Status       string     `json:"status"`
	Participants []User     `json:"participants"`
	WinnerID     *uint      `json:"winner_id,omitempty"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	Duration     int        `json:"duration"`
}

// Problem 题目信息
type Problem struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Difficulty  int    `json:"difficulty"`
	TimeLimit   int    `json:"time_limit"`
	MemoryLimit int    `json:"memory_limit"`
}

// User 用户信息
type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// SubmitCodeRequest 提交代码请求
type SubmitCodeRequest struct {
	Code     string `json:"code" binding:"required"`
	Language string `json:"language" binding:"required"`
}

// UseSkillCardRequest 使用技能卡请求
type UseSkillCardRequest struct {
	SkillCardID uint `json:"skill_card_id" binding:"required"`
}

// NewService 创建对战服务
func NewService(db *gorm.DB) *Service {
	return &Service{
		db:           db,
		judgeService: judge.NewService(),
	}
}

// CreateBattle 创建对战
func (s *Service) CreateBattle(problemID uint, userIDs []uint) (*BattleStatus, error) {
	// 获取题目信息
	var problem database.Problem
	if err := s.db.First(&problem, problemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("题目不存在")
		}
		return nil, fmt.Errorf("查询题目失败: %w", err)
	}

	// 创建对战记录
	battle := &database.Battle{
		ProblemID: problemID,
		Status:    "waiting",
	}

	if err := s.db.Create(battle).Error; err != nil {
		return nil, fmt.Errorf("创建对战失败: %w", err)
	}

	// 获取用户信息
	var users []database.User
	if err := s.db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 构建响应
	participants := make([]User, len(users))
	for i, user := range users {
		participants[i] = User{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
		}
	}

	problemInfo := Problem{
		ID:          problem.ID,
		Title:       problem.Title,
		Description: problem.Description,
		Difficulty:  problem.Difficulty,
		TimeLimit:   problem.TimeLimit,
		MemoryLimit: problem.MemoryLimit,
	}

	return &BattleStatus{
		ID:           battle.ID,
		ProblemID:    battle.ProblemID,
		Problem:      problemInfo,
		Status:       battle.Status,
		Participants: participants,
		WinnerID:     battle.WinnerID,
		StartedAt:    battle.StartedAt,
		FinishedAt:   battle.FinishedAt,
		Duration:     battle.Duration,
	}, nil
}

// GetBattleStatus 获取对战状态
func (s *Service) GetBattleStatus(battleID uint) (*BattleStatus, error) {
	var battle database.Battle
	if err := s.db.Preload("Problem").First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("对战不存在")
		}
		return nil, fmt.Errorf("查询对战失败: %w", err)
	}

	// 获取参与者信息
	var submissions []database.BattleSubmission
	if err := s.db.Preload("User").Where("battle_id = ?", battleID).Find(&submissions).Error; err != nil {
		return nil, fmt.Errorf("查询参与者失败: %w", err)
	}

	// 构建参与者列表
	participants := make([]User, len(submissions))
	for i, submission := range submissions {
		participants[i] = User{
			ID:       submission.User.ID,
			Username: submission.User.Username,
			Nickname: submission.User.Nickname,
			Avatar:   submission.User.Avatar,
		}
	}

	problemInfo := Problem{
		ID:          battle.Problem.ID,
		Title:       battle.Problem.Title,
		Description: battle.Problem.Description,
		Difficulty:  battle.Problem.Difficulty,
		TimeLimit:   battle.Problem.TimeLimit,
		MemoryLimit: battle.Problem.MemoryLimit,
	}

	return &BattleStatus{
		ID:           battle.ID,
		ProblemID:    battle.ProblemID,
		Problem:      problemInfo,
		Status:       battle.Status,
		Participants: participants,
		WinnerID:     battle.WinnerID,
		StartedAt:    battle.StartedAt,
		FinishedAt:   battle.FinishedAt,
		Duration:     battle.Duration,
	}, nil
}

// StartBattle 开始对战
func (s *Service) StartBattle(battleID uint) error {
	var battle database.Battle
	if err := s.db.First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("对战不存在")
		}
		return fmt.Errorf("查询对战失败: %w", err)
	}

	if battle.Status != "waiting" {
		return errors.New("对战已开始或已结束")
	}

	now := time.Now()
	if err := s.db.Model(&battle).Updates(map[string]interface{}{
		"status":     "active",
		"started_at": &now,
	}).Error; err != nil {
		return fmt.Errorf("开始对战失败: %w", err)
	}

	return nil
}

// SubmitCode 提交代码
func (s *Service) SubmitCode(battleID, userID uint, req *SubmitCodeRequest) error {
	// 检查对战状态
	var battle database.Battle
	if err := s.db.First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("对战不存在")
		}
		return fmt.Errorf("查询对战失败: %w", err)
	}

	if battle.Status != "active" {
		return errors.New("对战未开始或已结束")
	}

	// 检查是否已提交
	var existingSubmission database.BattleSubmission
	if err := s.db.Where("battle_id = ? AND user_id = ?", battleID, userID).First(&existingSubmission).Error; err == nil {
		return errors.New("已提交过代码")
	}

	// 创建提交记录
	submission := &database.BattleSubmission{
		BattleID:    battleID,
		UserID:      userID,
		Code:        req.Code,
		Language:    req.Language,
		Status:      "pending",
		SubmittedAt: time.Now(),
	}

	if err := s.db.Create(submission).Error; err != nil {
		return fmt.Errorf("创建提交记录失败: %w", err)
	}

	// 异步判题
	go s.judgeSubmission(submission)

	return nil
}

// UseSkillCard 使用技能卡
func (s *Service) UseSkillCard(battleID, userID uint, req *UseSkillCardRequest) error {
	// 检查对战状态
	var battle database.Battle
	if err := s.db.First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("对战不存在")
		}
		return fmt.Errorf("查询对战失败: %w", err)
	}

	if battle.Status != "active" {
		return errors.New("对战未开始或已结束")
	}

	// 检查用户是否拥有该技能卡
	var userSkillCard database.UserSkillCard
	if err := s.db.Where("user_id = ? AND skill_card_id = ? AND quantity > 0", userID, req.SkillCardID).First(&userSkillCard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("技能卡不存在或数量不足")
		}
		return fmt.Errorf("查询技能卡失败: %w", err)
	}

	// 减少技能卡数量
	if err := s.db.Model(&userSkillCard).Update("quantity", userSkillCard.Quantity-1).Error; err != nil {
		return fmt.Errorf("使用技能卡失败: %w", err)
	}

	// TODO: 实现技能卡效果逻辑

	return nil
}

// judgeSubmission 判题
func (s *Service) judgeSubmission(submission *database.BattleSubmission) {
	// 更新状态为运行中
	s.db.Model(submission).Update("status", "running")

	// 获取题目信息
	var battle database.Battle
	if err := s.db.Preload("Problem").First(&battle, submission.BattleID).Error; err != nil {
		s.db.Model(submission).Updates(map[string]interface{}{
			"status":    "runtime_error",
			"error_msg": "获取题目信息失败",
		})
		return
	}

	// 执行判题
	result, err := s.judgeService.Judge(&judge.JudgeRequest{
		Code:        submission.Code,
		Language:    submission.Language,
		TimeLimit:   battle.Problem.TimeLimit,
		MemoryLimit: battle.Problem.MemoryLimit,
		TestCases:   battle.Problem.TestCases,
	})

	// 更新提交结果
	updates := map[string]interface{}{
		"status":    result.Status,
		"score":     result.Score,
		"runtime":   result.Runtime,
		"memory":    result.Memory,
		"error_msg": result.ErrorMsg,
	}

	if err != nil {
		updates["status"] = "runtime_error"
		updates["error_msg"] = err.Error()
	}

	s.db.Model(submission).Updates(updates)

	// 检查是否所有用户都已提交
	s.checkBattleCompletion(submission.BattleID)
}

// checkBattleCompletion 检查对战是否完成
func (s *Service) checkBattleCompletion(battleID uint) {
	// 获取对战信息
	var battle database.Battle
	if err := s.db.First(&battle, battleID).Error; err != nil {
		return
	}

	// 获取所有提交
	var submissions []database.BattleSubmission
	if err := s.db.Where("battle_id = ?", battleID).Find(&submissions).Error; err != nil {
		return
	}

	// 检查是否所有提交都已完成
	allCompleted := true
	for _, submission := range submissions {
		if submission.Status == "pending" || submission.Status == "running" {
			allCompleted = false
			break
		}
	}

	if allCompleted {
		// 确定获胜者
		var winner *database.BattleSubmission
		for _, submission := range submissions {
			if submission.Status == "accepted" {
				if winner == nil || submission.Score > winner.Score ||
					(submission.Score == winner.Score && submission.Runtime < winner.Runtime) {
					winner = &submission
				}
			}
		}

		// 更新对战状态
		updates := map[string]interface{}{
			"status":      "finished",
			"finished_at": time.Now(),
		}

		if winner != nil {
			updates["winner_id"] = winner.UserID
		}

		// 计算持续时间
		if battle.StartedAt != nil {
			duration := int(time.Since(*battle.StartedAt).Seconds())
			updates["duration"] = duration
		}

		s.db.Model(&battle).Updates(updates)
	}
}
