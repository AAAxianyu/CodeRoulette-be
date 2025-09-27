package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Kafka    KafkaConfig    `mapstructure:"kafka"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
	Services ServicesConfig `mapstructure:"services"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// KafkaConfig Kafka配置
type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	Topics  Topics   `mapstructure:"topics"`
}

// Topics Kafka主题配置
type Topics struct {
	BattleEvents    string `mapstructure:"battle_events"`
	MatchEvents     string `mapstructure:"match_events"`
	UserEvents      string `mapstructure:"user_events"`
	SpectatorEvents string `mapstructure:"spectator_events"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret     string        `mapstructure:"secret"`
	Expiration time.Duration `mapstructure:"expiration"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// ServicesConfig 微服务配置
type ServicesConfig struct {
	User      ServiceConfig `mapstructure:"user"`
	Match     ServiceConfig `mapstructure:"match"`
	Battle    ServiceConfig `mapstructure:"battle"`
	Problem   ServiceConfig `mapstructure:"problem"`
	Report    ServiceConfig `mapstructure:"report"`
	Spectator ServiceConfig `mapstructure:"spectator"`
	Judge     ServiceConfig `mapstructure:"judge"`
	Gateway   ServiceConfig `mapstructure:"gateway"`
}

// ServiceConfig 单个服务配置
type ServiceConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// Load 加载配置
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./deployments/configs")
	viper.AddConfigPath(".")

	// 设置默认值
	setDefaults()

	// 读取环境变量
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 服务器默认配置
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("server.idle_timeout", "120s")

	// 数据库默认配置
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "password")
	viper.SetDefault("database.dbname", "coderoulette")
	viper.SetDefault("database.sslmode", "prefer")

	// Redis默认配置
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "aaa")
	viper.SetDefault("redis.db", 0)

	// Kafka默认配置
	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.topics.battle_events", "battle-events")
	viper.SetDefault("kafka.topics.match_events", "match-events")
	viper.SetDefault("kafka.topics.user_events", "user-events")
	viper.SetDefault("kafka.topics.spectator_events", "spectator-events")

	// JWT默认配置
	viper.SetDefault("jwt.secret", "your-secret-key")
	viper.SetDefault("jwt.expiration", "24h")

	// 日志默认配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")

	// 服务默认配置
	viper.SetDefault("services.user.host", "localhost")
	viper.SetDefault("services.user.port", 8001)
	viper.SetDefault("services.match.host", "localhost")
	viper.SetDefault("services.match.port", 8002)
	viper.SetDefault("services.battle.host", "localhost")
	viper.SetDefault("services.battle.port", 8003)
	viper.SetDefault("services.problem.host", "localhost")
	viper.SetDefault("services.problem.port", 8004)
	viper.SetDefault("services.report.host", "localhost")
	viper.SetDefault("services.report.port", 8005)
	viper.SetDefault("services.spectator.host", "localhost")
	viper.SetDefault("services.spectator.port", 8006)
	viper.SetDefault("services.judge.host", "localhost")
	viper.SetDefault("services.judge.port", 8007)
	viper.SetDefault("services.gateway.host", "localhost")
	viper.SetDefault("services.gateway.port", 8080)
}

// GetDSN 获取数据库连接字符串
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// GetRedisAddr 获取Redis地址
func (c *RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// GetServiceAddr 获取服务地址
func (c *ServiceConfig) GetServiceAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
