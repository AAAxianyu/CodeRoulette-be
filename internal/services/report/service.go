package report

import (
	"errors"
	"fmt"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"gorm.io/gorm"
)

// Service 战报服务
type Service struct {
	db *gorm.DB
}

// ReportResponse 战报响应
type ReportResponse struct {
	ID        uint      `json:"id"`
	BattleID  uint      `json:"battle_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Analysis  string    `json:"analysis"`
	ViewCount int       `json:"view_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BattleReport 对战战报
type BattleReport struct {
	ID           uint         `json:"id"`
	ProblemID    uint         `json:"problem_id"`
	Problem      Problem      `json:"problem"`
	Status       string       `json:"status"`
	WinnerID     *uint        `json:"winner_id,omitempty"`
	Winner       *User        `json:"winner,omitempty"`
	Participants []User       `json:"participants"`
	Submissions  []Submission `json:"submissions"`
	StartedAt    *time.Time   `json:"started_at,omitempty"`
	FinishedAt   *time.Time   `json:"finished_at,omitempty"`
	Duration     int          `json:"duration"`
}

// Problem 题目信息
type Problem struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Difficulty  int    `json:"difficulty"`
}

// User 用户信息
type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// Submission 提交记录
type Submission struct {
	ID          uint      `json:"id"`
	UserID      uint      `json:"user_id"`
	User        User      `json:"user"`
	Code        string    `json:"code"`
	Language    string    `json:"language"`
	Status      string    `json:"status"`
	Score       int       `json:"score"`
	Runtime     int       `json:"runtime"`
	Memory      int       `json:"memory"`
	ErrorMsg    string    `json:"error_msg"`
	SubmittedAt time.Time `json:"submitted_at"`
}

// ReplayData 回放数据
type ReplayData struct {
	BattleID     uint            `json:"battle_id"`
	Problem      Problem         `json:"problem"`
	Participants []User          `json:"participants"`
	Submissions  []Submission    `json:"submissions"`
	Timeline     []TimelineEvent `json:"timeline"`
}

// TimelineEvent 时间线事件
type TimelineEvent struct {
	Timestamp int    `json:"timestamp"`
	Type      string `json:"type"`
	UserID    uint   `json:"user_id"`
	Data      string `json:"data"`
}

// NewService 创建战报服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// GetBattleReport 获取战报
func (s *Service) GetBattleReport(battleID uint) (*ReportResponse, error) {
	var report database.Report
	if err := s.db.Preload("Battle").First(&report, "battle_id = ?", battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("战报不存在")
		}
		return nil, fmt.Errorf("查询战报失败: %w", err)
	}

	return &ReportResponse{
		ID:        report.ID,
		BattleID:  report.BattleID,
		Title:     report.Title,
		Content:   report.Content,
		Analysis:  report.Analysis,
		ViewCount: report.ViewCount,
		CreatedAt: report.CreatedAt,
		UpdatedAt: report.UpdatedAt,
	}, nil
}

// GetBattleReplay 获取对战回放
func (s *Service) GetBattleReplay(battleID uint) (*ReplayData, error) {
	// 获取对战信息
	var battle database.Battle
	if err := s.db.Preload("Problem").Preload("Winner").First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("对战不存在")
		}
		return nil, fmt.Errorf("查询对战失败: %w", err)
	}

	// 获取参与者信息
	var submissions []database.BattleSubmission
	if err := s.db.Preload("User").Where("battle_id = ?", battleID).Find(&submissions).Error; err != nil {
		return nil, fmt.Errorf("查询提交记录失败: %w", err)
	}

	// 构建回放数据
	replayData := &ReplayData{
		BattleID: battleID,
		Problem: Problem{
			ID:          battle.Problem.ID,
			Title:       battle.Problem.Title,
			Description: battle.Problem.Description,
			Difficulty:  battle.Problem.Difficulty,
		},
		Participants: make([]User, 0),
		Submissions:  make([]Submission, 0),
		Timeline:     make([]TimelineEvent, 0),
	}

	// 构建参与者列表
	userMap := make(map[uint]User)
	for _, submission := range submissions {
		user := User{
			ID:       submission.User.ID,
			Username: submission.User.Username,
			Nickname: submission.User.Nickname,
			Avatar:   submission.User.Avatar,
		}
		userMap[submission.UserID] = user
		replayData.Participants = append(replayData.Participants, user)
	}

	// 构建提交记录
	for _, submission := range submissions {
		sub := Submission{
			ID:          submission.ID,
			UserID:      submission.UserID,
			User:        userMap[submission.UserID],
			Code:        submission.Code,
			Language:    submission.Language,
			Status:      submission.Status,
			Score:       submission.Score,
			Runtime:     submission.Runtime,
			Memory:      submission.Memory,
			ErrorMsg:    submission.ErrorMsg,
			SubmittedAt: submission.SubmittedAt,
		}
		replayData.Submissions = append(replayData.Submissions, sub)
	}

	// 构建时间线
	replayData.Timeline = s.buildTimeline(&battle, submissions)

	return replayData, nil
}

// GetBattleAnalysis AI分析战报
func (s *Service) GetBattleAnalysis(battleID uint) (string, error) {
	// 获取战报
	report, err := s.GetBattleReport(battleID)
	if err != nil {
		return "", err
	}

	// 如果已有分析结果，直接返回
	if report.Analysis != "" {
		return report.Analysis, nil
	}

	// 获取对战回放数据
	replayData, err := s.GetBattleReplay(battleID)
	if err != nil {
		return "", err
	}

	// 生成AI分析
	analysis := s.generateAIAnalysis(replayData)

	// 更新战报分析
	if err := s.db.Model(&database.Report{}).Where("battle_id = ?", battleID).Update("analysis", analysis).Error; err != nil {
		return "", fmt.Errorf("更新分析结果失败: %w", err)
	}

	return analysis, nil
}

// CreateReport 创建战报
func (s *Service) CreateReport(battleID uint, title, content string) (*ReportResponse, error) {
	// 检查对战是否存在
	var battle database.Battle
	if err := s.db.First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("对战不存在")
		}
		return nil, fmt.Errorf("查询对战失败: %w", err)
	}

	// 检查是否已有战报
	var existingReport database.Report
	if err := s.db.First(&existingReport, "battle_id = ?", battleID).Error; err == nil {
		return nil, errors.New("战报已存在")
	}

	// 创建战报
	report := &database.Report{
		BattleID:  battleID,
		Title:     title,
		Content:   content,
		ViewCount: 0,
	}

	if err := s.db.Create(report).Error; err != nil {
		return nil, fmt.Errorf("创建战报失败: %w", err)
	}

	return &ReportResponse{
		ID:        report.ID,
		BattleID:  report.BattleID,
		Title:     report.Title,
		Content:   report.Content,
		Analysis:  report.Analysis,
		ViewCount: report.ViewCount,
		CreatedAt: report.CreatedAt,
		UpdatedAt: report.UpdatedAt,
	}, nil
}

// IncrementViewCount 增加查看次数
func (s *Service) IncrementViewCount(battleID uint) error {
	return s.db.Model(&database.Report{}).Where("battle_id = ?", battleID).Update("view_count", gorm.Expr("view_count + 1")).Error
}

// buildTimeline 构建时间线
func (s *Service) buildTimeline(battle *database.Battle, submissions []database.BattleSubmission) []TimelineEvent {
	var events []TimelineEvent

	// 对战开始事件
	if battle.StartedAt != nil {
		events = append(events, TimelineEvent{
			Timestamp: 0,
			Type:      "battle_start",
			Data:      "对战开始",
		})
	}

	// 代码提交事件
	for _, submission := range submissions {
		timestamp := 0
		if battle.StartedAt != nil {
			timestamp = int(submission.SubmittedAt.Sub(*battle.StartedAt).Seconds())
		}

		events = append(events, TimelineEvent{
			Timestamp: timestamp,
			Type:      "code_submit",
			UserID:    submission.UserID,
			Data:      fmt.Sprintf("提交了 %s 代码", submission.Language),
		})

		// 判题结果事件
		if submission.Status != "pending" && submission.Status != "running" {
			events = append(events, TimelineEvent{
				Timestamp: timestamp + 1,
				Type:      "judge_result",
				UserID:    submission.UserID,
				Data:      fmt.Sprintf("判题结果: %s", submission.Status),
			})
		}
	}

	// 对战结束事件
	if battle.FinishedAt != nil {
		events = append(events, TimelineEvent{
			Timestamp: battle.Duration,
			Type:      "battle_end",
			Data:      "对战结束",
		})
	}

	return events
}

// generateAIAnalysis 生成AI分析
func (s *Service) generateAIAnalysis(replayData *ReplayData) string {
	// 这里应该调用AI服务进行战报分析
	// 目前返回模拟分析结果

	analysis := "## 战报分析\n\n"
	analysis += "### 对战概况\n"
	analysis += fmt.Sprintf("- 题目: %s (难度: %d)\n", replayData.Problem.Title, replayData.Problem.Difficulty)
	analysis += fmt.Sprintf("- 参与人数: %d\n", len(replayData.Participants))
	analysis += fmt.Sprintf("- 提交次数: %d\n\n", len(replayData.Submissions))

	analysis += "### 代码质量分析\n"
	for _, submission := range replayData.Submissions {
		analysis += fmt.Sprintf("- %s: %s (得分: %d, 运行时间: %dms)\n",
			submission.User.Username, submission.Status, submission.Score, submission.Runtime)
	}

	analysis += "\n### 建议\n"
	analysis += "- 建议多练习算法题以提高解题速度\n"
	analysis += "- 注意代码的边界条件处理\n"
	analysis += "- 可以尝试不同的算法思路\n"

	return analysis
}

