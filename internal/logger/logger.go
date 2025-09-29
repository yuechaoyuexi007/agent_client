package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// LogType 日志类型，对应不同的日志文件
type LogType int

const (
	SystemLog  LogType = iota // 系统相关日志：启动、关闭、接收请求等
	RequestLog                // 请求内容日志：完整的请求内容
	ResponseLog               // 响应内容日志：与请求对应的响应
	ToolLog                   // 工具调用日志：工具调用、过程数据、结果
)

// LogEntry 日志条目
type LogEntry struct {
	Timestamp time.Time         `json:"timestamp"`
	Level     LogLevel          `json:"level"`
	Type      LogType           `json:"type"`
	RequestID string            `json:"request_id,omitempty"` // 请求唯一标识，用于关联请求和响应
	Message   string            `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"` // 结构化数据
}

// RotationConfig 日志轮转配置
type RotationConfig struct {
	MaxSize    int64         // 单个文件最大大小(字节)，默认100MB
	MaxAge     time.Duration // 日志文件保留时间，默认30天
	MaxBackups int           // 最大备份文件数量，默认30个
	Compress   bool          // 是否压缩旧文件，默认true
}

// DefaultRotationConfig 默认轮转配置
func DefaultRotationConfig() *RotationConfig {
	return &RotationConfig{
		MaxSize:    100 * 1024 * 1024, // 100MB
		MaxAge:     30 * 24 * time.Hour, // 30天
		MaxBackups: 30,
		Compress:   true,
	}
}

// Logger 高性能日志管理器
// 采用异步写入机制避免阻塞，使用通道和缓冲区优化性能
type Logger struct {
	config    *RotationConfig
	logDir    string
	level     LogLevel

	// 并发安全机制
	mu        sync.RWMutex
	writers   map[LogType]*LogWriter // 每种日志类型对应一个写入器

	// 异步写入通道，避免阻塞主流程
	entryChan chan *LogEntry
	stopChan  chan struct{}
	wg        sync.WaitGroup

	// 状态标记
	closed    bool
}

// LogWriter 单个日志文件的写入器
// 每个LogType对应一个独立的写入器，避免文件竞争
type LogWriter struct {
	logType    LogType
	file       *os.File
	currentSize int64
	config     *RotationConfig
	mu         sync.Mutex // 保护单个文件的写入
}

// New 创建新的日志管理器
func New(logDir string, level LogLevel, config *RotationConfig) (*Logger, error) {
	if config == nil {
		config = DefaultRotationConfig()
	}

	// 确保日志目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %v", err)
	}

	logger := &Logger{
		config:    config,
		logDir:    logDir,
		level:     level,
		writers:   make(map[LogType]*LogWriter),
		entryChan: make(chan *LogEntry, 1000), // 缓冲1000个日志条目
		stopChan:  make(chan struct{}),
	}

	// 初始化各类型日志写入器
	logTypes := []LogType{SystemLog, RequestLog, ResponseLog, ToolLog}
	for _, logType := range logTypes {
		writer, err := newLogWriter(logDir, logType, config)
		if err != nil {
			logger.Close() // 清理已创建的资源
			return nil, fmt.Errorf("创建日志写入器失败 [%s]: %v", getLogTypeName(logType), err)
		}
		logger.writers[logType] = writer
	}

	// 启动异步写入协程
	logger.wg.Add(1)
	go logger.writeLoop()

	return logger, nil
}

// newLogWriter 创建日志写入器
func newLogWriter(logDir string, logType LogType, config *RotationConfig) (*LogWriter, error) {
	filename := filepath.Join(logDir, fmt.Sprintf("%s.log", getLogTypeName(logType)))

	// 打开或创建日志文件，使用追加模式
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	// 获取当前文件大小
	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	return &LogWriter{
		logType:     logType,
		file:        file,
		currentSize: stat.Size(),
		config:      config,
	}, nil
}

// getLogTypeName 获取日志类型名称，用于文件命名
func getLogTypeName(logType LogType) string {
	switch logType {
	case SystemLog:
		return "system"
	case RequestLog:
		return "request"
	case ResponseLog:
		return "response"
	case ToolLog:
		return "tool"
	default:
		return "unknown"
	}
}

// getLevelName 获取日志级别名称
func getLevelName(level LogLevel) string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// writeLoop 异步写入循环
// 使用单独的协程处理所有日志写入，避免阻塞主流程
func (l *Logger) writeLoop() {
	defer l.wg.Done()

	for {
		select {
		case entry := <-l.entryChan:
			// 写入日志条目到对应的文件
			l.writeEntry(entry)
		case <-l.stopChan:
			// 处理剩余的日志条目
			for {
				select {
				case entry := <-l.entryChan:
					l.writeEntry(entry)
				default:
					return
				}
			}
		}
	}
}

// writeEntry 写入单个日志条目
func (l *Logger) writeEntry(entry *LogEntry) {
	l.mu.RLock()
	writer, exists := l.writers[entry.Type]
	l.mu.RUnlock()

	if !exists {
		return // 忽略未知类型的日志
	}

	// 格式化日志内容
	logLine := l.formatEntry(entry)

	// 写入到对应的文件
	writer.write([]byte(logLine))
}

// formatEntry 格式化日志条目
func (l *Logger) formatEntry(entry *LogEntry) string {
	timestamp := entry.Timestamp.Format("2006-01-02 15:04:05.000")
	level := getLevelName(entry.Level)

	// 基础格式：时间戳 [级别] [请求ID] 消息
	result := fmt.Sprintf("%s [%s]", timestamp, level)

	if entry.RequestID != "" {
		result += fmt.Sprintf(" [%s]", entry.RequestID)
	}

	result += fmt.Sprintf(" %s", entry.Message)

	// 如果有结构化数据，追加到日志末尾
	if len(entry.Data) > 0 {
		result += fmt.Sprintf(" | Data: %+v", entry.Data)
	}

	return result + "\n"
}

// write 写入数据到文件，处理轮转逻辑
func (w *LogWriter) write(data []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// 检查是否需要轮转
	if w.needRotation(len(data)) {
		w.rotate()
	}

	// 写入数据
	n, err := w.file.Write(data)
	if err != nil {
		// 写入失败，尝试重新打开文件
		w.reopenFile()
		return
	}

	w.currentSize += int64(n)
}

// needRotation 检查是否需要轮转
func (w *LogWriter) needRotation(dataSize int) bool {
	return w.currentSize+int64(dataSize) > w.config.MaxSize
}

// rotate 执行日志轮转
func (w *LogWriter) rotate() {
	// 关闭当前文件
	w.file.Close()

	// 重命名当前文件为备份文件
	currentName := w.file.Name()
	backupName := fmt.Sprintf("%s.%s", currentName, time.Now().Format("20060102-150405"))

	if err := os.Rename(currentName, backupName); err != nil {
		// 重命名失败，记录到stderr
		fmt.Fprintf(os.Stderr, "日志轮转失败: %v\n", err)
	}

	// 创建新的日志文件
	file, err := os.OpenFile(currentName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建新日志文件失败: %v\n", err)
		return
	}

	w.file = file
	w.currentSize = 0

	// 异步清理旧文件
	go w.cleanupOldFiles()
}

// reopenFile 重新打开文件
func (w *LogWriter) reopenFile() {
	w.file.Close()

	file, err := os.OpenFile(w.file.Name(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "重新打开日志文件失败: %v\n", err)
		return
	}

	stat, err := file.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "获取日志文件状态失败: %v\n", err)
		w.currentSize = 0
	} else {
		w.currentSize = stat.Size()
	}

	w.file = file
}

// cleanupOldFiles 清理过期的日志文件
func (w *LogWriter) cleanupOldFiles() {
	dir := filepath.Dir(w.file.Name())
	baseFile := filepath.Base(w.file.Name())

	// 获取目录中的所有文件
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var backupFiles []os.FileInfo
	cutoff := time.Now().Add(-w.config.MaxAge)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// 查找备份文件
		if len(file.Name()) > len(baseFile) &&
		   file.Name()[:len(baseFile)] == baseFile &&
		   file.Name()[len(baseFile)] == '.' {

			info, err := file.Info()
			if err != nil {
				continue
			}

			// 删除过期文件
			if info.ModTime().Before(cutoff) {
				os.Remove(filepath.Join(dir, file.Name()))
				continue
			}

			backupFiles = append(backupFiles, info)
		}
	}

	// 保持最大备份数量限制
	if len(backupFiles) > w.config.MaxBackups {
		// 按修改时间排序，删除最旧的文件
		// 这里简化实现，实际可以使用sort包进行排序
		// 删除超出限制的文件...
	}
}

// Log 通用日志方法
func (l *Logger) Log(level LogLevel, logType LogType, requestID, message string, data map[string]interface{}) {
	// 检查日志级别
	if level < l.level {
		return
	}

	// 检查logger是否已关闭
	l.mu.RLock()
	if l.closed {
		l.mu.RUnlock()
		return
	}
	l.mu.RUnlock()

	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Type:      logType,
		RequestID: requestID,
		Message:   message,
		Data:      data,
	}

	// 非阻塞写入，如果通道满了就丢弃（避免内存泄漏）
	select {
	case l.entryChan <- entry:
	default:
		// 通道满了，丢弃日志（在高负载情况下避免阻塞）
	}
}

// 便捷方法：系统日志
func (l *Logger) SystemInfo(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(INFO, SystemLog, "", message, d)
}

func (l *Logger) SystemError(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(ERROR, SystemLog, "", message, d)
}

// 便捷方法：请求日志
func (l *Logger) RequestInfo(requestID, message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(INFO, RequestLog, requestID, message, d)
}

// 便捷方法：响应日志
func (l *Logger) ResponseInfo(requestID, message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(INFO, ResponseLog, requestID, message, d)
}

func (l *Logger) ResponseError(requestID, message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(ERROR, ResponseLog, requestID, message, d)
}

// 便捷方法：工具调用日志
func (l *Logger) ToolInfo(requestID, message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(INFO, ToolLog, requestID, message, d)
}

func (l *Logger) ToolError(requestID, message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	l.Log(ERROR, ToolLog, requestID, message, d)
}

// Close 关闭日志管理器
func (l *Logger) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	l.mu.Unlock()

	// 停止写入循环
	close(l.stopChan)
	l.wg.Wait()

	// 关闭所有文件
	for _, writer := range l.writers {
		writer.file.Close()
	}

	return nil
}