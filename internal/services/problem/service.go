package problem

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"gorm.io/gorm"
)

// Service 题目服务
type Service struct {
	db *gorm.DB
}

// ProblemResponse 题目响应
type ProblemResponse struct {
	ID          uint     `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Difficulty  int      `json:"difficulty"`
	TimeLimit   int      `json:"time_limit"`
	MemoryLimit int      `json:"memory_limit"`
	Tags        []string `json:"tags"`
}

// CreateProblemRequest 创建题目请求
type CreateProblemRequest struct {
	Title       string     `json:"title" binding:"required,min=1,max=200"`
	Description string     `json:"description" binding:"required"`
	Difficulty  int        `json:"difficulty" binding:"required,min=1,max=5"`
	TimeLimit   int        `json:"time_limit" binding:"required,min=1000"`
	MemoryLimit int        `json:"memory_limit" binding:"required,min=64"`
	TestCases   []TestCase `json:"test_cases" binding:"required,min=1"`
	Solution    string     `json:"solution" binding:"required"`
	Tags        []string   `json:"tags"`
}

// TestCase 测试用例
type TestCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// NewService 创建题目服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// GetRandomProblem 获取随机题目
func (s *Service) GetRandomProblem(difficulty int) (*ProblemResponse, error) {
	var problems []database.Problem
	query := s.db.Where("is_active = ?", true)

	if difficulty > 0 {
		query = query.Where("difficulty = ?", difficulty)
	}

	if err := query.Find(&problems).Error; err != nil {
		return nil, fmt.Errorf("查询题目失败: %w", err)
	}

	if len(problems) == 0 {
		return nil, errors.New("没有可用的题目")
	}

	// 随机选择一道题目
	rand.Seed(time.Now().UnixNano())
	problem := problems[rand.Intn(len(problems))]

	return s.toProblemResponse(&problem), nil
}

// GetProblem 获取题目详情
func (s *Service) GetProblem(problemID uint) (*ProblemResponse, error) {
	var problem database.Problem
	if err := s.db.First(&problem, problemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("题目不存在")
		}
		return nil, fmt.Errorf("查询题目失败: %w", err)
	}

	return s.toProblemResponse(&problem), nil
}

// CreateProblem 创建题目
func (s *Service) CreateProblem(req *CreateProblemRequest) (*ProblemResponse, error) {
	// 序列化测试用例
	testCasesJSON, err := json.Marshal(req.TestCases)
	if err != nil {
		return nil, fmt.Errorf("序列化测试用例失败: %w", err)
	}

	// 序列化标签
	tagsJSON, err := json.Marshal(req.Tags)
	if err != nil {
		return nil, fmt.Errorf("序列化标签失败: %w", err)
	}

	// 创建题目
	problem := &database.Problem{
		Title:       req.Title,
		Description: req.Description,
		Difficulty:  req.Difficulty,
		TimeLimit:   req.TimeLimit,
		MemoryLimit: req.MemoryLimit,
		TestCases:   string(testCasesJSON),
		Solution:    req.Solution,
		Tags:        string(tagsJSON),
		IsActive:    true,
	}

	if err := s.db.Create(problem).Error; err != nil {
		return nil, fmt.Errorf("创建题目失败: %w", err)
	}

	return s.toProblemResponse(problem), nil
}

// GetProblems 获取题目列表
func (s *Service) GetProblems(page, pageSize int, difficulty int) ([]*ProblemResponse, int64, error) {
	query := s.db.Model(&database.Problem{}).Where("is_active = ?", true)

	if difficulty > 0 {
		query = query.Where("difficulty = ?", difficulty)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询题目总数失败: %w", err)
	}

	// 分页查询
	var problems []database.Problem
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&problems).Error; err != nil {
		return nil, 0, fmt.Errorf("查询题目列表失败: %w", err)
	}

	var responses []*ProblemResponse
	for _, problem := range problems {
		responses = append(responses, s.toProblemResponse(&problem))
	}

	return responses, total, nil
}

// UpdateProblem 更新题目
func (s *Service) UpdateProblem(problemID uint, req *CreateProblemRequest) (*ProblemResponse, error) {
	var problem database.Problem
	if err := s.db.First(&problem, problemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("题目不存在")
		}
		return nil, fmt.Errorf("查询题目失败: %w", err)
	}

	// 序列化测试用例
	testCasesJSON, err := json.Marshal(req.TestCases)
	if err != nil {
		return nil, fmt.Errorf("序列化测试用例失败: %w", err)
	}

	// 序列化标签
	tagsJSON, err := json.Marshal(req.Tags)
	if err != nil {
		return nil, fmt.Errorf("序列化标签失败: %w", err)
	}

	// 更新题目
	updates := map[string]interface{}{
		"title":        req.Title,
		"description":  req.Description,
		"difficulty":   req.Difficulty,
		"time_limit":   req.TimeLimit,
		"memory_limit": req.MemoryLimit,
		"test_cases":   string(testCasesJSON),
		"solution":     req.Solution,
		"tags":         string(tagsJSON),
	}

	if err := s.db.Model(&problem).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新题目失败: %w", err)
	}

	// 重新查询题目
	if err := s.db.First(&problem, problemID).Error; err != nil {
		return nil, fmt.Errorf("查询题目失败: %w", err)
	}

	return s.toProblemResponse(&problem), nil
}

// DeleteProblem 删除题目
func (s *Service) DeleteProblem(problemID uint) error {
	var problem database.Problem
	if err := s.db.First(&problem, problemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("题目不存在")
		}
		return fmt.Errorf("查询题目失败: %w", err)
	}

	// 软删除
	if err := s.db.Model(&problem).Update("is_active", false).Error; err != nil {
		return fmt.Errorf("删除题目失败: %w", err)
	}

	return nil
}

// toProblemResponse 转换为题目响应
func (s *Service) toProblemResponse(problem *database.Problem) *ProblemResponse {
	// 解析标签
	var tags []string
	if problem.Tags != "" {
		json.Unmarshal([]byte(problem.Tags), &tags)
	}

	return &ProblemResponse{
		ID:          problem.ID,
		Title:       problem.Title,
		Description: problem.Description,
		Difficulty:  problem.Difficulty,
		TimeLimit:   problem.TimeLimit,
		MemoryLimit: problem.MemoryLimit,
		Tags:        tags,
	}
}

