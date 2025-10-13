package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"agent_client/pkg/mcp"

	"gopkg.in/yaml.v3"
)

// Config 应用程序主配置结构
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	OpenAI     OpenAIConfig     `yaml:"openai"`
	MCP        MCPConfig        `yaml:"mcp"`
	VoiceCloud VoiceCloudConfig `yaml:"voicecloud"`
	Tools      ToolsConfig      `yaml:"tools"`
	Logger     LoggerConfig     `yaml:"logger"`
	System     SystemConfig     `yaml:"system"`
}

// ServerConfig HTTP服务器配置
type ServerConfig struct {
	Port      string `yaml:"port"`
	Host      string `yaml:"host"`
	ModelName string `yaml:"model_name"`
}

// OpenAIConfig OpenAI客户端配置
type OpenAIConfig struct {
	APIKey    string `yaml:"api_key"`
	BaseURL   string `yaml:"base_url"`
	Model     string `yaml:"model"`
	MaxRounds int32  `yaml:"max_rounds"`
}

// MCPConfig MCP服务器配置
type MCPConfig struct {
	Servers []MCPServerConfig `yaml:"servers"`
}

// MCPServerConfig 单个MCP服务器配置
type MCPServerConfig struct {
	Name      string            `yaml:"name"`
	Transport string            `yaml:"transport"`
	URL       string            `yaml:"url,omitempty"`
	Command   string            `yaml:"command,omitempty"`
	Args      []string          `yaml:"args,omitempty"`
	Env       map[string]string `yaml:"env,omitempty"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	Enabled   bool              `yaml:"enabled"`
	Timeout   TimeoutConfig     `yaml:"timeout"`
}

// TimeoutConfig 超时配置
type TimeoutConfig struct {
	Seconds int64 `yaml:"seconds"`
}

// VoiceCloudConfig VoiceCloud API配置
type VoiceCloudConfig struct {
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
	Timeout int    `yaml:"timeout"`
}

// LoggerConfig 日志系统配置
type LoggerConfig struct {
	Level    string         `yaml:"level"`
	Dir      string         `yaml:"dir"`
	Rotation RotationConfig `yaml:"rotation"`
}

// RotationConfig 日志轮转配置
type RotationConfig struct {
	MaxSizeMB  int  `yaml:"max_size_mb"`
	MaxAgeDays int  `yaml:"max_age_days"`
	MaxBackups int  `yaml:"max_backups"`
	Compress   bool `yaml:"compress"`
}

// ToolsConfig 本地工具配置
type ToolsConfig struct {
	EnabledGroups []string `yaml:"enabled_groups"`
}

// SystemConfig 系统配置
type SystemConfig struct {
	Version     string `yaml:"version"`
	Environment string `yaml:"environment"`
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      "8080",
			Host:      "0.0.0.0",
			ModelName: "agent-local",
		},
		OpenAI: OpenAIConfig{
			APIKey:    "your-openai-api-key",
			BaseURL:   "https://imodel.xfinfr.com/api/v1",
			Model:     "deepseek-v3-0324",
			MaxRounds: 60,
		},
		MCP: MCPConfig{
			Servers: []MCPServerConfig{
				{
					Name:      "test-mcp",
					Transport: "http",
					URL:       "http://172.31.114.60:7004/mcp",
					Headers: map[string]string{
						"Accept": "application/json, text/event-stream",
					},
					Enabled: true,
					Timeout: TimeoutConfig{
						Seconds: 30,
					},
				},
			},
		},
		VoiceCloud: VoiceCloudConfig{
			BaseURL: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt",
			APIKey:  "your-voicecloud-api-key",
			Timeout: 30,
		},
		Tools: ToolsConfig{
			EnabledGroups: []string{"basic", "text", "resume", "test"},
		},
		Logger: LoggerConfig{
			Level: "INFO",
			Dir:   "./logs",
			Rotation: RotationConfig{
				MaxSizeMB:  100,
				MaxAgeDays: 30,
				MaxBackups: 30,
				Compress:   true,
			},
		},
		System: SystemConfig{
			Version:     "1.0.0",
			Environment: "development",
		},
	}
}

// LoadConfig 从YAML文件加载配置，支持环境变量覆盖
func LoadConfig(configPath string) (*Config, error) {
	// 如果配置文件不存在，创建默认配置文件
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		defaultConfig := DefaultConfig()
		if err := SaveConfig(defaultConfig, configPath); err != nil {
			return nil, fmt.Errorf("创建默认配置文件失败: %w", err)
		}
		fmt.Printf("✅ 已创建默认配置文件: %s\n", configPath)
		fmt.Println("⚠️  请编辑配置文件，设置正确的API密钥和其他参数")
	}

	// 读取YAML配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析YAML配置文件失败: %w", err)
	}

	// 使用环境变量覆盖配置
	config.LoadFromEnv()

	// 验证配置
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	return &config, nil
}

// SaveConfig 保存配置到YAML文件
func SaveConfig(config *Config, configPath string) error {
	// 创建目录
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// 序列化为YAML
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("序列化YAML配置失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// Validate 验证配置的有效性
func (c *Config) Validate() error {
	// 检查敏感配置是否使用默认值
	if c.OpenAI.APIKey == "your-openai-api-key" {
		return fmt.Errorf("请设置正确的OpenAI API密钥 (通过配置文件或环境变量 OPENAI_API_KEY)")
	}
	if c.VoiceCloud.APIKey == "your-voicecloud-api-key" {
		return fmt.Errorf("请设置正确的VoiceCloud API密钥 (通过配置文件或环境变量 VOICECLOUD_API_KEY)")
	}

	// 验证必需配置
	if c.OpenAI.APIKey == "" {
		return fmt.Errorf("OpenAI API key不能为空")
	}
	if c.OpenAI.BaseURL == "" {
		return fmt.Errorf("OpenAI BaseURL不能为空")
	}
	if c.OpenAI.Model == "" {
		return fmt.Errorf("OpenAI Model不能为空")
	}
	if c.VoiceCloud.APIKey == "" {
		return fmt.Errorf("VoiceCloud API key不能为空")
	}
	if c.VoiceCloud.BaseURL == "" {
		return fmt.Errorf("VoiceCloud BaseURL不能为空")
	}
	if c.Server.Port == "" {
		return fmt.Errorf("服务器端口不能为空")
	}
	if c.Logger.Dir == "" {
		return fmt.Errorf("日志目录不能为空")
	}

	return nil
}

// LoadFromEnv 从环境变量加载配置，覆盖文件配置
func (c *Config) LoadFromEnv() {
	// OpenAI配置
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		c.OpenAI.APIKey = apiKey
	}
	if baseURL := os.Getenv("OPENAI_BASE_URL"); baseURL != "" {
		c.OpenAI.BaseURL = baseURL
	}
	if model := os.Getenv("OPENAI_MODEL"); model != "" {
		c.OpenAI.Model = model
	}
	if maxRounds := os.Getenv("OPENAI_MAX_ROUNDS"); maxRounds != "" {
		if rounds, err := strconv.ParseInt(maxRounds, 10, 32); err == nil {
			c.OpenAI.MaxRounds = int32(rounds)
		}
	}

	// VoiceCloud配置
	if voiceCloudKey := os.Getenv("VOICECLOUD_API_KEY"); voiceCloudKey != "" {
		c.VoiceCloud.APIKey = voiceCloudKey
	}
	if voiceCloudURL := os.Getenv("VOICECLOUD_BASE_URL"); voiceCloudURL != "" {
		c.VoiceCloud.BaseURL = voiceCloudURL
	}

	// 服务器配置
	if port := os.Getenv("SERVER_PORT"); port != "" {
		c.Server.Port = port
	}
	if host := os.Getenv("SERVER_HOST"); host != "" {
		c.Server.Host = host
	}
	if modelName := os.Getenv("SERVER_MODEL_NAME"); modelName != "" {
		c.Server.ModelName = modelName
	}

	// 日志配置
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		c.Logger.Level = strings.ToUpper(logLevel)
	}
	if logDir := os.Getenv("LOG_DIR"); logDir != "" {
		c.Logger.Dir = logDir
	}

	// 系统配置
	if env := os.Getenv("ENVIRONMENT"); env != "" {
		c.System.Environment = env
	}
	if version := os.Getenv("VERSION"); version != "" {
		c.System.Version = version
	}
}

// GetServerAddress 获取服务器完整地址
func (c *Config) GetServerAddress() string {
	if c.Server.Host == "" || c.Server.Host == "0.0.0.0" {
		return ":" + c.Server.Port
	}
	return c.Server.Host + ":" + c.Server.Port
}

// ToMCPServerConfigs 转换为mcp包的配置格式
func (c *Config) ToMCPServerConfigs() []*mcp.MCPServerConfig {
	var configs []*mcp.MCPServerConfig
	for _, server := range c.MCP.Servers {
		if server.Enabled {
			configs = append(configs, &mcp.MCPServerConfig{
				Name:      server.Name,
				Transport: server.Transport,
				URL:       server.URL,
				Command:   server.Command,
				Args:      server.Args,
				Env:       server.Env,
				Headers:   server.Headers,
				Enabled:   server.Enabled,
				Timeout: struct {
					Seconds int64 `json:"seconds"`
				}{Seconds: server.Timeout.Seconds},
			})
		}
	}
	return configs
}

// GetLoggerMaxSize 获取日志最大文件大小（字节）
func (c *Config) GetLoggerMaxSize() int64 {
	return int64(c.Logger.Rotation.MaxSizeMB) * 1024 * 1024
}

// GetLoggerMaxAge 获取日志最大保留时间
func (c *Config) GetLoggerMaxAge() time.Duration {
	return time.Duration(c.Logger.Rotation.MaxAgeDays) * 24 * time.Hour
}

// GetLogLevel 获取日志级别
func (c *Config) GetLogLevel() string {
	return strings.ToUpper(c.Logger.Level)
}

// PrintConfigSummary 打印配置摘要（隐藏敏感信息）
func (c *Config) PrintConfigSummary() {
	fmt.Println("📋 配置摘要:")
	fmt.Printf("  🌐 服务器: %s (模型: %s)\n", c.GetServerAddress(), c.Server.ModelName)
	fmt.Printf("  🤖 OpenAI: %s (模型: %s)\n", c.OpenAI.BaseURL, c.OpenAI.Model)
	fmt.Printf("  🗣️  VoiceCloud: %s\n", c.VoiceCloud.BaseURL)
	fmt.Printf("  📁 日志: %s (级别: %s)\n", c.Logger.Dir, c.Logger.Level)
	fmt.Printf("  🔧 MCP服务器: %d个已启用\n", len(c.ToMCPServerConfigs()))
	fmt.Printf("  🌍 环境: %s (版本: %s)\n", c.System.Environment, c.System.Version)
}