package match

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service 匹配服务
type Service struct {
	db          *gorm.DB
	matchPool   map[string]*MatchRequest
	poolMutex   sync.RWMutex
	matchEngine *MatchEngine
}

// MatchRequest 匹配请求
type MatchRequest struct {
	ID         string    `json:"id"`
	UserID     uint      `json:"user_id"`
	Difficulty int       `json:"difficulty"`
	CreatedAt  time.Time `json:"created_at"`
}

// MatchResponse 匹配响应
type MatchResponse struct {
	MatchID    uint      `json:"match_id"`
	UserIDs    []uint    `json:"user_ids"`
	Difficulty int       `json:"difficulty"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateRoomRequest 创建房间请求
type CreateRoomRequest struct {
	Difficulty int `json:"difficulty" binding:"required,min=1,max=5"`
	MaxUsers   int `json:"max_users" binding:"required,min=2,max=8"`
}

// JoinRoomRequest 加入房间请求
type JoinRoomRequest struct {
	RoomID string `json:"room_id" binding:"required"`
}

// NewService 创建匹配服务
func NewService(db *gorm.DB) *Service {
	service := &Service{
		db:        db,
		matchPool: make(map[string]*MatchRequest),
	}
	service.matchEngine = NewMatchEngine(service)
	return service
}

// JoinMatch 加入匹配池
func (s *Service) JoinMatch(userID uint, difficulty int) (*MatchResponse, error) {
	// 检查用户是否已在匹配池中
	s.poolMutex.Lock()
	for _, req := range s.matchPool {
		if req.UserID == userID {
			s.poolMutex.Unlock()
			return nil, errors.New("用户已在匹配池中")
		}
	}
	s.poolMutex.Unlock()

	// 创建匹配请求
	matchID := uuid.New().String()
	req := &MatchRequest{
		ID:         matchID,
		UserID:     userID,
		Difficulty: difficulty,
		CreatedAt:  time.Now(),
	}

	// 添加到匹配池
	s.poolMutex.Lock()
	s.matchPool[matchID] = req
	s.poolMutex.Unlock()

	// 尝试匹配
	response, err := s.matchEngine.TryMatch(req)
	if err != nil {
		// 如果匹配失败，从池中移除
		s.poolMutex.Lock()
		delete(s.matchPool, matchID)
		s.poolMutex.Unlock()
		return nil, err
	}

	return response, nil
}

// CancelMatch 取消匹配
func (s *Service) CancelMatch(userID uint) error {
	s.poolMutex.Lock()
	defer s.poolMutex.Unlock()

	// 查找并移除用户的匹配请求
	for id, req := range s.matchPool {
		if req.UserID == userID {
			delete(s.matchPool, id)
			return nil
		}
	}

	return errors.New("用户不在匹配池中")
}

// CreateRoom 创建自定义房间
func (s *Service) CreateRoom(userID uint, req *CreateRoomRequest) (*MatchResponse, error) {
	// 创建匹配记录
	match := &database.Match{
		Status:     "waiting",
		Difficulty: req.Difficulty,
		MaxUsers:   req.MaxUsers,
	}

	if err := s.db.Create(match).Error; err != nil {
		return nil, fmt.Errorf("创建房间失败: %w", err)
	}

	// 添加创建者到参与者列表
	participant := &database.MatchParticipant{
		MatchID:  match.ID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}

	if err := s.db.Create(participant).Error; err != nil {
		return nil, fmt.Errorf("添加参与者失败: %w", err)
	}

	return &MatchResponse{
		MatchID:    match.ID,
		UserIDs:    []uint{userID},
		Difficulty: req.Difficulty,
		CreatedAt:  match.CreatedAt,
	}, nil
}

// JoinRoom 加入房间
func (s *Service) JoinRoom(userID uint, roomID string) (*MatchResponse, error) {
	// 解析房间ID
	var matchID uint
	if _, err := fmt.Sscanf(roomID, "%d", &matchID); err != nil {
		return nil, errors.New("无效的房间ID")
	}

	// 查找房间
	var match database.Match
	if err := s.db.First(&match, matchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("房间不存在")
		}
		return nil, fmt.Errorf("查询房间失败: %w", err)
	}

	// 检查房间状态
	if match.Status != "waiting" {
		return nil, errors.New("房间已满或已开始")
	}

	// 检查用户是否已在房间中
	var existingParticipant database.MatchParticipant
	if err := s.db.Where("match_id = ? AND user_id = ?", matchID, userID).First(&existingParticipant).Error; err == nil {
		return nil, errors.New("用户已在房间中")
	}

	// 检查房间是否已满
	var participantCount int64
	if err := s.db.Model(&database.MatchParticipant{}).Where("match_id = ?", matchID).Count(&participantCount).Error; err != nil {
		return nil, fmt.Errorf("查询参与者数量失败: %w", err)
	}

	if int(participantCount) >= match.MaxUsers {
		return nil, errors.New("房间已满")
	}

	// 添加参与者
	participant := &database.MatchParticipant{
		MatchID:  matchID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}

	if err := s.db.Create(participant).Error; err != nil {
		return nil, fmt.Errorf("加入房间失败: %w", err)
	}

	// 获取所有参与者
	var participants []database.MatchParticipant
	if err := s.db.Where("match_id = ?", matchID).Find(&participants).Error; err != nil {
		return nil, fmt.Errorf("查询参与者失败: %w", err)
	}

	var userIDs []uint
	for _, p := range participants {
		userIDs = append(userIDs, p.UserID)
	}

	return &MatchResponse{
		MatchID:    matchID,
		UserIDs:    userIDs,
		Difficulty: match.Difficulty,
		CreatedAt:  match.CreatedAt,
	}, nil
}

// GetMatchPool 获取匹配池状态（调试用）
func (s *Service) GetMatchPool() map[string]*MatchRequest {
	s.poolMutex.RLock()
	defer s.poolMutex.RUnlock()

	pool := make(map[string]*MatchRequest)
	for k, v := range s.matchPool {
		pool[k] = v
	}
	return pool
}

// StartMatching 启动匹配引擎
func (s *Service) StartMatching() {
	s.matchEngine.StartMatching()
}
