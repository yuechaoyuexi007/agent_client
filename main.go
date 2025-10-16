package main

import (
	"flag"
	"log"
    // "fmt"
	"agent_client/internal/client"
	"agent_client/internal/config"
	"agent_client/internal/logger"
	"agent_client/internal/prompt"
	"agent_client/internal/server"
	"agent_client/internal/tools"
	"agent_client/pkg/mcp"
)

func main() {
	// 解析命令行参数
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 打印配置摘要
	cfg.PrintConfigSummary()

	// 初始化日志系统
	logConfig := &logger.RotationConfig{
		MaxSize:    cfg.GetLoggerMaxSize(),
		MaxAge:     cfg.GetLoggerMaxAge(),
		MaxBackups: cfg.Logger.Rotation.MaxBackups,
		Compress:   cfg.Logger.Rotation.Compress,
	}

	logLevel := logger.INFO
	switch cfg.GetLogLevel() {
	case "DEBUG":
		logLevel = logger.DEBUG
	case "WARN":
		logLevel = logger.WARN
	case "ERROR":
		logLevel = logger.ERROR
	}

	if err := logger.InitGlobalLogger(cfg.Logger.Dir, logLevel, logConfig); err != nil {
		log.Fatalf("初始化日志系统失败: %v", err)
	}
	defer logger.CloseGlobalLogger()

	// 记录系统启动
	logger.SystemInfo("🚀 系统启动", map[string]interface{}{
		"version":     cfg.System.Version,
		"environment": cfg.System.Environment,
		"config_file": configPath,
		"log_config": map[string]interface{}{
			"max_size_mb":  cfg.Logger.Rotation.MaxSizeMB,
			"max_age_days": cfg.Logger.Rotation.MaxAgeDays,
			"max_backups":  cfg.Logger.Rotation.MaxBackups,
		},
	})

	// 创建OpenAI客户端
	openaiClient := client.NewOpenaiCli(cfg.OpenAI)

	logger.SystemInfo("正在启动智能代理服务器")
	logger.SystemInfo("正在初始化MCP服务器")

	// 从配置获取MCP服务器配置
	mcpConfigs := cfg.ToMCPServerConfigs()

	// 创建MCP管理器
	mcpManager := mcp.NewMCPManager(mcpConfigs)
	defer mcpManager.CloseAll()

	// 获取所有会话
	sessions := mcpManager.ListSessions()
	var mcpSessions []*mcp.Session
	for _, session := range sessions {
		mcpSessions = append(mcpSessions, session)
	}
	logger.SystemInfo("MCP服务器初始化完成", map[string]interface{}{
		"mcp_servers": len(mcpSessions),
	})

	// 创建本地工具注册表（根据配置启用的工具组）
	localRegistry := tools.NewLocalToolRegistry(cfg.VoiceCloud, cfg.Tools.EnabledGroups)
	logger.SystemInfo("本地工具注册表创建完成", map[string]interface{}{
		"tool_count":     len(localRegistry.ListTools()),
		"enabled_groups": cfg.Tools.EnabledGroups,
	})

	// 根据工具组配置加载系统提示词
	systemPrompt, promptFile, err := prompt.GetSystemPrompt(cfg.Tools.EnabledGroups)
	if err != nil {
		log.Fatalf("加载系统提示词失败: %v", err)
	}
    // fmt.Println("使用的系统提示词文件:", systemPrompt)
	logger.SystemInfo("系统提示词加载完成", map[string]interface{}{
		"prompt_file": promptFile,
		"prompt_type": prompt.GetPromptType(promptFile),
	})

	// 创建OpenAI兼容服务器
	srv := server.NewOpenAICompatibleServer(openaiClient, mcpSessions, localRegistry, cfg.GetServerAddress(), cfg.Server.ModelName, systemPrompt)

	// 启动OpenAI兼容服务器
	log.Fatal(srv.Start())
}
