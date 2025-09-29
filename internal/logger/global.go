package logger

import (
	"sync"
)

// 全局日志管理器实例
var (
	globalLogger *Logger
	once         sync.Once
	initError    error
)

// InitGlobalLogger 初始化全局日志管理器
// 这个函数应该在程序启动时调用一次
func InitGlobalLogger(logDir string, level LogLevel, config *RotationConfig) error {
	once.Do(func() {
		globalLogger, initError = New(logDir, level, config)
	})
	return initError
}

// GetGlobalLogger 获取全局日志管理器实例
func GetGlobalLogger() *Logger {
	return globalLogger
}

// CloseGlobalLogger 关闭全局日志管理器
func CloseGlobalLogger() error {
	if globalLogger != nil {
		return globalLogger.Close()
	}
	return nil
}

// 全局便捷方法，直接使用全局logger实例

// SystemInfo 系统信息日志
func SystemInfo(message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.SystemInfo(message, data...)
	}
}

// SystemError 系统错误日志
func SystemError(message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.SystemError(message, data...)
	}
}

// RequestInfo 请求信息日志
func RequestInfo(requestID, message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.RequestInfo(requestID, message, data...)
	}
}

// ResponseInfo 响应信息日志
func ResponseInfo(requestID, message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.ResponseInfo(requestID, message, data...)
	}
}

// ResponseError 响应错误日志
func ResponseError(requestID, message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.ResponseError(requestID, message, data...)
	}
}

// ToolInfo 工具调用信息日志
func ToolInfo(requestID, message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.ToolInfo(requestID, message, data...)
	}
}

// ToolError 工具调用错误日志
func ToolError(requestID, message string, data ...map[string]interface{}) {
	if globalLogger != nil {
		globalLogger.ToolError(requestID, message, data...)
	}
}