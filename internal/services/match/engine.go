package match

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
)

// MatchEngine 匹配引擎
type MatchEngine struct {
	service *Service
}

// NewMatchEngine 创建匹配引擎
func NewMatchEngine(service *Service) *MatchEngine {
	return &MatchEngine{service: service}
}

// TryMatch 尝试匹配
func (e *MatchEngine) TryMatch(req *MatchRequest) (*MatchResponse, error) {
	// 获取相同难度的匹配请求
	candidates := e.getCandidates(req.Difficulty)

	if len(candidates) < 1 {
		// 没有足够的候选人，等待更多用户
		return nil, errors.New("等待更多用户加入匹配")
	}

	// 按时间排序，优先匹配等待时间长的用户
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
	})

	// 选择前2个用户进行匹配
	matchedUsers := candidates[:2]

	// 创建匹配记录
	match, err := e.createMatch(matchedUsers)
	if err != nil {
		return nil, err
	}

	// 从匹配池中移除已匹配的用户
	e.removeMatchedUsers(matchedUsers)

	return match, nil
}

// getCandidates 获取匹配候选人
func (e *MatchEngine) getCandidates(difficulty int) []*MatchRequest {
	e.service.poolMutex.RLock()
	defer e.service.poolMutex.RUnlock()

	var candidates []*MatchRequest
	for _, req := range e.service.matchPool {
		if req.Difficulty == difficulty {
			candidates = append(candidates, req)
		}
	}

	return candidates
}

// createMatch 创建匹配记录
func (e *MatchEngine) createMatch(users []*MatchRequest) (*MatchResponse, error) {
	// 创建匹配记录
	match := &database.Match{
		Status:     "matched",
		Difficulty: users[0].Difficulty,
		MaxUsers:   len(users),
	}

	if err := e.service.db.Create(match).Error; err != nil {
		return nil, fmt.Errorf("创建匹配记录失败: %w", err)
	}

	// 添加参与者
	var userIDs []uint
	for _, user := range users {
		participant := &database.MatchParticipant{
			MatchID:  match.ID,
			UserID:   user.UserID,
			JoinedAt: time.Now(),
		}

		if err := e.service.db.Create(participant).Error; err != nil {
			return nil, fmt.Errorf("添加参与者失败: %w", err)
		}

		userIDs = append(userIDs, user.UserID)
	}

	return &MatchResponse{
		MatchID:    match.ID,
		UserIDs:    userIDs,
		Difficulty: match.Difficulty,
		CreatedAt:  match.CreatedAt,
	}, nil
}

// removeMatchedUsers 从匹配池中移除已匹配的用户
func (e *MatchEngine) removeMatchedUsers(users []*MatchRequest) {
	e.service.poolMutex.Lock()
	defer e.service.poolMutex.Unlock()

	for _, user := range users {
		delete(e.service.matchPool, user.ID)
	}
}

// StartMatching 开始匹配流程（后台任务）
func (e *MatchEngine) StartMatching() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e.processMatchPool()
	}
}

// processMatchPool 处理匹配池
func (e *MatchEngine) processMatchPool() {
	e.service.poolMutex.RLock()
	pool := make(map[string]*MatchRequest)
	for k, v := range e.service.matchPool {
		pool[k] = v
	}
	e.service.poolMutex.RUnlock()

	// 按难度分组
	difficultyGroups := make(map[int][]*MatchRequest)
	for _, req := range pool {
		difficultyGroups[req.Difficulty] = append(difficultyGroups[req.Difficulty], req)
	}

	// 处理每个难度组
	for _, users := range difficultyGroups {
		if len(users) >= 2 {
			// 有足够的用户，尝试匹配
			matchedUsers := users[:2]
			_, err := e.createMatch(matchedUsers)
			if err == nil {
				// 匹配成功，从池中移除
				e.removeMatchedUsers(matchedUsers)
			}
		}
	}
}
