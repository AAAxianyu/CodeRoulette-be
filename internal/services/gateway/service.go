package gateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/AAAxianyu/CodeRoulette-be/internal/config"
)

// Service 网关服务
type Service struct {
	config     *config.Config
	httpClient *http.Client
}

// NewService 创建网关服务
func NewService(cfg *config.Config) *Service {
	return &Service{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ProxyRequest 代理请求
func (s *Service) ProxyRequest(service string, path string, method string, body io.Reader, headers http.Header) (*http.Response, error) {
	// 获取服务地址
	serviceAddr := s.getServiceAddress(service)
	if serviceAddr == "" {
		return nil, fmt.Errorf("未知的服务: %s", service)
	}

	// 构建请求URL
	url := fmt.Sprintf("http://%s%s", serviceAddr, path)

	// 创建请求
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	for key, values := range headers {
		for _, value := range values {
			req.Header.Set(key, value)
		}
	}

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}

	return resp, nil
}

// ProxyJSONRequest 代理JSON请求
func (s *Service) ProxyJSONRequest(service string, path string, method string, data interface{}) (map[string]interface{}, error) {
	var body io.Reader
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("序列化数据失败: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	headers := make(http.Header)
	headers.Set("Content-Type", "application/json")

	resp, err := s.ProxyRequest(service, path, method, body, headers)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析JSON响应
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return result, nil
}

// getServiceAddress 获取服务地址
func (s *Service) getServiceAddress(service string) string {
	switch service {
	case "user":
		return s.config.Services.User.GetServiceAddr()
	case "match":
		return s.config.Services.Match.GetServiceAddr()
	case "battle":
		return s.config.Services.Battle.GetServiceAddr()
	case "problem":
		return s.config.Services.Problem.GetServiceAddr()
	case "report":
		return s.config.Services.Report.GetServiceAddr()
	case "spectator":
		return s.config.Services.Spectator.GetServiceAddr()
	case "judge":
		return s.config.Services.Judge.GetServiceAddr()
	default:
		return ""
	}
}

// HealthCheck 健康检查
func (s *Service) HealthCheck() map[string]interface{} {
	services := []string{"user", "match", "battle", "problem", "report", "spectator"}
	status := make(map[string]interface{})

	for _, service := range services {
		serviceAddr := s.getServiceAddress(service)
		if serviceAddr == "" {
			status[service] = map[string]interface{}{
				"status": "unknown",
				"error":  "服务配置不存在",
			}
			continue
		}

		// 简单的健康检查
		resp, err := s.httpClient.Get(fmt.Sprintf("http://%s/health", serviceAddr))
		if err != nil {
			status[service] = map[string]interface{}{
				"status": "down",
				"error":  err.Error(),
			}
		} else {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				status[service] = map[string]interface{}{
					"status": "up",
					"url":    serviceAddr,
				}
			} else {
				status[service] = map[string]interface{}{
					"status": "error",
					"code":   resp.StatusCode,
				}
			}
		}
	}

	return status
}
