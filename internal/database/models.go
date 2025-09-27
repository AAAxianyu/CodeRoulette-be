package database

import (
	"time"
)

// User 用户模型
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"uniqueIndex;not null" json:"username"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Rating    int       `gorm:"default:1200" json:"rating"`
	Level     int       `gorm:"default:1" json:"level"`
	Exp       int       `gorm:"default:0" json:"exp"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Problem 题目模型
type Problem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Difficulty  int       `gorm:"not null" json:"difficulty"`   // 1-5
	TimeLimit   int       `gorm:"not null" json:"time_limit"`   // 毫秒
	MemoryLimit int       `gorm:"not null" json:"memory_limit"` // MB
	TestCases   string    `gorm:"type:text" json:"test_cases"`  // JSON格式
	Solution    string    `gorm:"type:text" json:"solution"`    // 标准答案
	Tags        string    `gorm:"type:text" json:"tags"`        // JSON格式标签
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Battle 对战模型
type Battle struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	ProblemID  uint       `gorm:"not null" json:"problem_id"`
	Problem    Problem    `gorm:"foreignKey:ProblemID" json:"problem"`
	Status     string     `gorm:"not null;default:'waiting'" json:"status"` // waiting, active, finished
	WinnerID   *uint      `json:"winner_id"`
	Winner     *User      `gorm:"foreignKey:WinnerID" json:"winner"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Duration   int        `json:"duration"` // 秒
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// BattleSubmission 对战提交模型
type BattleSubmission struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BattleID    uint      `gorm:"not null" json:"battle_id"`
	Battle      Battle    `gorm:"foreignKey:BattleID" json:"battle"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	User        User      `gorm:"foreignKey:UserID" json:"user"`
	Code        string    `gorm:"type:text;not null" json:"code"`
	Language    string    `gorm:"not null" json:"language"`
	Status      string    `gorm:"not null;default:'pending'" json:"status"` // pending, running, accepted, wrong_answer, time_limit, runtime_error
	Score       int       `json:"score"`
	Runtime     int       `json:"runtime"` // 毫秒
	Memory      int       `json:"memory"`  // KB
	ErrorMsg    string    `gorm:"type:text" json:"error_msg"`
	SubmittedAt time.Time `json:"submitted_at"`
}

// Match 匹配模型
type Match struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Status     string    `gorm:"not null;default:'waiting'" json:"status"` // waiting, matched, cancelled
	Difficulty int       `gorm:"not null" json:"difficulty"`
	MaxUsers   int       `gorm:"not null;default:2" json:"max_users"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// MatchParticipant 匹配参与者模型
type MatchParticipant struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	MatchID  uint      `gorm:"not null" json:"match_id"`
	Match    Match     `gorm:"foreignKey:MatchID" json:"match"`
	UserID   uint      `gorm:"not null" json:"user_id"`
	User     User      `gorm:"foreignKey:UserID" json:"user"`
	JoinedAt time.Time `json:"joined_at"`
}

// Report 战报模型
type Report struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	BattleID   uint      `gorm:"not null" json:"battle_id"`
	Battle     Battle    `gorm:"foreignKey:BattleID" json:"battle"`
	Title      string    `gorm:"not null" json:"title"`
	Content    string    `gorm:"type:text" json:"content"`
	Analysis   string    `gorm:"type:text" json:"analysis"`    // AI分析结果
	ReplayData string    `gorm:"type:text" json:"replay_data"` // JSON格式回放数据
	ViewCount  int       `gorm:"default:0" json:"view_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// SkillCard 技能卡模型
type SkillCard struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Type        string `gorm:"not null" json:"type"`    // time_boost, hint, skip, etc.
	Effect      string `gorm:"type:text" json:"effect"` // JSON格式效果
	Cost        int    `gorm:"not null" json:"cost"`
	Rarity      int    `gorm:"not null" json:"rarity"` // 1-5
	IsActive    bool   `gorm:"default:true" json:"is_active"`
}

// UserSkillCard 用户技能卡模型
type UserSkillCard struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	User        User      `gorm:"foreignKey:UserID" json:"user"`
	SkillCardID uint      `gorm:"not null" json:"skill_card_id"`
	SkillCard   SkillCard `gorm:"foreignKey:SkillCardID" json:"skill_card"`
	Quantity    int       `gorm:"default:1" json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Spectator 观战者模型
type Spectator struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	BattleID uint      `gorm:"not null" json:"battle_id"`
	Battle   Battle    `gorm:"foreignKey:BattleID" json:"battle"`
	UserID   uint      `gorm:"not null" json:"user_id"`
	User     User      `gorm:"foreignKey:UserID" json:"user"`
	JoinedAt time.Time `json:"joined_at"`
}

// Comment 弹幕评论模型
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BattleID  uint      `gorm:"not null" json:"battle_id"`
	Battle    Battle    `gorm:"foreignKey:BattleID" json:"battle"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Timestamp int       `gorm:"not null" json:"timestamp"` // 对战开始后的秒数
	CreatedAt time.Time `json:"created_at"`
}

// TableName 设置表名
func (User) TableName() string {
	return "users"
}

func (Problem) TableName() string {
	return "problems"
}

func (Battle) TableName() string {
	return "battles"
}

func (BattleSubmission) TableName() string {
	return "battle_submissions"
}

func (Match) TableName() string {
	return "matches"
}

func (MatchParticipant) TableName() string {
	return "match_participants"
}

func (Report) TableName() string {
	return "reports"
}

func (SkillCard) TableName() string {
	return "skill_cards"
}

func (UserSkillCard) TableName() string {
	return "user_skill_cards"
}

func (Spectator) TableName() string {
	return "spectators"
}

func (Comment) TableName() string {
	return "comments"
}

