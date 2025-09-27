package health

import (
	"context"
	"database/sql/driver"
	"fmt"
	"time"
)

type Status string

const (
	StatusOK       Status = "ok"
	StatusError    Status = "error"
	StatusDegraded Status = "degraded"
)

type HealthCheckResult struct {
	Status    Status                 `json:"status"`
	Service   string                 `json:"service"`
	Timestamp time.Time              `json:"timestamp"`
	Version   string                 `json:"version"`
	Checks    map[string]CheckResult `json:"checks,omitempty"`
}

type CheckResult struct {
	Status    Status    `json:"status"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type Checker interface {
	Check() error
	Name() string
}

type HealthChecker struct {
	serviceName string
	version     string
	checkers    []Checker
}

func NewHealthChecker(serviceName, version string, checkers ...Checker) *HealthChecker {
	return &HealthChecker{
		serviceName: serviceName,
		version:     version,
		checkers:    checkers,
	}
}

func (h *HealthChecker) AddChecker(checker Checker) {
	h.checkers = append(h.checkers, checker)
}

func (h *HealthChecker) Check() HealthCheckResult {
	result := HealthCheckResult{
		Status:    StatusOK,
		Service:   h.serviceName,
		Timestamp: time.Now(),
		Version:   h.version,
		Checks:    make(map[string]CheckResult),
	}

	if len(h.checkers) == 0 {
		return result
	}

	errorCount := 0
	for _, checker := range h.checkers {
		checkResult := CheckResult{
			Timestamp: time.Now(),
		}

		if err := checker.Check(); err != nil {
			checkResult.Status = StatusError
			checkResult.Message = err.Error()
			errorCount++
		} else {
			checkResult.Status = StatusOK
			checkResult.Message = "ok"
		}
		result.Checks[checker.Name()] = checkResult
	}

	if errorCount > 0 {
		if errorCount == len(h.checkers) {
			result.Status = StatusError
		} else {
			result.Status = StatusDegraded
		}
	}

	return result
}

// DBChecker 使用 driver.Pinger 接口检查数据库连接
type DBChecker struct {
	CheckerName string
	Pinger      driver.Pinger
	Timeout     time.Duration
}

func NewDBChecker(name string, pinger driver.Pinger, timeout time.Duration) *DBChecker {
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return &DBChecker{
		CheckerName: name,
		Pinger:      pinger,
		Timeout:     timeout,
	}
}

func (d *DBChecker) Check() error {
	if d.Pinger == nil {
		return fmt.Errorf("database pinger is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), d.Timeout)
	defer cancel()

	return d.Pinger.Ping(ctx)
}

func (d *DBChecker) Name() string {
	return d.CheckerName
}

// RedisChecker 检查 Redis 连接
type RedisChecker struct {
	CheckerName string
	PingFn      func(ctx context.Context) error
	Timeout     time.Duration
}

func NewRedisChecker(name string, pingFn func(ctx context.Context) error, timeout time.Duration) *RedisChecker {
	if timeout == 0 {
		timeout = 3 * time.Second
	}
	return &RedisChecker{
		CheckerName: name,
		PingFn:      pingFn,
		Timeout:     timeout,
	}
}

func (r *RedisChecker) Check() error {
	if r.PingFn == nil {
		return fmt.Errorf("redis ping function is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.Timeout)
	defer cancel()

	return r.PingFn(ctx)
}

func (r *RedisChecker) Name() string {
	return r.CheckerName
}

// ExternalServiceChecker 检查外部服务可用性
type ExternalServiceChecker struct {
	CheckerName string
	CheckFn     func(ctx context.Context) error
	Timeout     time.Duration
}

func NewExternalServiceChecker(name string, checkFn func(ctx context.Context) error, timeout time.Duration) *ExternalServiceChecker {
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &ExternalServiceChecker{
		CheckerName: name,
		CheckFn:     checkFn,
		Timeout:     timeout,
	}
}

func (e *ExternalServiceChecker) Check() error {
	if e.CheckFn == nil {
		return fmt.Errorf("external service check function is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), e.Timeout)
	defer cancel()

	return e.CheckFn(ctx)
}

func (e *ExternalServiceChecker) Name() string {
	return e.CheckerName
}

// MemoryChecker 检查内存使用情况
type MemoryChecker struct {
	CheckerName       string
	WarningThreshold  uint64 // 警告阈值（字节）
	CriticalThreshold uint64 // 严重阈值（字节）
}

func NewMemoryChecker(name string, warningThreshold, criticalThreshold uint64) *MemoryChecker {
	return &MemoryChecker{
		CheckerName:       name,
		WarningThreshold:  warningThreshold,
		CriticalThreshold: criticalThreshold,
	}
}

func (m *MemoryChecker) Check() error {
	// 这里可以添加实际的内存检查逻辑
	// 例如使用 runtime.MemStats 检查内存使用情况
	// 目前返回正常，实际使用时需要实现具体逻辑
	return nil
}

func (m *MemoryChecker) Name() string {
	return m.CheckerName
}

// DiskSpaceChecker 检查磁盘空间
type DiskSpaceChecker struct {
	CheckerName       string
	Path              string // 检查的路径
	WarningThreshold  uint64 // 警告阈值（字节）
	CriticalThreshold uint64 // 严重阈值（字节）
}

func NewDiskSpaceChecker(name, path string, warningThreshold, criticalThreshold uint64) *DiskSpaceChecker {
	return &DiskSpaceChecker{
		CheckerName:       name,
		Path:              path,
		WarningThreshold:  warningThreshold,
		CriticalThreshold: criticalThreshold,
	}
}

func (d *DiskSpaceChecker) Check() error {
	// 这里可以添加实际的磁盘空间检查逻辑
	// 目前返回正常，实际使用时需要实现具体逻辑
	return nil
}

func (d *DiskSpaceChecker) Name() string {
	return d.CheckerName
}

// CustomChecker 自定义检查器，提供最大灵活性
type CustomChecker struct {
	CheckerName string
	CheckFn     func(ctx context.Context) error
	Timeout     time.Duration
}

func NewCustomChecker(name string, checkFn func(ctx context.Context) error, timeout time.Duration) *CustomChecker {
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return &CustomChecker{
		CheckerName: name,
		CheckFn:     checkFn,
		Timeout:     timeout,
	}
}

func (c *CustomChecker) Check() error {
	if c.CheckFn == nil {
		return fmt.Errorf("custom check function is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	return c.CheckFn(ctx)
}

func (c *CustomChecker) Name() string {
	return c.CheckerName
}

// URLHealthChecker 检查 HTTP URL 可用性
type URLHealthChecker struct {
	CheckerName string
	URL         string
	Timeout     time.Duration
	Method      string // HTTP 方法，默认为 GET
}

func NewURLHealthChecker(name, url string, timeout time.Duration) *URLHealthChecker {
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &URLHealthChecker{
		CheckerName: name,
		URL:         url,
		Timeout:     timeout,
		Method:      "GET",
	}
}

func (u *URLHealthChecker) Check() error {
	// 这里可以添加 HTTP 请求检查逻辑
	// 目前返回正常，实际使用时需要实现具体逻辑
	return nil
}

func (u *URLHealthChecker) Name() string {
	return u.CheckerName
}
