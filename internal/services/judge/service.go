package judge

import (
	"encoding/json"
	"fmt"
	"time"
)

// Service 判题服务
type Service struct {
	// 可扩展：如 docker client、配置等
}

// JudgeRequest 判题请求
type JudgeRequest struct {
	Code        string `json:"code"`
	Language    string `json:"language"`
	TimeLimit   int    `json:"time_limit"`
	MemoryLimit int    `json:"memory_limit"`
	TestCases   string `json:"test_cases"`
}


// JudgeResult 判题结果
type JudgeResult struct {
	Status   string `json:"status"`
	Score    int    `json:"score"`
	Runtime  int    `json:"runtime"`
	Memory   int    `json:"memory"`
	ErrorMsg string `json:"error_msg"`
}

// TestCase 测试用例
type TestCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// NewService 创建判题服务
func NewService() *Service {
	return &Service{}
}

// Judge 执行判题
func (s *Service) Judge(req *JudgeRequest) (*JudgeResult, error) {
	// 解析测试用例
	var testCases []TestCase
	if err := json.Unmarshal([]byte(req.TestCases), &testCases); err != nil {
		return nil, fmt.Errorf("解析测试用例失败: %w", err)
	}

	// 模拟判题过程
	// 在实际实现中，这里会调用Docker沙盒执行代码
	result := &JudgeResult{
		Status:   "accepted",
		Score:    100,
		Runtime:  100,  // 毫秒
		Memory:   1024, // KB
		ErrorMsg: "",
	}

	// 模拟执行时间
	time.Sleep(100 * time.Millisecond)

	// 这里应该实现真正的代码执行逻辑
	// 1. 创建Docker容器
	// 2. 将代码写入容器
	// 3. 执行代码
	// 4. 检查输出结果
	// 5. 返回判题结果

	return result, nil
}

// JudgeWithSandbox 使用沙盒判题（实际实现）
func (s *Service) JudgeWithSandbox(req *JudgeRequest) (*JudgeResult, error) {
	// TODO: 实现Docker沙盒判题
	// 1. 根据语言选择对应的Docker镜像
	// 2. 创建容器并设置资源限制
	// 3. 将代码和测试用例写入容器
	// 4. 执行代码并收集结果
	// 5. 比较输出结果
	// 6. 返回判题结果

	return s.Judge(req) // 临时使用模拟实现
}


