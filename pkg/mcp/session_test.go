package mcp

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestMCPManager_EmptyConfig(t *testing.T) {
    // 测试空配置
    manager := NewMCPManager(nil)
    sessions := manager.ListSessions()
    assert.Empty(t, sessions)
}

func TestMCPManager_WithServers(t *testing.T) {
    configs := []*MCPServerConfig{
        {
            Name:      "test-server",
            Transport: "stdio",
            Command:   "echo",
            Args:      []string{"hello"},
            Enabled:   true,
            Timeout:   struct{
                Seconds int64 `json:"seconds"`
            }{Seconds: 10},
            Env:       map[string]string{"TEST": "value"},
        },
    }

    manager := NewMCPManager(configs)
    sessions := manager.ListSessions()
    assert.Len(t, sessions, 1)

    session, err := manager.GetSession("test-server")
    assert.NoError(t, err)
    assert.NotNil(t, session)
    assert.Equal(t, "test-server", session.GetServerName())
}

func TestMCPManager_GetSession(t *testing.T) {
    manager := NewMCPManager(nil)

    // 测试获取不存在的会话
    _, err := manager.GetSession("non-existent")
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "not found")
}

func TestSession_Connect(t *testing.T) {
    ctx := context.Background()
    config := &MCPServerConfig{
        Name:      "test",
        Transport: "stdio",
        Command:   "echo",
        Args:      []string{"hello"},
        Env:       map[string]string{"TEST": "value"},
    }

    session := &Session{
        config: config,
    }

    err := session.Connect(ctx)
    assert.NoError(t, err)
    assert.True(t, session.IsConnected())
}

func TestSession_UnsupportedTransport(t *testing.T) {
    ctx := context.Background()
    config := &MCPServerConfig{
        Name:      "test",
        Transport: "websocket",
    }

    session := &Session{
        config: config,
    }

    err := session.Connect(ctx)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "not yet supported")
}

func TestSession_HTTPStreamTransport(t *testing.T) {
    ctx := context.Background()
    config := &MCPServerConfig{
        Name:      "test-http",
        Transport: "http-stream",
        URL:       "http://localhost:8080/mcp",
        Headers:   map[string]string{"Authorization": "Bearer token123"},
        Timeout:   struct{
            Seconds int64 `json:"seconds"`
        }{Seconds: 30},
    }

    session := &Session{
        config: config,
        ctx:    ctx,
        Chan:   make(chan *LoggingMessageParams, 1024),
    }

    // 测试URL验证
    err := session.connectHTTPStream(ctx)
    // 由于没有实际的服务器，这里应该会失败，但不应该是因为缺少URL
    assert.Error(t, err)
    assert.NotContains(t, err.Error(), "URL is required")
}

func TestSession_HTTPStreamMissingURL(t *testing.T) {
    ctx := context.Background()
    config := &MCPServerConfig{
        Name:      "test-http",
        Transport: "http-stream",
        // URL 为空
    }

    session := &Session{
        config: config,
        ctx:    ctx,
        Chan:   make(chan *LoggingMessageParams, 1024),
    }

    err := session.connectHTTPStream(ctx)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "URL is required")
}

func TestMCPManager_CloseAll(t *testing.T) {
    configs := []*MCPServerConfig{
        {
            Name:      "test-server",
            Transport: "stdio",
            Command:   "echo",
            Args:      []string{"hello"},
            Enabled:   true,
        },
    }

    manager := NewMCPManager(configs)
    sessions := manager.ListSessions()
    assert.Len(t, sessions, 1)

    // 关闭所有会话
    err := manager.CloseAll()
    assert.NoError(t, err)

    sessions = manager.ListSessions()
    assert.Empty(t, sessions)
}
