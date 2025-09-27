package spectator

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
)

// Service 观战服务
type Service struct {
	db               *gorm.DB
	connections      map[uint]map[*websocket.Conn]bool
	connectionsMutex sync.RWMutex
	broadcast        chan BroadcastMessage
}

// BroadcastMessage 广播消息
type BroadcastMessage struct {
	BattleID uint        `json:"battle_id"`
	Type     string      `json:"type"`
	Data     interface{} `json:"data"`
}

// CommentRequest 评论请求
type CommentRequest struct {
	Content   string `json:"content" binding:"required,min=1,max=200"`
	Timestamp int    `json:"timestamp" binding:"required,min=0"`
}

// CommentResponse 评论响应
type CommentResponse struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Content   string    `json:"content"`
	Timestamp int       `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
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
}

// User 用户信息
type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// NewService 创建观战服务
func NewService(db *gorm.DB) *Service {
	service := &Service{
		db:          db,
		connections: make(map[uint]map[*websocket.Conn]bool),
		broadcast:   make(chan BroadcastMessage, 256),
	}

	// 启动广播协程
	go service.broadcastMessages()

	return service
}

// JoinSpectator 加入观战
func (s *Service) JoinSpectator(battleID, userID uint, conn *websocket.Conn) error {
	// 检查对战是否存在
	var battle database.Battle
	if err := s.db.Preload("Problem").First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("对战不存在")
		}
		return fmt.Errorf("查询对战失败: %w", err)
	}

	// 检查用户是否已在观战
	var existingSpectator database.Spectator
	if err := s.db.Where("battle_id = ? AND user_id = ?", battleID, userID).First(&existingSpectator).Error; err == nil {
		return errors.New("用户已在观战中")
	}

	// 添加观战记录
	spectator := &database.Spectator{
		BattleID: battleID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}

	if err := s.db.Create(spectator).Error; err != nil {
		return fmt.Errorf("添加观战记录失败: %w", err)
	}

	// 添加WebSocket连接
	s.connectionsMutex.Lock()
	if s.connections[battleID] == nil {
		s.connections[battleID] = make(map[*websocket.Conn]bool)
	}
	s.connections[battleID][conn] = true
	s.connectionsMutex.Unlock()

	// 发送对战状态
	status, err := s.getBattleStatus(battleID)
	if err != nil {
		return err
	}

	s.sendToConnection(conn, BroadcastMessage{
		BattleID: battleID,
		Type:     "battle_status",
		Data:     status,
	})

	// 广播新观战者加入
	s.broadcastToBattle(battleID, BroadcastMessage{
		BattleID: battleID,
		Type:     "spectator_joined",
		Data:     map[string]interface{}{"user_id": userID},
	})

	return nil
}

// LeaveSpectator 离开观战
func (s *Service) LeaveSpectator(battleID, userID uint, conn *websocket.Conn) error {
	// 移除观战记录
	if err := s.db.Where("battle_id = ? AND user_id = ?", battleID, userID).Delete(&database.Spectator{}).Error; err != nil {
		return fmt.Errorf("移除观战记录失败: %w", err)
	}

	// 移除WebSocket连接
	s.connectionsMutex.Lock()
	if s.connections[battleID] != nil {
		delete(s.connections[battleID], conn)
		if len(s.connections[battleID]) == 0 {
			delete(s.connections, battleID)
		}
	}
	s.connectionsMutex.Unlock()

	// 广播观战者离开
	s.broadcastToBattle(battleID, BroadcastMessage{
		BattleID: battleID,
		Type:     "spectator_left",
		Data:     map[string]interface{}{"user_id": userID},
	})

	return nil
}

// SendComment 发送评论
func (s *Service) SendComment(battleID, userID uint, req *CommentRequest) (*CommentResponse, error) {
	// 检查对战是否存在
	var battle database.Battle
	if err := s.db.First(&battle, battleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("对战不存在")
		}
		return nil, fmt.Errorf("查询对战失败: %w", err)
	}

	// 获取用户信息
	var user database.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 创建评论记录
	comment := &database.Comment{
		BattleID:  battleID,
		UserID:    userID,
		Content:   req.Content,
		Timestamp: req.Timestamp,
	}

	if err := s.db.Create(comment).Error; err != nil {
		return nil, fmt.Errorf("创建评论失败: %w", err)
	}

	// 构建响应
	response := &CommentResponse{
		ID:        comment.ID,
		UserID:    user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Content:   comment.Content,
		Timestamp: comment.Timestamp,
		CreatedAt: comment.CreatedAt,
	}

	// 广播评论
	s.broadcastToBattle(battleID, BroadcastMessage{
		BattleID: battleID,
		Type:     "comment",
		Data:     response,
	})

	return response, nil
}

// GetComments 获取评论列表
func (s *Service) GetComments(battleID uint, limit int) ([]*CommentResponse, error) {
	var comments []database.Comment
	query := s.db.Preload("User").Where("battle_id = ?", battleID).Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&comments).Error; err != nil {
		return nil, fmt.Errorf("查询评论失败: %w", err)
	}

	var responses []*CommentResponse
	for _, comment := range comments {
		responses = append(responses, &CommentResponse{
			ID:        comment.ID,
			UserID:    comment.User.ID,
			Username:  comment.User.Username,
			Nickname:  comment.User.Nickname,
			Avatar:    comment.User.Avatar,
			Content:   comment.Content,
			Timestamp: comment.Timestamp,
			CreatedAt: comment.CreatedAt,
		})
	}

	return responses, nil
}

// BroadcastBattleUpdate 广播对战更新
func (s *Service) BroadcastBattleUpdate(battleID uint, updateType string, data interface{}) {
	s.broadcastToBattle(battleID, BroadcastMessage{
		BattleID: battleID,
		Type:     updateType,
		Data:     data,
	})
}

// getBattleStatus 获取对战状态
func (s *Service) getBattleStatus(battleID uint) (*BattleStatus, error) {
	var battle database.Battle
	if err := s.db.Preload("Problem").Preload("Winner").First(&battle, battleID).Error; err != nil {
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

// broadcastToBattle 向指定对战的所有观战者广播
func (s *Service) broadcastToBattle(battleID uint, message BroadcastMessage) {
	s.connectionsMutex.RLock()
	connections := s.connections[battleID]
	s.connectionsMutex.RUnlock()

	for conn := range connections {
		s.sendToConnection(conn, message)
	}
}

// sendToConnection 发送消息到指定连接
func (s *Service) sendToConnection(conn *websocket.Conn, message BroadcastMessage) {
	if err := conn.WriteJSON(message); err != nil {
		// 连接已断开，移除连接
		s.connectionsMutex.Lock()
		for battleID, connections := range s.connections {
			if connections[conn] {
				delete(connections, conn)
				if len(connections) == 0 {
					delete(s.connections, battleID)
				}
				break
			}
		}
		s.connectionsMutex.Unlock()
		conn.Close()
	}
}

// broadcastMessages 广播消息协程
func (s *Service) broadcastMessages() {
	for message := range s.broadcast {
		s.broadcastToBattle(message.BattleID, message)
	}
}
